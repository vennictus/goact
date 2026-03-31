# goact

`goact` is a React-like virtual DOM library written in Go and compiled to WebAssembly. It is a learning/demo project that recreates the same core ideas from React-style rendering in idiomatic Go, not a replacement for React.

## Concepts

### 1) Elements

Instead of JSX, `goact` uses plain Go constructors: `H()` for element nodes, `T()` for text nodes, and `FC()` for functional components. This keeps the entire tree as pure Go data (`VNode`) and avoids any compile-time JSX transform step.

### 2) Rendering

Rendering is implemented with `syscall/js` (in `render_js.go`) to build real DOM nodes from `VNode` values. Because we are in Go WASM rather than JavaScript, every DOM call is explicit (`document.createElement`, `appendChild`, `addEventListener`) and typed around Go values.

### 3) Patching

Patching keeps a parallel Go-side cache of child VNodes and props keyed by DOM IDs, because we cannot reliably recover full VNode semantics from raw DOM nodes. Reconciliation supports keys and node reuse, with DOM/event cleanup handled in Go for removed subtrees.

### 4) Components

Class-style components use an interface + struct embedding model (`ClassComponent` + `BaseComponent`) instead of JS class inheritance. `SetState` rerenders by producing a new VNode and calling `Patch` against the existing mounted DOM node.

## Run

Prerequisites: Go 1.21+ and a modern browser.

```bash
make serve
```

Then open `http://localhost:8080`.

On PowerShell (no `make`), run:

```powershell
.\serve.ps1
```

## Project Structure

- `goact/vnode.go`: VNode data model and element constructors.
- `goact/render_js.go`: WASM-only DOM creation/render pipeline.
- `goact/patch_js.go`: keyed reconciliation, prop diffing, and cache/event cleanup.
- `goact/component.go`: class component model, mount lifecycle, and `SetState`.
- `goact/render_stub.go`, `goact/patch_stub.go`, `goact/dom_stub.go`: non-JS stubs so `go test ./goact` works on regular machines.
- `cmd/demo/main.go`: todo app demo using all four layers.
- `web/index.html`: static shell and WASM bootstrap.
- `Makefile`: build, serve, clean, and `wasm_exec.js` copy target.

## Limitations

- Go WASM binary size is larger than typical JS bundles (roughly ~2MB+).
- No Fiber/concurrent rendering model.
- No SSR.
- No fragments, portals, or context API.
- Event listener cleanup is best-effort for this demo and tied to node replacement/removal paths.

## Credits

- Original Gooact idea/article by Paul Marlow.
- Preact by Jason Miller.
