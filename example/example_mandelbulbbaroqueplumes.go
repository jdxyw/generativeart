//go:build ignore

package main

import (
	"image/color"

	"github.com/jdxyw/generativeart"
	"github.com/jdxyw/generativeart/arts"
	"github.com/jdxyw/generativeart/common"
)

func main() {
	c := generativeart.NewCanva(600, 600)
	c.SetSeed(20260812)
	c.SetBackground(color.RGBA{R: 14, G: 24, B: 38, A: 255})
	c.FillBackground()
	c.SetColorSchema(common.Canyon)
	c.Draw(arts.NewMandelbulbBaroquePlumes(8, 12, 1.0))
	c.ToPNG("mandelbulbbaroqueplumes.png")
}
