# 15. Separable Two-Pass Blur & Bloom

**Group:** Texture Sampling & Image Processing

Splits expensive blurs into 1D passes and extracts bright areas for bloom.

## Examples

### Basic: 5-Tap Directional Box Blur
- File: `basic.kage`

### Intermediate: 9-Tap Weighted Gaussian Blur
- File: `intermediate.kage`

### Advanced: Bloom Bright-Pass Extraction & Additive Composite
- File: `advanced.kage`

## Run

From the repo root: `go run ./cmd/learn --lesson techniques/15-separable-blur-bloom/basic` (or `intermediate` / `advanced`).
