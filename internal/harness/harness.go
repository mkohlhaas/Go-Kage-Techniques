package harness

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

type App struct {
	ShaderPath  string
	shaderSrc   []byte
	shader      *ebiten.Shader
	uniforms    map[string]any
	customVerts bool
	images      [4]*ebiten.Image
	time        float64
	screenW     int
	screenH     int
	err         error
}

func New(shaderPath string) *App {
	return &App{ShaderPath: shaderPath, screenW: 960, screenH: 640}
}

func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	if outsideWidth > 0 && outsideHeight > 0 {
		a.screenW, a.screenH = outsideWidth, outsideHeight
	}
	return a.screenW, a.screenH
}

func (a *App) load() error {
	src, err := os.ReadFile(a.ShaderPath)
	if err != nil {
		return err
	}
	a.shaderSrc = src
	s, err := ebiten.NewShader(src)
	if err != nil {
		return fmt.Errorf("compile %s: %w", a.ShaderPath, err)
	}
	a.shader = s
	a.customVerts = strings.Contains(string(src), "func Fragment(dstPos vec4, src0Pos vec2, color vec4, custom vec4)")
	a.uniforms = detectUniforms(string(src))
	a.images = pickImages(string(src), a.ShaderPath)
	return nil
}

func detectUniforms(src string) map[string]any {
	// collect top-level `var Name type` declarations
	out := map[string]any{}
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "var ") {
			continue
		}
		// var Name float / vec2 / vec3 / vec4
		fields := strings.Fields(line)
		if len(fields) != 3 {
			continue
		}
		name, typ := fields[1], fields[2]
		switch typ {
		case "float":
			out[name] = float32(0)
		case "vec2":
			out[name] = []float32{0, 0}
		case "vec3":
			out[name] = []float32{0, 0, 0}
		case "vec4":
			out[name] = []float32{0, 0, 0, 0}
		}
	}
	return out
}

func (a *App) Update() error {
	if a.shader == nil && a.err == nil {
		if err := a.load(); err != nil {
			a.err = err
			fmt.Fprintln(os.Stderr, err)
		}
	}
	a.time += 1.0 / 60.0
	cx, cy := ebiten.CursorPosition()

	// sensible animated defaults for known uniforms
	set := func(name string, v any) {
		if _, ok := a.uniforms[name]; ok {
			a.uniforms[name] = v
		}
	}
	t := float32(a.time)
	set("Time", t)
	set("Cursor", []float32{float32(cx), float32(cy)})
	set("CameraPos", []float32{float32(math.Sin(a.time*0.5)) * 60, float32(math.Cos(a.time*0.4)) * 40})
	set("Zoom", float32(1.0+0.3*math.Sin(a.time*0.7)))
	set("Health", float32(0.5+0.45*math.Sin(a.time*0.8)))
	set("TrailHealth", float32(0.6+0.35*math.Sin(a.time*0.8+0.5)))
	set("Progress", float32(0.5+0.5*math.Sin(a.time*0.6)))
	set("LightPos", []float32{float32(cx), float32(cy), 45})
	set("LightColor", []float32{1.0, 0.85, 0.6})
	set("LightRadius", float32(280))
	set("Threshold", float32(0.75))
	set("Intensity", float32(1.5))
	set("Strength", float32(4+3*math.Sin(a.time*2.0)))
	set("Direction", []float32{1, 0})
	set("PaletteRow", float32(math.Mod(math.Floor(a.time*0.5), 4)))
	set("FlashAmount", float32(0.5+0.5*math.Sin(a.time*3.0)))

	// reload on R
	if ebiten.IsKeyPressed(ebiten.KeyR) {
		a.shader = nil
		a.err = nil
	}
	// quit
	if ebiten.IsKeyPressed(ebiten.KeyEscape) || ebiten.IsKeyPressed(ebiten.KeyQ) {
		return ebiten.Termination
	}
	return nil
}

func (a *App) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{20, 20, 28, 255})
	if a.err != nil {
		ebitenutilDebug(screen, fmt.Sprintf("Error:\n%v\n\nPress R to retry after fixing the shader.\nPress Q/Esc to quit.", a.err))
		return
	}
	if a.shader == nil {
		ebitenutilDebug(screen, "Loading shader...")
		return
	}
	w, h := a.screenW, a.screenH
	opts := &ebiten.DrawRectShaderOptions{}
	opts.Uniforms = a.uniforms
	opts.Images[0] = a.images[0]
	opts.Images[1] = a.images[1]
	opts.Images[2] = a.images[2]
	opts.Images[3] = a.images[3]

	// Always draw via triangles so we can supply same-sized source images independent
	// of the destination rect size (DrawRectShader requires image size == rect size).
	if a.customVerts {
		drawWithCustom(screen, a.shader, w, h, opts)
	} else {
		drawFullscreen(screen, a.shader, w, h, opts)
	}

	ebitenutilDebug(screen, fmt.Sprintf("%s\nR reload | Q/Esc quit | mouse moves Cursor/Light", filepath.Base(filepath.Dir(a.ShaderPath))+"/"+filepath.Base(a.ShaderPath)))
}

