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
	c.SetSeed(20264201)
	c.SetBackground(color.RGBA{R: 0xEA, G: 0xE0, B: 0xCE, A: 255})
	c.FillBackground()
	c.SetColorSchema(common.Canyon)
	c.Draw(arts.NewKleeMosaicBlocks(6, 4, 1.0))
	c.ToPNG("kleemosaicblocks.png")
}
