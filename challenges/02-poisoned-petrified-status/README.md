# Challenge 02: Poisoned / Petrified Status Effect (Beginner–Intermediate)

## Goal
Turn a normal game sprite (`imageSrc0`) into stone or glowing toxic crystal—desaturating its colors, adding a pulsing inner rim glow, and rendering a crisp 1px outer outline.

## Techniques Combined
`#14 Kernel Convolution (Outlines)`, `#16 Palette Swapping / Color Grading`, `#20 Premultiplied Alpha`.

## Hints
-   Remember to un-premultiply (`clr.rgb / clr.a`) before computing luminance (`dot(..., vec3(0.299, 0.587, 0.114))`).
    -   Sample 4–8 neighbors with `imageSrc0At()` to detect both outer edges (where `clr.a == 0` but neighbor `a > 0`) and inner edges (where `clr.a > 0` but neighbor `a == 0`).

## Your task
- Implement the effect in `starter.kage` (or copy it to `solution.kage`).
- Run: `go run ./cmd/learn --lesson challenges/02-poisoned-petrified-status/starter`

When you're done, compare with the relevant technique examples in `techniques/`.

## Solution

See [`solution.kage`](./solution.kage):

```bash
go run ./cmd/learn --lesson challenges/02-poisoned-petrified-status/solution
```
