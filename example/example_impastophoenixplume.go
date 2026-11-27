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
	c.SetSeed(20263606)
	c.SetBackground(color.RGBA{R: 8, G: 9, B: 22, A: 255})
	c.FillBackground()
	c.SetColorSchema(common.Dunhuang)
	c.Draw(arts.NewImpastoPhoenixPlume(2500, 8, 1.35))
	c.ToPNG("impastophoenixplume.png")
}
