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
	c.SetBackground(color.RGBA{R: 3, G: 5, B: 11, A: 255})
	c.FillBackground()
	c.SetColorSchema(common.Nordic)
	c.Draw(arts.NewFluidSmokeVeils(260, 440, 1.0))
	c.ToPNG("fluidsmokeveils.png")
}
