# Challenge 04: Interactive Torchlit Dungeon Wall (Intermediate)

## Goal
Light a 2D sprite (`imageSrc0`) and its normal map (`imageSrc1`) using a flickering torch located at `Cursor`, casting warm orange diffuse and specular highlights while keeping unlit areas cool dark blue.

## Techniques Combined
`#8 FBM Noise`, `#13 Multi-Source Mapping`, `#18 2D Normal Mapping & Point Lights`, `#20 Premultiplied Alpha`.

## Hints
-   Modulate both `LightRadius` and `LightColor` slightly over `Time` using 1D/2D noise so the torchlight flickers naturally instead of looking like a static flashlight.
    -   Remember `LightPos` needs a positive Z height (e.g., `vec3(Cursor, 35.0)`) so light rays hit the 2D plane at an angle.

## Your task
- Implement the effect in `starter.kage` (or copy it to `solution.kage`).
- Run: `go run ./cmd/learn --lesson challenges/04-torchlit-dungeon-wall/starter`

When you're done, compare with the relevant technique examples in `techniques/`.

## Solution

See [`solution.kage`](./solution.kage):

```bash
go run ./cmd/learn --lesson challenges/04-torchlit-dungeon-wall/solution
```
