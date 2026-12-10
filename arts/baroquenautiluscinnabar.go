package arts

import (
	"image/color"
	"math"

	"github.com/jdxyw/generativeart"
	"github.com/jdxyw/generativeart/common"
	"github.com/jdxyw/generativeart/render"
)

type baroqueNautilusCinnabar struct {
	power      int
	iterations int
	twistAmp   float64
}

// NewBaroqueNautilusCinnabar returns a BaroqueNautilusCinnabar generator that sculpts
// a 3D Thin-Lens raymarched Power-P Baroque Juliabulb nautilus macro sculpture with
// fluted peacock-cyan & sea-glass aqua valleys, warm pearl-cream silk collars, and
// molten copper-tangerine & roasted cinnabar-crimson cauliflower rosette crowns.
func NewBaroqueNautilusCinnabar(power int, iterations int, twistAmp float64) *baroqueNautilusCinnabar {
	if power <= 0 {
		power = 6
	}
	if iterations <= 0 {
		iterations = 12
	}
	if twistAmp <= 0 {
		twistAmp = 1.0
	}
	return &baroqueNautilusCinnabar{
		power:      common.ConstrainInt(power, 5, 12),
		iterations: common.ConstrainInt(iterations, 7, 16),
		twistAmp:   common.Constrain(twistAmp, 0.3, 2.0),
	}
}

// Generative renders the static BaroqueNautilusCinnabar 3D macro sculpture.
func (bnc *baroqueNautilusCinnabar) Generative(c *generativeart.Canva) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}

	c0 := color.RGBA{R: 8, G: 30, B: 42, A: 255}     // Abyssal Petrol-Teal
	c1 := color.RGBA{R: 20, G: 112, B: 138, A: 255}  // Kingfisher Peacock-Cyan
	c2 := color.RGBA{R: 154, G: 232, B: 238, A: 255} // Frosted Sea-Glass Aqua
	c3 := color.RGBA{R: 255, G: 246, B: 224, A: 255} // Warm Pearl-Cream
	c4 := color.RGBA{R: 246, G: 122, B: 44, A: 255}  // Molten Copper-Tangerine
	c5 := color.RGBA{R: 158, G: 34, B: 18, A: 255}   // Roasted Cinnabar-Crimson

	grad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Dunhuang, c0, c1, c2, c3, c4, c5, c0)
	s0 := grad.SampleOklab(0.0 / 6.0)
	s1 := grad.SampleOklab(1.0 / 6.0)
	s2 := grad.SampleOklab(2.0 / 6.0)
	s3 := grad.SampleOklab(3.0 / 6.0)
	s4 := grad.SampleOklab(4.0 / 6.0)
	s5 := grad.SampleOklab(5.0 / 6.0)

	twistAmp := bnc.twistAmp

	cam := render.ThinLensCamera3D{
		Pos:       render.V3(0.58, 0.76, 1.23),
		Target:    render.V3(0.07, 0.45, 0.14),
		Up:        render.V3(0.24, 0.94, -0.22).Normalize(),
		FOVDeg:    31.5,
		FocusDist: 0.66,
		Aperture:  0.0020,
	}

	spec := render.BaroqueJuliabulbSpec{
		JuliaC:       render.V3(0.20, 0.57, 0.33),
		JuliaMix:     0.29,
		Power:        float64(bnc.power),
		PolarTwist:   0.18 * twistAmp,
		AzimuthTwist: 0.34 * twistAmp,
		BaseTiltZ:    0.06 * twistAmp,
		Iters:        bnc.iterations,
	}

	sceneFn := func(pt render.Vec3) render.Fractal3DSample {
		p0 := baroqueRotZXY(pt, -0.26, -0.05, 0.20)
		sw := 0.34 * twistAmp * math.Sin(p0.Y*2.0+0.45)
		cs, sn := math.Cos(sw), math.Sin(sw)
		q := render.V3(p0.X*cs-p0.Z*sn, p0.Y, p0.X*sn+p0.Z*cs)
		smp := render.EvalBaroqueJuliabulb3D(q, spec)
		smp.DE *= 0.82
		return smp
	}

	matFn := buildBaroqueJuliabulbShader(s0, s1, s2, s3, s4, s5, 0.828, 0.892)
	cfg := buildBaroqueRenderConfig(s0, s1, s2, s3, s4, render.V3(0.42, 0.70, 0.58))

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)
	render.RenderThinLensFractal3D(rc, cam, sceneFn, matFn, cfg)
	c.MergeRenderCanvas(rc)
}
