# Challenge 06: Stylized 3D Raymarched Crystal Gem (Advanced)

## Goal
Render a rotating, faceted 3D crystal floating in the center of the screen with internal color refraction gradients, crisp specular glints, and a soft circular drop shadow underneath.

## Techniques Combined
`#2 2D SDFs`, `#5 Matrix Rotations`, `#6 3D Raymarching`, `#11 Cosine Color Palettes`.

## Hints
-   Create a faceted gem SDF by intersecting (`max()`) a sphere or octahedron with several rotated planes (`abs(dot(p, normal)) - dist`).
    -   Shade the hit normal with directional diffuse + high-exponent Blinn-Phong specular (`pow(max(dot(n, h), 0.0), 64.0)`), and blend a cosine palette based on the view reflection angle (`reflect(rd, n)`).

## Your task
- Implement the effect in `starter.kage` (or copy it to `solution.kage`).
- Run: `go run ./cmd/learn --lesson challenges/06-stylized-3d-raymarched-crystal-gem/starter`

When you're done, compare with the relevant technique examples in `techniques/`.

## Solution

See [`solution.kage`](./solution.kage):

```bash
go run ./cmd/learn --lesson challenges/06-stylized-3d-raymarched-crystal-gem/solution
```
