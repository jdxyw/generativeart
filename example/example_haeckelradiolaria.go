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
	c.SetSeed(20260618)
	c.SetBackground(color.RGBA{R: 3, G: 8, B: 18, A: 255})
	c.FillBackground()
	c.SetColorSchema(common.Biolum)
	c.Draw(arts.NewHaeckelRadiolaria(3, 20, 1.0))
	c.ToPNG("haeckelradiolaria.png")
}
