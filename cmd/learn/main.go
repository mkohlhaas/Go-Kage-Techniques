package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/schmidh/go-kage-techniques/internal/harness"
)

type game struct {
	app *harness.App
}

func (g *game) Update() error              { return g.app.Update() }
func (g *game) Layout(w, h int) (int, int) { return g.app.Layout(w, h) }
func (g *game) Draw(screen *ebiten.Image) {
	g.app.Draw(screen)
	ebitenutil.DebugPrint(screen, g.app.DebugText())
}

func main() {
	lesson := flag.String("lesson", "techniques/01-atlas-normalized-uv/basic", "Lesson path (e.g. techniques/02-sdf-2d/basic or challenges/01-animated-radar-sweep/starter)")
	list := flag.Bool("list", false, "List available lessons")
	flag.Parse()

	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if *list {
		lessons, err := harness.ListLessons(root)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, l := range lessons {
			fmt.Println(strings.TrimSuffix(l, ".kage"))
		}
		return
	}

	// resolve lesson path
	p := *lesson
	if !strings.HasSuffix(p, ".kage") {
		p += ".kage"
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, p)
	}
	if _, err := os.Stat(p); err != nil {
		fmt.Fprintf(os.Stderr, "lesson not found: %s\n\nUse --list to see available lessons.\n", p)
		os.Exit(1)
	}

	ebiten.SetWindowSize(960, 640)
	ebiten.SetWindowTitle("Go Kage Techniques - " + filepath.Base(filepath.Dir(p)) + "/" + filepath.Base(p))
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	app := harness.New(p)
	if err := ebiten.RunGame(&game{app: app}); err != nil && err != ebiten.Termination {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
