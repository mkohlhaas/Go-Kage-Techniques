# Challenge 01: The Animated Radar Sweep (Beginner)

## Goal
Render a glowing green radar screen with a rotating scanner beam that fades smoothly behind the sweep line and highlights concentric range rings.

## Techniques Combined
`#1 Atlas-Normalized UVs`, `#2 2D SDFs`, `#4 Polar Coordinates`, `#10 Branchless Shaping`.

## Hints
-   Center your UVs (`-1.0` to `1.0`) and convert to polar `(r, angle)` using `length()` and `atan2()`.
    -   Use `fract((angle - Time) / 6.2831853)` to create a sawtooth trail behind the rotating line.
    -   Mask the outside of the radar dish cleanly using a circle SDF (`1.0 - smoothstep(...)`) and premultiply the output alpha.

## Your task
- Implement the effect in `starter.kage` (or copy it to `solution.kage`).
- Run: `go run ./cmd/learn --lesson challenges/01-animated-radar-sweep/starter`

When you're done, compare with the relevant technique examples in `techniques/`.

## Solution

See [`solution.kage`](./solution.kage):

```bash
go run ./cmd/learn --lesson challenges/01-animated-radar-sweep/solution
```
