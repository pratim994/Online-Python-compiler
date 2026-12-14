const codeEditor = document.getElementById("code");
const runButton = document.getElementById("run");
const output = document.getElementById("output");
const statusText = document.getElementById("status");

let worker = null;
let ready = false;
let running = false;
let runTimer = null;
let runId = 0;

function setStatus(message) {
  statusText.textContent = message;
}

function createWorker() {
  ready = false;
  worker = new Worker("/pyodide-worker.js");

  worker.onmessage = (event) => {
    const message = event.data;

    if (message.type === "ready") {
      ready = true;
      runButton.disabled = false;
      runButton.textContent = "▶ Run Code";
      setStatus("Python ready");
      output.textContent = "Runtime ready. Click Run Code.";
      return;
    }

    if (message.type === "stdout" || message.type === "stderr") {
      output.textContent += message.text + "\n";
      return;
    }

    if (message.type === "done") {
      clearTimeout(runTimer);
      running = false;
      runButton.disabled = false;
      runButton.textContent = "▶ Run Code";
      setStatus(message.error ? "Finished with errors" : "Execution completed");
      if (message.error) output.textContent += message.error;
      return;
    }

    if (message.type === "fatal") {
      clearTimeout(runTimer);
      running = false;
      runButton.disabled = false;
      runButton.textContent = "▶ Run Code";
      setStatus("Python runtime error");
      output.textContent += "\n" + message.error;
    }
  };

  worker.onerror = (event) => {
    clearTimeout(runTimer);
    running = false;
    runButton.disabled = false;
    runButton.textContent = "▶ Run Code";
    setStatus("Worker error");
    output.textContent += "\n" + (event.message || "Unknown worker error");
  };
}

createWorker();

runButton.addEventListener("click", () => {
  if (!ready || running) return;

  running = true;
  runButton.disabled = true;
  runButton.textContent = "Running…";
  setStatus("Executing Python…");
  output.textContent = "";

  const thisRun = ++runId;
  worker.postMessage({ type: "run", code: codeEditor.value });

  // Stop an infinite loop without freezing the page.
  runTimer = setTimeout(() => {
    if (!running || thisRun !== runId) return;

    worker.terminate();
    worker = null;
    running = false;
    ready = false;
    output.textContent += "\nExecution stopped: time limit exceeded (5 seconds).";
    setStatus("Execution timed out; restarting Python…");
    runButton.disabled = true;
    runButton.textContent = "Restarting…";
    createWorker();
  }, 5000);
});
