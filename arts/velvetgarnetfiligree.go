package arts

import (
	"image/color"
	"math"

	"github.com/jdxyw/generativeart"
	"github.com/jdxyw/generativeart/common"
	"github.com/jdxyw/generativeart/render"
)

type velvetGarnetFiligree struct {
	power      int
	iterations int
	twistAmp   float64
}

// NewVelvetGarnetFiligree returns a VelvetGarnetFiligree generator that sculpts
// a 3D Thin-Lens raymarched Baroque Juliabulb macro sculpture with S-swirled fluted
// deep claret-burgundy & frosted rose-quartz valleys, Carrara alabaster-ivory silk
// saddles, and warm 24K champagne-gold & burnished honey-sienna filigree crowns.
func NewVelvetGarnetFiligree(power int, iterations int, twistAmp float64) *velvetGarnetFiligree {
	if power <= 0 {
		power = 8
	}
	if iterations <= 0 {
		iterations = 12
	}
	if twistAmp <= 0 {
		twistAmp = 1.0
	}
	return &velvetGarnetFiligree{
		power:      common.ConstrainInt(power, 5, 12),
		iterations: common.ConstrainInt(iterations, 7, 16),
		twistAmp:   common.Constrain(twistAmp, 0.3, 2.0),
	}
}

// Generative renders the static VelvetGarnetFiligree 3D macro sculpture.
func (vgf *velvetGarnetFiligree) Generative(c *generativeart.Canva) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}

	c0 := color.RGBA{R: 38, G: 7, B: 20, A: 255}     // Deep Claret-Burgundy Obsidian
	c1 := color.RGBA{R: 128, G: 24, B: 56, A: 255}   // Imperial Bordeaux-Ruby Satin
	c2 := color.RGBA{R: 236, G: 168, B: 190, A: 255} // Frosted Rose-Quartz Silk
	c3 := color.RGBA{R: 255, G: 248, B: 230, A: 255} // Carrara Alabaster-Ivory
	c4 := color.RGBA{R: 244, G: 166, B: 58, A: 255}  // Warm 24K Champagne-Apricot Gold
	c5 := color.RGBA{R: 164, G: 66, B: 14, A: 255}   // Burnished Honey-Sienna

	grad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Urushi, c0, c1, c2, c3, c4, c5, c0)
	s0 := grad.SampleOklab(0.0 / 6.0)
	s1 := grad.SampleOklab(1.0 / 6.0)
	s2 := grad.SampleOklab(2.0 / 6.0)
	s3 := grad.SampleOklab(3.0 / 6.0)
	s4 := grad.SampleOklab(4.0 / 6.0)
	s5 := grad.SampleOklab(5.0 / 6.0)

	twistAmp := vgf.twistAmp

	cam := render.ThinLensCamera3D{
		Pos:       render.V3(0.56, 0.79, 1.22),
		Target:    render.V3(0.08, 0.46, 0.14),
		Up:        render.V3(0.32, 0.92, -0.22).Normalize(),
		FOVDeg:    31.0,
		FocusDist: 0.66,
		Aperture:  0.0020,
	}

	spec := render.BaroqueJuliabulbSpec{
		JuliaC:       render.V3(0.23, 0.55, 0.35),
		JuliaMix:     0.31,
		Power:        float64(vgf.power),
		PolarTwist:   -0.16 * twistAmp,
		ParityTwist:  -0.08 * twistAmp,
		AzimuthTwist: 0.42 * twistAmp,
		Iters:        vgf.iterations,
	}

	sceneFn := func(pt render.Vec3) render.Fractal3DSample {
		p0 := baroqueRotZXY(pt, 0.58, 0.05, 0.18)
		sw := -0.32 * twistAmp * math.Sin(p0.Y*2.15-0.20)
		cs, sn := math.Cos(sw), math.Sin(sw)
		q := render.V3(p0.X*cs-p0.Z*sn, p0.Y, p0.X*sn+p0.Z*cs)
		smp := render.EvalBaroqueJuliabulb3D(q, spec)
		smp.DE *= 0.82
		return smp
	}

	matFn := buildBaroqueJuliabulbShader(s0, s1, s2, s3, s4, s5, 0.838, 0.898)
	cfg := buildBaroqueRenderConfig(s0, s1, s2, s3, s4, render.V3(-0.46, 0.69, 0.56))

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)
	render.RenderThinLensFractal3D(rc, cam, sceneFn, matFn, cfg)
	c.MergeRenderCanvas(rc)
}
