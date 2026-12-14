
const codeEditor = document.getElementById("code");
const runButton = document.getElementById("run");
const outputPanel = document.getElementById("output");
const statusLabel = document.getElementById("status");

async function runCode() {
    const code = codeEditor.value;

    if (!code.trim()) {
        outputPanel.textContent = "Please enter some Python code.";
        return;
    }

    runButton.disabled = true;
    statusLabel.textContent = "Executing...";
    outputPanel.textContent = "Running your code...";

    try {
        const response = await fetch("/run", {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({ code })
        });

        if (!response.ok) {
            const message = await response.text();
            throw new Error(message || `HTTP ${response.status}`);
        }

        const result = await response.json();

        let output = result.output || "";

        if (result.error) {
            output += (output ? "\n" : "") + result.error;
        }

        outputPanel.textContent = output || "Program executed successfully (no output).";

        statusLabel.textContent = result.error
            ? "Finished with errors"
            : "Execution complete";

    } catch (error) {
        outputPanel.textContent = "Request failed: " + error.message;
        statusLabel.textContent = "Failed";

    } finally {
        runButton.disabled = false;
    }
}

runButton.addEventListener("click", runCode);

// Ctrl + Enter or Cmd + Enter to execute.
codeEditor.addEventListener("keydown", (event) => {
    if ((event.ctrlKey || event.metaKey) && event.key === "Enter") {
        event.preventDefault();

        if (!runButton.disabled) {
            runCode();
        }
    }
});

