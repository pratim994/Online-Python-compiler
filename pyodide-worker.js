importScripts("https://cdn.jsdelivr.net/pyodide/v314.0.8/full/pyodide.js");

let pyodide = null;

async function initialize() {
  pyodide = await loadPyodide({
    stdout: (text) => self.postMessage({ type: "stdout", text }),
    stderr: (text) => self.postMessage({ type: "stderr", text })
  });
  self.postMessage({ type: "ready" });
}

const readyPromise = initialize().catch((error) => {
  self.postMessage({
    type: "fatal",
    error: "Could not load Python runtime: " + (error?.message || String(error))
  });
});

self.onmessage = async (event) => {
  if (event.data?.type !== "run") return;

  try {
    await readyPromise;
    if (!pyodide) throw new Error("Python runtime did not initialize.");
    await pyodide.runPythonAsync(event.data.code);
    self.postMessage({ type: "done" });
  } catch (error) {
    self.postMessage({
      type: "done",
      error: error?.stack || error?.message || String(error)
    });
  }
};
