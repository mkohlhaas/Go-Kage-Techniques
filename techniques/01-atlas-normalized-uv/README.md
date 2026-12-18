# 01. Atlas-Normalized UV Coordinates

**Group:** Coordinates & Geometry

Converts atlas-offset pixel coordinates into clean 0..1 or centered coordinates so standard UV math works inside Ebitengine atlases.

## Examples

### Basic: Standard `0.0–1.0` UV Gradient
- File: `basic.kage`

### Intermediate: Aspect-Corrected Centered UVs (`-1.0` to `1.0`)
- File: `intermediate.kage`

### Advanced: Interactive Pan, Zoom & Camera Coordinate Mapping
- File: `advanced.kage`

## Run

From the repo root: `go run ./cmd/learn --lesson techniques/01-atlas-normalized-uv/basic` (or `intermediate` / `advanced`).
