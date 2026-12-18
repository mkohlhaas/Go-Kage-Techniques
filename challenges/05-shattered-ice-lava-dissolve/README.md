# Challenge 05: Shattered Ice / Lava Teleporter Dissolve (Intermediate–Advanced)

## Goal
Make a sprite break apart and vanish along glowing Voronoi cracks as a `Progress` (`0.0–1.0`) uniform increases, slightly warping the sprite's UVs near the crack edges as it disintegrates.

## Techniques Combined
`#9 Voronoi (F2 - F1)`, `#12 Atlas-Safe UV Warping`, `#17 Dissolve Transitions`, `#20 Premultiplied Alpha`.

## Hints
-   Combine `f1` (cell value) and `f2 - f1` (crack border distance) with a directional gradient so whole Voronoi "shards" dissolve at slightly staggered times.
    -   Offset `src0Pos` slightly near the active burn frontier before calling `imageSrc0At()` to create heat-distortion shimmer right before pixels `discard()`.

## Your task
- Implement the effect in `starter.kage` (or copy it to `solution.kage`).
- Run: `go run ./cmd/learn --lesson challenges/05-shattered-ice-lava-dissolve/starter`

When you're done, compare with the relevant technique examples in `techniques/`.

## Solution

See [`solution.kage`](./solution.kage):

```bash
go run ./cmd/learn --lesson challenges/05-shattered-ice-lava-dissolve/solution
```