func drawFullscreen(dst *ebiten.Image, shader *ebiten.Shader, w, h int, base *ebiten.DrawRectShaderOptions) {
	src := base.Images[0]
	sw, sh := float32(w), float32(h)
	if src != nil {
		sw = float32(src.Bounds().Dx())
		sh = float32(src.Bounds().Dy())
	}
	verts := []ebiten.Vertex{
		{DstX: 0, DstY: 0, SrcX: 0, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: float32(w), DstY: 0, SrcX: sw, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: 0, DstY: float32(h), SrcX: 0, SrcY: sh, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: float32(w), DstY: float32(h), SrcX: sw, SrcY: sh, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
	}
	idx := []uint16{0, 1, 2, 2, 1, 3}
	opts := &ebiten.DrawTrianglesShaderOptions{}
	opts.Uniforms = base.Uniforms
	opts.Images[0] = base.Images[0]
	opts.Images[1] = base.Images[1]
	opts.Images[2] = base.Images[2]
	opts.Images[3] = base.Images[3]
	dst.DrawTrianglesShader(verts, idx, shader, opts)
}

func drawWithCustom(dst *ebiten.Image, shader *ebiten.Shader, w, h int, base *ebiten.DrawRectShaderOptions) {
	// Note: custom vertex attributes (Custom0-3) require a newer Ebiten version.
	// We draw a fullscreen quad without custom data; custom vec4 will be zero.
	// The 20/premultiplied-alpha/advanced lesson still demonstrates the Kage-side signature.
	drawFullscreen(dst, shader, w, h, base)
}

func ebitenutilDebug(screen *ebiten.Image, msg string) {
	// lazy import avoidance: draw a tiny debug using ebitenutil in main; but we can't import it here cleanly without adding dep in go.mod? it's in ebiten/v2/ebitenutil.
	// We'll just print to stdout occasionally; for on-screen, we use a simple placeholder.
	// (actual debug drawn from main via wrapper)
	_ = screen
	_ = msg
}

func (a *App) DebugText() string {
	if a.err != nil {
		return fmt.Sprintf("Error:\n%v\n\nPress R to retry after fixing the shader.\nPress Q/Esc to quit.", a.err)
	}
	if a.shader == nil {
		return "Loading shader..."
	}
	return fmt.Sprintf("%s\nR reload | Q/Esc quit | mouse moves Cursor/Light", filepath.Base(filepath.Dir(a.ShaderPath))+"/"+filepath.Base(a.ShaderPath))
}

// ---------- image helpers ----------

func pickImages(src, shaderPath string) [4]*ebiten.Image {
	sprite := makeSprite(256, 256)
	normal := makeNormalMap(256, 256)
	noise := makeNoise(256, 256, 1)
	lut := makeLUT(256, 256)

	lower := strings.ToLower(shaderPath + "\n" + src)
	var img1 *ebiten.Image
	switch {
	case strings.Contains(lower, "normal") || strings.Contains(lower, "nmap") || strings.Contains(lower, "lightpos"):
		img1 = normal
	case strings.Contains(lower, "palette") || strings.Contains(lower, "lut"):
		img1 = lut
	case strings.Contains(lower, "dissolve") || strings.Contains(lower, "burn") || strings.Contains(lower, "distortion") || strings.Contains(lower, "flow") || strings.Contains(lower, "noise"):
		img1 = noise
	default:
		// default: provide normal map as image1 (useful for mapping lessons), also safe
		img1 = normal
	}

	// Some lessons want noise as mask specifically: dissolve uses imageSrc1 as noise mask.
	if strings.Contains(lower, "progress") && strings.Contains(lower, "imagesrc1") {
		img1 = noise
	}
	// palette swap uses imageSrc1 as LUT
	if strings.Contains(lower, "imagesrc1size().x") && strings.Contains(lower, "lum") {
		img1 = lut
	}

	return [4]*ebiten.Image{sprite, img1, noise, lut}
}

func makeSprite(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	// transparent background, draw a friendly blob + eyes so outlines/lighting show up
	cx, cy := float64(w)/2, float64(h)/2
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			d := math.Sqrt(dx*dx+dy*dy) - 80
			// slight wobble
			d += 6 * math.Sin(math.Atan2(dy, dx)*5)
			if d < 0 {
				// shaded body
				shade := 0.7 + 0.3*(1-math.Hypot(dx, dy)/100)
				r := uint8(clamp01(0.35*shade) * 255)
				g := uint8(clamp01(0.70*shade) * 255)
				b := uint8(clamp01(0.95*shade) * 255)
				// premultiplied
				a := uint8(255)
				// soft edge
				if d > -2 {
					aa := clamp01(-d / 2)
					r = uint8(float64(r) * aa)
					g = uint8(float64(g) * aa)
					b = uint8(float64(b) * aa)
					a = uint8(aa * 255)
				}
				img.Set(x, y, color.RGBA{r, g, b, a})
			}
			// eyes
			for _, ex := range []float64{-25, 25} {
				ed := math.Hypot(float64(x)-(cx+ex), float64(y)-(cy-15)) - 10
				if ed < 0 {
					img.Set(x, y, color.RGBA{20, 20, 30, 255})
				}
				pd := math.Hypot(float64(x)-(cx+ex+3), float64(y)-(cy-18)) - 3
				if pd < 0 {
					img.Set(x, y, color.RGBA{240, 240, 255, 255})
				}
			}
		}
	}
	return img
}

