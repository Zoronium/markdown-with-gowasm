# go-wasm-markdown

A very small demo: render Markdown in the browser using Go → WebAssembly.

## Prerequisites

- Go (with WebAssembly support)
- A static file server (e.g. Python)

## Build

Bash (WSL / Git Bash / macOS / Linux):

```bash
GOOS=js GOARCH=wasm go build -o main.wasm
```

Windows (cmd.exe):

```cmd
set GOOS=js && set GOARCH=wasm && go build -o main.wasm
```

## Serve

```bash
python -m http.server 8000
# then open http://localhost:8000
```

## Usage

Open the page in a modern browser and paste/type Markdown into the UI to see the preview.

## Files

- `main.go` — Go/WASM entry
- `index.html` — web UI
- `wasm_exec.js` — Go runtime helper

---

That's it — small and simple. ✨
