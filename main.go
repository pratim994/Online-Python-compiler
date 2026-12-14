
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"
)

const (
	maxCodeSize   = 64 * 1024
	maxOutputSize = 64 * 1024
	runTimeout    = 4 * time.Second
)

type RunRequest struct {
	Code string `json:"code"`
}

type RunResponse struct {
	Output string `json:"output"`
	Error  string `json:"error,omitempty"`
}

type LimitedBuffer struct {
	buffer bytes.Buffer
	limit  int
}

func (b *LimitedBuffer) Write(p []byte) (int, error) {
	n := len(p)

	remaining := b.limit - b.buffer.Len()

	if remaining > 0 {
		if remaining > n {
			remaining = n
		}
		_, _ = b.buffer.Write(p[:remaining])
	}

	// Discard excess output without stopping the process.
	return n, nil
}

func (b *LimitedBuffer) String() string {
	return b.buffer.String()
}

var executions = make(chan struct{}, 2)
var counter atomic.Uint64

func newContainerName() (string, error) {
	var random [8]byte

	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}

	return "python-run-" + hex.EncodeToString(random[:]), nil
}

func runPython(code string) RunResponse {
	name, err := newContainerName()
	if err != nil {
		return RunResponse{Error: "Could not create execution ID"}
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		runTimeout,
	)
	defer cancel()

	var stdout LimitedBuffer
	var stderr LimitedBuffer

	stdout.limit = maxOutputSize
	stderr.limit = maxOutputSize

	args := []string{
		"run",
		"--rm",
		"--name=" + name,
		"-i",
		"--network=none",
		"--memory=128m",
		"--memory-swap=128m",
		"--cpus=0.5",
		"--pids-limit=32",
		"--read-only",
		"--tmpfs=/tmp:rw,noexec,nosuid,size=16m",
		"--user=65534:65534",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges",
		"--ulimit=cpu=2:2",
		"--ulimit=fsize=1048576:1048576",
		"python:3.12-alpine",
		"python",
		"-I",
		"-S",
		"-",
	}

	cmd := exec.CommandContext(ctx, "docker", args...)

	cmd.Stdin = strings.NewReader(code)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	// If the deadline expires, explicitly kill the container.
	if ctx.Err() != nil {
		_ = exec.Command("docker", "kill", name).Run()

		return RunResponse{
			Output: stdout.String(),
			Error:  "Execution timed out (4 second limit).",
		}
	}

	output := stdout.String()
	errorOutput := stderr.String()

	if err != nil {
		var exitErr *exec.ExitError

		if ok := errorAs(err, &exitErr); ok {
			return RunResponse{
				Output: output,
				Error:  errorOutput,
			}
		}

		log.Printf("Docker execution error: %v", err)

		return RunResponse{
			Error: "Execution service unavailable.",
		}
	}

	return RunResponse{
		Output: output,
		Error:  errorOutput,
	}
}

// Keep error handling explicit without external dependencies.
func errorAs(err error, target **exec.ExitError) bool {
	e, ok := err.(*exec.ExitError)
	if ok {
		*target = e
	}
	return ok
}

func runHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxCodeSize+1024)
	defer r.Body.Close()

	var request RunRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if len(request.Code) == 0 {
		http.Error(w, "Code cannot be empty", http.StatusBadRequest)
		return
	}

	if len(request.Code) > maxCodeSize {
		http.Error(w, "Code too large", http.StatusRequestEntityTooLarge)
		return
	}

	// Maximum two simultaneous executions.
	select {
	case executions <- struct{}{}:
		defer func() { <-executions }()
	default:
		http.Error(
			w,
			"Server busy. Try again shortly.",
			http.StatusTooManyRequests,
		)
		return
	}

	result := runPython(request.Code)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	json.NewEncoder(w).Encode(result)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	io.WriteString(w, `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Python Playground</title>
<style>
* { box-sizing: border-box; }
body {
    margin: 0;
    background: #111318;
    color: #eee;
    font-family: system-ui, sans-serif;
}
header {
    padding: 18px 24px;
    border-bottom: 1px solid #30333b;
    font-weight: 700;
}
main {
    max-width: 1000px;
    margin: 35px auto;
    padding: 0 20px;
}
textarea {
    width: 100%;
    min-height: 360px;
    padding: 18px;
    background: #1b1e26;
    color: #e5e7eb;
    border: 1px solid #383c47;
    border-radius: 9px;
    font: 15px/1.6 monospace;
    resize: vertical;
    outline: none;
}
button {
    margin: 15px 0;
    padding: 11px 24px;
    background: #4f83ff;
    border: 0;
    border-radius: 7px;
    color: white;
    font-weight: 600;
    cursor: pointer;
}
button:disabled { opacity: .5; cursor: wait; }
pre {
    min-height: 100px;
    padding: 18px;
    background: #080a0e;
    border: 1px solid #30333b;
    border-radius: 9px;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    font: 14px/1.6 monospace;
}
.status { color: #9ca3af; font-size: 13px; }
</style>
</head>
<body>
<header>⚡ Python Playground</header>
<main>
    <h2>Online Python Compiler</h2>
    <p class="status">Python 3.12 · Sandboxed execution</p>
    <textarea id="code" spellcheck="false">print("Hello, World!")

for i in range(5):
    print("Number:", i)</textarea>
    <br>
    <button id="run">▶ Run Code</button>
    <span id="status" class="status">Ready</span>
    <h3>Output</h3>
    <pre id="output">Your output will appear here...</pre>
</main>
<script src="/index.js" defer></script>
</body>
</html>`)
}

func main() {
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/index.js", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		http.ServeFile(w, r, "./index.js")
	})

	http.HandleFunc("/run", runHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	fmt.Println("Python compiler listening on port", port)

	log.Fatal(server.ListenAndServe())
}

