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
	c.SetSeed(20264109)
	c.SetBackground(color.RGBA{R: 246, G: 239, B: 226, A: 255})
	c.FillBackground()
	c.SetColorSchema(common.UkiyoE)
	c.Draw(arts.NewCoralMeanderLitho(11, 5, 1.0))
	c.ToPNG("coralmeanderlitho.png")
}
