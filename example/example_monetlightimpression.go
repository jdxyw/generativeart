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
	c.SetSeed(20260818)
	c.SetBackground(color.RGBA{R: 234, G: 227, B: 212, A: 255})
	c.FillBackground()
	c.SetColorSchema(common.Monet)
	c.Draw(arts.NewMonetLightImpression(3400, 1.0, 1.0))
	c.ToPNG("monetlightimpression.png")
}
