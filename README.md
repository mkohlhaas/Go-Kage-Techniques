# Go Kage Techniques

A small, runnable learning repository for **Kage** (the Go-flavored fragment shader language used by [Ebitengine](https://ebitengine.org/)). It contains the 20 core fragment-shader techniques (each with **basic / intermediate / advanced** examples) plus 6 mini-challenges.

## What's inside

- `techniques/` — 20 techniques × 3 levels = 60 `.kage` shaders, each with a short README.
- `challenges/` — 6 mini-challenges with goals, hints, a `starter.kage` skeleton, and a reference `solution.kage`.
- `cmd/learn/` — a tiny Ebitengine viewer that runs any lesson and feeds common uniforms/test images.
- `internal/harness/` — shader loading, uniform defaults, and generated test textures (sprite, normal map, noise, LUT).

## Prerequisites

- Go 1.27.5+ (module is set to `go 1.27.5`)
- Ebitengine runtime dependencies for your OS (Linux typically needs X11/GL dev packages). See: https://ebitengine.org/en/documents/install.html

## Run a lesson

```bash
# list all lessons
go run ./cmd/learn --list

# run a technique example
go run ./cmd/learn --lesson techniques/01-atlas-normalized-uv/basic
go run ./cmd/learn --lesson techniques/02-sdf-2d/advanced
go run ./cmd/learn --lesson techniques/18-normal-mapping-lighting/intermediate

# run a challenge starter (or view the reference solution)
go run ./cmd/learn --lesson challenges/01-animated-radar-sweep/starter
go run ./cmd/learn --lesson challenges/01-animated-radar-sweep/solution
```

Controls:
- **Mouse** — moves `Cursor` / `LightPos` (for interactive lessons)
- **R** — reload the shader from disk (handy while editing)
- **Q / Esc** — quit

## Techniques (20)

| # | Technique | Group |
|---|---|---|
| 01 | [Atlas-Normalized UV Coordinates](techniques/01-atlas-normalized-uv/) | Coordinates & Geometry |
| 02 | [2D Signed Distance Fields (SDFs)](techniques/02-sdf-2d/) | Coordinates & Geometry |
| 03 | [Domain Repetition (fract & floor)](techniques/03-domain-repetition/) | Coordinates & Geometry |
| 04 | [Polar Coordinates & Kaleidoscope Folding](techniques/04-polar-coordinates/) | Coordinates & Geometry |
| 05 | [2D Matrix Rotations & Scaling](techniques/05-matrix-transforms/) | Coordinates & Geometry |
| 06 | [3D Raymarching (Sphere Tracing)](techniques/06-raymarching-3d/) | Coordinates & Geometry |
| 07 | [Deterministic Hash Functions](techniques/07-hash-functions/) | Procedural Generation & Shaping |
| 08 | [Value Noise & FBM](techniques/08-value-noise-fbm/) | Procedural Generation & Shaping |
| 09 | [Voronoi / Cellular Noise](techniques/09-voronoi-cellular-noise/) | Procedural Generation & Shaping |
| 10 | [Branchless Shaping (step, smoothstep, mix)](techniques/10-branchless-shaping/) | Procedural Generation & Shaping |
| 11 | [Cosine Color Palettes](techniques/11-cosine-color-palettes/) | Procedural Generation & Shaping |
| 12 | [Atlas-Safe UV Warping & Displacement](techniques/12-atlas-safe-warping/) | Texture Sampling & Image Processing |
| 13 | [Multi-Source Coordinate Mapping](techniques/13-multi-source-mapping/) | Texture Sampling & Image Processing |
| 14 | [Kernel Convolution (Outlines & Edge Detection)](techniques/14-kernel-convolution/) | Texture Sampling & Image Processing |
| 15 | [Separable Two-Pass Blur & Bloom](techniques/15-separable-blur-bloom/) | Texture Sampling & Image Processing |
| 16 | [Palette Swapping & Color Grading](techniques/16-palette-swap-grading/) | Texture Sampling & Image Processing |
| 17 | [Dissolve & Wipe Transitions](techniques/17-dissolve-wipe/) | Texture Sampling & Image Processing |
| 18 | [2D Normal Mapping & Point Lights](techniques/18-normal-mapping-lighting/) | Lighting & Ebitengine Pipeline Integration |
| 19 | [Screen-Space Post-Processing (Chromatic Aberration & Vignette)](techniques/19-post-processing/) | Lighting & Ebitengine Pipeline Integration |
| 20 | [Premultiplied Alpha & Vertex Tint Composition](techniques/20-premultiplied-alpha/) | Lighting & Ebitengine Pipeline Integration |

## Challenges (6)

1. [Animated Radar Sweep](challenges/01-animated-radar-sweep/) (Beginner)
2. [Poisoned / Petrified Status Effect](challenges/02-poisoned-petrified-status/) (Beginner–Intermediate)
3. [Magic Portal / Forcefield Shield](challenges/03-magic-portal-forcefield/) (Intermediate)
4. [Interactive Torchlit Dungeon Wall](challenges/04-torchlit-dungeon-wall/) (Intermediate)
5. [Shattered Ice / Lava Teleporter Dissolve](challenges/05-shattered-ice-lava-dissolve/) (Intermediate–Advanced)
6. [Stylized 3D Raymarched Crystal Gem](challenges/06-stylized-3d-raymarched-crystal-gem/) (Advanced)

## Notes / Kage gotchas

- Start shaders with `//kage:unit pixels` so coordinates/sizes are in pixels.
- `imageSrc0At()` is atlas-safe (clamps outside the sprite region); `imageSrc0UnsafeAt()` skips bounds checks (faster when you know you're inside).
- Ebitengine uses **premultiplied alpha**: un-premultiply (`rgb/alpha`) before color math, then return `vec4(rgb*alpha, alpha)`.
- Loops must have compile-time constant bounds (e.g. `for i := 0; i < 8; i++`).
- Multi-pass effects (e.g. the separable blur/bloom in technique 15) are done in Go by ping-ponging offscreen images; the single-pass shader is shown here, and the README notes the Go-side second pass.

## Suggested learning path

1. Work through techniques in order, running each `basic` → `intermediate` → `advanced` and tweaking values live (`R` reloads).
2. After each group, attempt the matching challenge(s) without looking at solutions.
3. Combine techniques (e.g. dissolve + Voronoi cracks + normal-mapped lighting).

## License

Learning material / examples for educational use.
