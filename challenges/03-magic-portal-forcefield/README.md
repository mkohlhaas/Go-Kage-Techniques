# Challenge 03: Magic Portal / Forcefield Shield (Intermediate)

## Goal
Generate a fully procedural circular energy shield (no textures needed) with swirling plasma turbulence, hexagonal or cellular energy cells, and a bright outer edge.

## Techniques Combined
`#2 2D SDFs`, `#8 Value/FBM Noise`, `#9 Voronoi Noise`, `#11 Cosine Color Palettes`.

## Hints
-   Warp your input UVs slightly with animated FBM noise before feeding them into a Voronoi cell loop so the energy grid ripples organically.
    -   Drive a cosine color palette using `voronoiDist + fbmVal + Time` and multiply by a radial SDF falloff so the shield fades out softly at its perimeter.

## Your task
- Implement the effect in `starter.kage` (or copy it to `solution.kage`).
- Run: `go run ./cmd/learn --lesson challenges/03-magic-portal-forcefield/starter`

When you're done, compare with the relevant technique examples in `techniques/`.

## Solution

See [`solution.kage`](./solution.kage):

```bash
go run ./cmd/learn --lesson challenges/03-magic-portal-forcefield/solution
```
