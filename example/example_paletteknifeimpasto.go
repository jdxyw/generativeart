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
	c.SetSeed(20263401)
	c.SetBackground(color.RGBA{R: 14, G: 16, B: 28, A: 255})
	c.FillBackground()
	c.SetColorSchema(common.Dunhuang)
	c.Draw(arts.NewPaletteKnifeImpasto(2400, 1.0, 1.35))
	c.ToPNG("paletteknifeimpasto.png")
}
