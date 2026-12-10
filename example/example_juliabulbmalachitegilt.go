//go:build ignore

package main

import (
	"image/color"

	"github.com/jdxyw/generativeart"
	"github.com/jdxyw/generativeart/arts"
	"github.com/jdxyw/generativeart/common"
)

func main() {
	c := generativeart.NewCanva(1200, 1200)
	c.SetSeed(20264501)
	c.SetBackground(color.RGBA{R: 7, G: 36, B: 30, A: 255})
	c.FillBackground()
	c.SetColorSchema(common.Klimt)
	c.Draw(arts.NewJuliabulbMalachiteGilt(7, 12, 1.0))
	c.ToPNG("juliabulbmalachitegilt.png")
}
