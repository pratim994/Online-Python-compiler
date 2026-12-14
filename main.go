package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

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
	w.Header().Set("Cache-Control", "no-cache")

	io.WriteString(w, `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Python Playground</title>
<style>
* { box-sizing: border-box; }
body { margin: 0; background: #111318; color: #eee; font-family: system-ui, sans-serif; }
header { padding: 18px 24px; border-bottom: 1px solid #30333b; font-weight: 700; }
main { max-width: 1000px; margin: 35px auto; padding: 0 20px; }
textarea { width: 100%; min-height: 360px; padding: 18px; background: #1b1e26; color: #e5e7eb; border: 1px solid #383c47; border-radius: 9px; font: 15px/1.6 monospace; resize: vertical; outline: none; }
button { margin: 15px 0; padding: 11px 24px; background: #4f83ff; border: 0; border-radius: 7px; color: white; font-weight: 600; cursor: pointer; }
button:disabled { opacity: .5; cursor: wait; }
pre { min-height: 100px; padding: 18px; background: #080a0e; border: 1px solid #30333b; border-radius: 9px; white-space: pre-wrap; overflow-wrap: anywhere; font: 14px/1.6 monospace; }
.status { color: #9ca3af; font-size: 13px; }
</style>
</head>
<body>
<header>⚡ Python Playground</header>
<main>
  <h2>Online Python Compiler</h2>
  <p class="status">Python powered by Pyodide · Runs in your browser</p>
  <textarea id="code" spellcheck="false">print("Hello, World!")

for i in range(5):
    print("Number:", i)</textarea>
  <br>
  <button id="run" disabled>Loading Python…</button>
  <span id="status" class="status">Downloading Python runtime…</span>
  <h3>Output</h3>
  <pre id="output">Python runtime is loading…</pre>
</main>
<script src="/index.js" defer></script>
</body>
</html>`)
}

func jsHandler(filename string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, filename)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", indexHandler)
	mux.HandleFunc("/index.js", jsHandler("./index.js"))
	mux.HandleFunc("/pyodide-worker.js", jsHandler("./pyodide-worker.js"))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "ok")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "10000"
	}

	server := &http.Server{
		Addr:              "0.0.0.0:" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Python playground hosting on port %s", port)
	log.Fatal(server.ListenAndServe())
}