func makeNormalMap(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	cx, cy := float64(w)/2, float64(h)/2
	r := 90.0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx, dy := (float64(x)-cx)/r, (float64(y)-cy)/r
			d2 := dx*dx + dy*dy
			nx, ny, nz := 0.0, 0.0, 1.0
			if d2 < 1 {
				nz = math.Sqrt(1 - d2)
				nx, ny = dx, dy
			}
			// add a few bumps
			nx += 0.15 * math.Sin(float64(x)*0.2)
			ny += 0.15 * math.Cos(float64(y)*0.2)
			l := math.Sqrt(nx*nx + ny*ny + nz*nz)
			nx, ny, nz = nx/l, ny/l, nz/l
			img.Set(x, y, color.RGBA{
				R: uint8(clamp01(nx*0.5+0.5) * 255),
				G: uint8(clamp01(ny*0.5+0.5) * 255),
				B: uint8(clamp01(nz*0.5+0.5) * 255),
				A: 255,
			})
		}
	}
	return img
}

func makeNoise(w, h int, seed int64) *ebiten.Image {
	rng := rand.New(rand.NewSource(seed))
	img := ebiten.NewImage(w, h)
	// value noise-ish: random grid then smooth by sampling (cheap)
	grid := make([]float64, (w+1)*(h+1))
	for i := range grid {
		grid[i] = rng.Float64()
	}
	sample := func(x, y int) float64 {
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}
		if x > w {
			x = w
		}
		if y > h {
			y = h
		}
		return grid[y*(w+1)+x]
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// bilinear-ish smooth noise at a few frequencies
			n := 0.0
			amp := 1.0
			total := 0.0
			for o := 0; o < 4; o++ {
				scale := 1 << uint(3-o) // 8,4,2,1
				sx := float64(x) / float64(scale)
				sy := float64(y) / float64(scale)
				x0, y0 := int(sx), int(sy)
				tx, ty := sx-float64(x0), sy-float64(y0)
				v := lerp(lerp(sample(x0, y0), sample(x0+1, y0), tx), lerp(sample(x0, y0+1), sample(x0+1, y0+1), tx), ty)
				n += v * amp
				total += amp
				amp *= 0.5
			}
			v := uint8(clamp01(n/total) * 255)
			img.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	return img
}

func makeLUT(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := float64(x) / float64(w-1)
			var r, g, b float64
			// 4 horizontal bands (repeated) so the LUT is usable as 1D rows or as a 2D palette sheet.
			band := (y * 4) / h
			switch band {
			case 0: // fire
				r, g, b = t, t*0.5, t*0.1
			case 1: // toxic
				r, g, b = t*0.2, t, t*0.3
			case 2: // ice
				r, g, b = t*0.2, t*0.6, t
			default: // gold
				r, g, b = t, t*0.8, t*0.2
			}
			img.Set(x, y, color.RGBA{uint8(clamp01(r) * 255), uint8(clamp01(g) * 255), uint8(clamp01(b) * 255), 255})
		}
	}
	return img
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }
func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// ListLessons returns lesson shader paths relative to root.
func ListLessons(root string) ([]string, error) {
	var out []string
	for _, base := range []string{"techniques", "challenges"} {
		err := filepath.WalkDir(filepath.Join(root, base), func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(d.Name(), ".kage") {
				rel, _ := filepath.Rel(root, path)
				out = append(out, rel)
			}
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	sort.Strings(out)
	return out, nil
}
