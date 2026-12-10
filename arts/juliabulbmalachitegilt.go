package arts

import (
	"image/color"
	"math"

	"github.com/jdxyw/generativeart"
	"github.com/jdxyw/generativeart/common"
	"github.com/jdxyw/generativeart/render"
)

type juliabulbMalachiteGilt struct {
	power      int
	iterations int
	twistAmp   float64
}

// NewJuliabulbMalachiteGilt returns a JuliabulbMalachiteGilt generator that sculpts
// a 3D Thin-Lens raymarched Baroque Juliabulb macro sculpture with fluted malachite-jade
// & frosted celadon valleys, Meissen porcelain-ivory collars, and 24K honey-gold &
// burnished amber-bronze cauliflower crowns.
func NewJuliabulbMalachiteGilt(power int, iterations int, twistAmp float64) *juliabulbMalachiteGilt {
	if power <= 0 {
		power = 7
	}
	if iterations <= 0 {
		iterations = 12
	}
	if twistAmp <= 0 {
		twistAmp = 1.0
	}
	return &juliabulbMalachiteGilt{
		power:      common.ConstrainInt(power, 5, 12),
		iterations: common.ConstrainInt(iterations, 7, 16),
		twistAmp:   common.Constrain(twistAmp, 0.3, 2.0),
	}
}

// Generative renders the static JuliabulbMalachiteGilt 3D macro sculpture.
func (jmg *juliabulbMalachiteGilt) Generative(c *generativeart.Canva) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}

	c0 := color.RGBA{R: 7, G: 36, B: 30, A: 255}     // Deep Malachite-Obsidian
	c1 := color.RGBA{R: 18, G: 114, B: 90, A: 255}   // Imperial Emerald-Jade
	c2 := color.RGBA{R: 152, G: 232, B: 206, A: 255} // Frosted Celadon-Mint
	c3 := color.RGBA{R: 255, G: 247, B: 224, A: 255} // Meissen Porcelain-Ivory
	c4 := color.RGBA{R: 244, G: 162, B: 52, A: 255}  // Rich 24K Honey-Gold
	c5 := color.RGBA{R: 164, G: 62, B: 12, A: 255}   // Deep Burnished Amber-Bronze

	grad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Klimt, c0, c1, c2, c3, c4, c5, c0)
	s0 := grad.SampleOklab(0.0 / 6.0)
	s1 := grad.SampleOklab(1.0 / 6.0)
	s2 := grad.SampleOklab(2.0 / 6.0)
	s3 := grad.SampleOklab(3.0 / 6.0)
	s4 := grad.SampleOklab(4.0 / 6.0)
	s5 := grad.SampleOklab(5.0 / 6.0)

	twistAmp := jmg.twistAmp

	cam := render.ThinLensCamera3D{
		Pos:       render.V3(-0.54, 0.81, 1.22),
		Target:    render.V3(-0.08, 0.47, 0.14),
		Up:        render.V3(0.22, 0.95, -0.21).Normalize(),
		FOVDeg:    31.0,
		FocusDist: 0.65,
		Aperture:  0.0020,
	}

	spec := render.BaroqueJuliabulbSpec{
		JuliaC:       render.V3(0.21, 0.56, 0.34),
		JuliaMix:     0.30,
		Power:        float64(jmg.power),
		PolarTwist:   0.15 * twistAmp,
		ParityTwist:  0.05 * twistAmp,
		AzimuthTwist: -0.10 * twistAmp,
		Iters:        jmg.iterations,
	}

	sceneFn := func(pt render.Vec3) render.Fractal3DSample {
		p0 := render.V3(-pt.X, pt.Y, pt.Z)
		sw := 0.30 * twistAmp * math.Sin(p0.Y*2.1+0.30)
		cs, sn := math.Cos(sw), math.Sin(sw)
		q := render.V3(p0.X*cs-p0.Z*sn, p0.Y, p0.X*sn+p0.Z*cs)
		smp := render.EvalBaroqueJuliabulb3D(q, spec)
		smp.DE *= 0.82
		return smp
	}

	matFn := buildBaroqueJuliabulbShader(s0, s1, s2, s3, s4, s5, 0.835, 0.896)
	cfg := buildBaroqueRenderConfig(s0, s1, s2, s3, s4, render.V3(0.46, 0.68, 0.57))

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)
	render.RenderThinLensFractal3D(rc, cam, sceneFn, matFn, cfg)
	c.MergeRenderCanvas(rc)
}
