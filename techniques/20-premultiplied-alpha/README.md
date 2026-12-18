# 20. Premultiplied Alpha & Vertex Tint Composition

**Group:** Lighting & Ebitengine Pipeline Integration

Handles Ebitengine premultiplied-alpha color math and tint/composition correctly.

## Examples

### Basic: Safe Color Inversion Without Dark Edge Halos
- File: `basic.kage`

### Intermediate: Damage Hit-Flash Preserving `DrawImageOptions.ColorScale`
- File: `intermediate.kage`

### Advanced: Additive Hologram Overlay Composite (`CustomVertex` + Premultiplied Blending)
- File: `advanced.kage`

## Run

From the repo root: `go run ./cmd/learn --lesson techniques/20-premultiplied-alpha/basic` (or `intermediate` / `advanced`).
