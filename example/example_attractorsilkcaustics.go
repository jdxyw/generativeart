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
	c.SetSeed(20264101)
	c.SetBackground(color.RGBA{R: 4, G: 7, B: 18, A: 255})
	c.FillBackground()
	c.SetColorSchema(common.Biolum)
	c.Draw(arts.NewAttractorSilkCaustics(1800000, 4, 1.0))
	c.ToPNG("attractorsilkcaustics.png")
}
