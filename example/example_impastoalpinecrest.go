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
	c.SetSeed(20263605)
	c.SetBackground(color.RGBA{R: 7, G: 11, B: 24, A: 255})
	c.FillBackground()
	c.SetColorSchema(common.Dunhuang)
	c.Draw(arts.NewImpastoAlpineCrest(2500, 5, 1.25))
	c.ToPNG("impastoalpinecrest.png")
}
