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
	c.SetSeed(19151923)
	c.SetBackground(color.RGBA{R: 242, G: 236, B: 224, A: 255})
	c.FillBackground()
	c.SetColorSchema(common.Bauhaus)
	c.Draw(arts.NewKlintBauhausAltarpiece(7, 10, 1.0))
	c.ToPNG("klintbauhausaltarpiece.png")
}
