package arts

import (
	"image/color"
	"math"

	"github.com/jdxyw/generativeart"
	"github.com/jdxyw/generativeart/common"
	"github.com/jdxyw/generativeart/render"
)

type triplexAmethystCoral struct {
	power      int
	iterations int
	twistAmp   float64
}

// NewTriplexAmethystCoral returns a TriplexAmethystCoral generator that sculpts
// a 3D Thin-Lens raymarched Power-P Baroque Juliabulb macro sculpture with fluted
// royal velvet-amethyst & wisteria-lilac valleys, whipped mother-of-pearl silk collars,
// and sunlit rose-coral & Venetian terracotta-ruby cauliflower crowns.
func NewTriplexAmethystCoral(power int, iterations int, twistAmp float64) *triplexAmethystCoral {
	if power <= 0 {
		power = 9
	}
	if iterations <= 0 {
		iterations = 12
	}
	if twistAmp <= 0 {
		twistAmp = 1.0
	}
	return &triplexAmethystCoral{
		power:      common.ConstrainInt(power, 5, 12),
		iterations: common.ConstrainInt(iterations, 7, 16),
		twistAmp:   common.Constrain(twistAmp, 0.3, 2.0),
	}
}

// Generative renders the static TriplexAmethystCoral 3D macro sculpture.
func (tac *triplexAmethystCoral) Generative(c *generativeart.Canva) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}

	c0 := color.RGBA{R: 22, G: 10, B: 44, A: 255}    // Deep Byzantium-Plum
	c1 := color.RGBA{R: 86, G: 38, B: 142, A: 255}   // Royal Velvet-Amethyst
	c2 := color.RGBA{R: 196, G: 174, B: 248, A: 255} // Luminous Wisteria-Lilac
	c3 := color.RGBA{R: 255, G: 246, B: 238, A: 255} // Whipped Mother-of-Pearl
	c4 := color.RGBA{R: 248, G: 138, B: 100, A: 255} // Sunlit Rose-Coral
	c5 := color.RGBA{R: 164, G: 38, B: 32, A: 255}   // Venetian Terracotta-Ruby

	grad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Sakura, c0, c1, c2, c3, c4, c5, c0)
	s0 := grad.SampleOklab(0.0 / 6.0)
	s1 := grad.SampleOklab(1.0 / 6.0)
	s2 := grad.SampleOklab(2.0 / 6.0)
	s3 := grad.SampleOklab(3.0 / 6.0)
	s4 := grad.SampleOklab(4.0 / 6.0)
	s5 := grad.SampleOklab(5.0 / 6.0)

	twistAmp := tac.twistAmp

	cam := render.ThinLensCamera3D{
		Pos:       render.V3(0.57, 0.78, 1.21),
		Target:    render.V3(0.09, 0.455, 0.14),
		Up:        render.V3(-0.34, 0.91, -0.22).Normalize(),
		FOVDeg:    31.0,
		FocusDist: 0.65,
		Aperture:  0.0020,
	}

	spec := render.BaroqueJuliabulbSpec{
		JuliaC:       render.V3(0.24, 0.55, 0.34),
		JuliaMix:     0.31,
		Power:        float64(tac.power),
		PolarTwist:   0.15 * twistAmp,
		ParityTwist:  0.06 * twistAmp,
		AzimuthTwist: -0.24 * twistAmp,
		Iters:        tac.iterations,
	}

	sceneFn := func(pt render.Vec3) render.Fractal3DSample {
		p0 := baroqueRotZXY(pt, -0.52, -0.04, -0.14)
		sw := 0.31 * twistAmp * math.Sin(p0.Y*2.15+0.28)
		cs, sn := math.Cos(sw), math.Sin(sw)
		q := render.V3(p0.X*cs-p0.Z*sn, p0.Y, p0.X*sn+p0.Z*cs)
		smp := render.EvalBaroqueJuliabulb3D(q, spec)
		smp.DE *= 0.80
		return smp
	}

	matFn := buildBaroqueJuliabulbShader(s0, s1, s2, s3, s4, s5, 0.846, 0.905)
	cfg := buildBaroqueRenderConfig(s0, s1, s2, s3, s4, render.V3(-0.46, 0.69, 0.56))

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)
	render.RenderThinLensFractal3D(rc, cam, sceneFn, matFn, cfg)
	c.MergeRenderCanvas(rc)
}
