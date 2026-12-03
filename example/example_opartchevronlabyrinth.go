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
	c.SetSeed(20263801)
	c.SetBackground(color.RGBA{R: 246, G: 240, B: 228, A: 255})
	c.FillBackground()
	c.SetColorSchema(common.Dunhuang)
	c.Draw(arts.NewOpArtChevronLabyrinth(18, 28, 1.0))
	c.ToPNG("opartchevronlabyrinth.png")
}
