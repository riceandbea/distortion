"use strict";

const form = document.getElementById("transform-form");
const fileInput = document.getElementById("image");
const fileLabel = document.getElementById("file-label");
const transformationSelect = document.getElementById("transformation");
const submitButton = document.getElementById("submit-button");
const statusMessage = document.getElementById("status");
const errorMessage = document.getElementById("error");
const themeToggle = document.getElementById("theme-toggle");

function updateThemeToggle(theme) {
    const isDark = theme === "dark";
    themeToggle.setAttribute("aria-label", `Switch to ${isDark ? "light" : "dark"} mode`);
    themeToggle.setAttribute("aria-pressed", String(isDark));
}

function setTheme(theme) {
    document.documentElement.dataset.theme = theme;
    updateThemeToggle(theme);
    localStorage.setItem("theme", theme);
}

updateThemeToggle(document.documentElement.dataset.theme);

themeToggle.addEventListener("click", () => {
    const nextTheme = document.documentElement.dataset.theme === "dark" ? "light" : "dark";
    setTheme(nextTheme);
});

fileInput.addEventListener("change", () => {
    fileLabel.textContent = fileInput.files.length > 0
        ? fileInput.files[0].name
        : "Upload Image";
});

function waitForTransformFunction() {
    return new Promise((resolve, reject) => {
        
        const deadline = Date.now() + 10000;
        
        const check = () => {
            if (typeof globalThis.transformImage === "function") {
                resolve();
            } else if (Date.now() >= deadline) {
                reject(new Error("Go WebAssembly did not initialize."));
            } else {
                window.setTimeout(check, 25);
            }
        };
        
        check();
    
    });
}

async function initializeWasm() {
    if (typeof Go !== "function") {
        throw new Error("The Go WebAssembly runtime could not be loaded.");
    }

    const go = new Go();
    const wasmURL = new URL("./main.wasm", document.baseURI);
    const response = await fetch(wasmURL);
    if (!response.ok) {
        throw new Error(`Could not load WebAssembly (${response.status}).`);
    }

    const { instance } = await WebAssembly.instantiate(
        await response.arrayBuffer(),
        go.importObject,
    );
    
    go.run(instance).catch((error) => {
        errorMessage.textContent = `WebAssembly stopped: ${error.message}`;
        submitButton.disabled = true;
    });
    
    await waitForTransformFunction();
}

initializeWasm()
    .then(() => {
        submitButton.disabled = false;
        submitButton.textContent = "Upload and Transform";
        statusMessage.textContent = "";
    })
    .catch((error) => {
        errorMessage.textContent = error.message;
        submitButton.textContent = "WebAssembly unavailable";
    });

form.addEventListener("submit", async (event) => {
    event.preventDefault();
    errorMessage.textContent = "";

    const file = fileInput.files[0];
    const transformation = transformationSelect.value;
    if (!file) {
        errorMessage.textContent = "Choose an image before transforming it.";
        return;
    }
    if (!transformation) {
        errorMessage.textContent = "Choose a transformation.";
        return;
    }

    submitButton.disabled = true;
    statusMessage.textContent = "Processing image in your browser...";
    try {
        const bytes = new Uint8Array(await file.arrayBuffer());
        const result = globalThis.transformImage(bytes, transformation);
        if (!result.ok) {
            throw new Error(result.error || "Image transformation failed.");
        }

        const mimeTypes = { jpeg: "image/jpeg", png: "image/png" };
        const extensions = { jpeg: "jpg", png: "png" };
        const mimeType = mimeTypes[result.format];
        const extension = extensions[result.format];
        if (!mimeType || !extension) {
            throw new Error(`Unsupported result format: ${result.format}`);
        }

        const filename = file.name.replace(/\.[^.]*$/, "");
        const blob = new Blob([result.data], { type: mimeType });
        const downloadURL = URL.createObjectURL(blob);
        
        const link = document.createElement("a");
        link.href = downloadURL;
        link.download = `${transformation}_${filename}.${extension}`;
        
        document.body.appendChild(link);
        link.click();
        link.remove();
        window.setTimeout(() => URL.revokeObjectURL(downloadURL), 1000);
        
        statusMessage.textContent = "Image transformed and downloaded.";
    } catch (error) {
        errorMessage.textContent = error.message;
        statusMessage.textContent = "";
    } finally {
        submitButton.disabled = false;
    }
});
