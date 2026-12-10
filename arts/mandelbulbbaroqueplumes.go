package arts

import (
	"image/color"
	"math"

	"github.com/jdxyw/generativeart"
	"github.com/jdxyw/generativeart/common"
	"github.com/jdxyw/generativeart/render"
)

type mandelbulbBaroquePlumes struct {
	power      int
	iterations int
	twistAmp   float64
}

// NewMandelbulbBaroquePlumes returns a MandelbulbBaroquePlumes generator that sculpts
// a 3D Thin-Lens raymarched Power-P Mandelbulb macro sculpture with S-swirled fluted
// Prussian-cerulean & frosted ice-blue valleys, warm cream-ivory silk saddles, and
// porous golden-peach & burnt-amber Baroque cauliflower rosette crowns.
func NewMandelbulbBaroquePlumes(power int, iterations int, twistAmp float64) *mandelbulbBaroquePlumes {
	if power <= 0 {
		power = 8
	}
	if iterations <= 0 {
		iterations = 12
	}
	if twistAmp <= 0 {
		twistAmp = 1.0
	}
	return &mandelbulbBaroquePlumes{
		power:      common.ConstrainInt(power, 5, 12),
		iterations: common.ConstrainInt(iterations, 7, 16),
		twistAmp:   common.Constrain(twistAmp, 0.3, 2.0),
	}
}

func mbpLerpRGBA(a, b color.RGBA, t float64) color.RGBA {
	t = common.Clamp01(t)
	return color.RGBA{
		R: uint8(common.Constrain(math.Round(float64(a.R)+(float64(b.R)-float64(a.R))*t), 0, 255)),
		G: uint8(common.Constrain(math.Round(float64(a.G)+(float64(b.G)-float64(a.G))*t), 0, 255)),
		B: uint8(common.Constrain(math.Round(float64(a.B)+(float64(b.B)-float64(a.B))*t), 0, 255)),
		A: 255,
	}
}

func mbpEvalMultiStop6(s0, s1, s2, s3, s4, s5 color.RGBA, u float64) color.RGBA {
	u = common.Clamp01(u) * 5.0
	switch {
	case u < 1.0:
		return mbpLerpRGBA(s0, s1, u)
	case u < 2.0:
		return mbpLerpRGBA(s1, s2, u-1.0)
	case u < 3.0:
		return mbpLerpRGBA(s2, s3, u-2.0)
	case u < 4.0:
		return mbpLerpRGBA(s3, s4, u-3.0)
	default:
		return mbpLerpRGBA(s4, s5, u-4.0)
	}
}

// Generative renders the static MandelbulbBaroquePlumes 3D macro sculpture.
func (mbp *mandelbulbBaroquePlumes) Generative(c *generativeart.Canva) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}

	// Curated Baroque plume palette stops (Deep Prussian Sapphire -> Luminous Aegean-Cerulean ->
	// Frosted Ice-Azure -> Warm Cream-Ivory Silk -> Rich Honey-Apricot -> Deep Burnt-Amber)
	c0 := color.RGBA{R: 11, G: 34, B: 64, A: 255}    // #0B2240 Deep Prussian Sapphire
	c1 := color.RGBA{R: 43, G: 110, B: 158, A: 255}  // #2B6E9E Luminous Aegean-Cerulean
	c2 := color.RGBA{R: 174, G: 222, B: 246, A: 255} // #AEDEF6 Frosted Ice-Azure
	c3 := color.RGBA{R: 255, G: 246, B: 220, A: 255} // #FFF6DC Warm Cream-Ivory Silk
	c4 := color.RGBA{R: 242, G: 158, B: 56, A: 255}  // #F29E38 Rich Honey-Apricot
	c5 := color.RGBA{R: 168, G: 62, B: 14, A: 255}   // #A83E0E Deep Burnt-Amber

	grad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Canyon, c0, c1, c2, c3, c4, c5, c0)
	s0 := grad.SampleOklab(0.0 / 6.0)
	s1 := grad.SampleOklab(1.0 / 6.0)
	s2 := grad.SampleOklab(2.0 / 6.0)
	s3 := grad.SampleOklab(3.0 / 6.0)
	s4 := grad.SampleOklab(4.0 / 6.0)
	s5 := grad.SampleOklab(5.0 / 6.0)
	peachGold := mbpLerpRGBA(s4, s3, 0.22)
	warmAmberGlow := mbpLerpRGBA(s4, s5, 0.42)
	ceruleanGlow := mbpLerpRGBA(s1, s2, 0.38)

	powerF := float64(mbp.power)
	iters := mbp.iterations
	twistAmp := mbp.twistAmp
	polarTwist := 0.16 * twistAmp

	cam := render.ThinLensCamera3D{
		Pos:       render.V3(0.55, 0.80, 1.19),
		Target:    render.V3(0.09, 0.465, 0.14),
		Up:        render.V3(-0.16, 0.96, -0.22).Normalize(),
		FOVDeg:    31.5,
		FocusDist: 0.63,
		Aperture:  0.0020,
	}

	spec := render.BaroqueJuliabulbSpec{
		JuliaC:     render.V3(0.315, 0.56, 0.34),
		JuliaMix:   0.32,
		Power:      powerF,
		PolarTwist: polarTwist,
		BaseTiltX:  0.067 * twistAmp,
		BaseTiltZ:  0.027 * twistAmp,
		Iters:      iters,
	}

	sceneFn := func(pt render.Vec3) render.Fractal3DSample {
		sw := 0.32 * twistAmp * math.Sin(pt.Y*2.1+0.35)
		cs, sn := math.Cos(sw), math.Sin(sw)
		q := render.Vec3{
			X: pt.X*cs - pt.Z*sn,
			Y: pt.Y,
			Z: pt.X*sn + pt.Z*cs,
		}
		smp := render.EvalBaroqueJuliabulb3D(q, spec)
		smp.DE *= 0.82
		return smp
	}

	matFn := func(info render.Fractal3DShadeInfo) render.Fractal3DMaterial {
		rad := info.Pos.Len()
		flute := common.Clamp01(info.Sample.AngularVal)
		planeRibbon := math.Exp(-info.Sample.TrapPlane * 4.6)
		minRMetric := common.Clamp01((info.Sample.TrapMinR2 - 0.15) / 0.58)
		aoCrevice := 1.0 - info.AO

		// Crisp radial & fluted separation:
		//   rad < 0.835: glossy fluted Prussian-sapphire & cerulean-ice valleys
		//   0.835..0.895: luminous cream-ivory silk collar (zero muddy grey-brown!)
		//   rad > 0.895: tack-sharp honey-apricot & burnt-amber Baroque cauliflower crowns
		radMod := rad + 0.016*(flute-0.5) - 0.010*planeRibbon
		crownMask := common.Smoothstep(0.835, 0.895, radMod)
		collarBand := 4.0 * crownMask * (1.0 - crownMask)
		deepValley := 1.0 - common.Smoothstep(0.68, 0.835, radMod)

		// Fluted slate-cerulean valley coordinate u in [0.02, 0.48]
		valleyU := 0.07 + 0.28*flute + 0.15*planeRibbon - 0.08*deepValley - 0.09*aoCrevice
		valleyU = common.Constrain(valleyU, 0.02, 0.48)

		// Baroque cauliflower crown coordinate u in [0.62, 0.99] with rich amber-sienna depth
		crownDepth := common.Smoothstep(0.88, 1.03, radMod)
		crownU := 0.65 + 0.22*crownDepth + 0.14*(1.0-minRMetric) + 0.13*aoCrevice - 0.06*planeRibbon
		crownU = common.Constrain(crownU, 0.62, 0.99)

		valleyCol := mbpEvalMultiStop6(s0, s1, s2, s3, s4, s5, valleyU)
		crownCol := mbpEvalMultiStop6(s0, s1, s2, s3, s4, s5, crownU)

		// Route the transition strictly through pure luminous warm cream-ivory silk (s3)
		// with warm honey-gold in collar crevices so cool sky light never turns ivory grey.
		albedo := mbpLerpRGBA(valleyCol, crownCol, crownMask)
		if collarBand > 0.02 {
			ivorySilk := mbpLerpRGBA(s3, s4, 0.36*aoCrevice+0.12*crownMask)
			albedo = mbpLerpRGBA(albedo, ivorySilk, collarBand*0.76)
		}

		// Highlight outermost convex cauliflower floret buds with warm cream-ivory silk
		crestTip := crownMask * common.Smoothstep(0.58, 0.92, info.Thickness) * common.Smoothstep(0.55, 0.92, info.AO) * (1.0 - 0.45*crownDepth)
		if crestTip > 0.01 {
			albedo = mbpLerpRGBA(albedo, s3, crestTip*0.38)
		}

		// Highlight raised fluted valley ribs with crisp frosted ice-azure sheen
		fluteCrest := (1.0 - crownMask) * common.Smoothstep(0.46, 0.86, flute+0.38*planeRibbon+0.22*info.Thickness) * info.AO
		if fluteCrest > 0.01 {
			albedo = mbpLerpRGBA(albedo, s2, fluteCrest*0.44)
		}

		roughness := 0.12*(1.0-crownMask) + 0.40*crownMask - 0.03*planeRibbon
		pearlescence := 0.05*(1.0-crownMask) + 0.015*crownMask
		sss := 0.30*(1.0-crownMask) + 0.78*crownMask + 0.16*collarBand
		sssTint := mbpLerpRGBA(ceruleanGlow, peachGold, common.Smoothstep(0.20, 0.70, crownMask))

		// Warm honey-amber subsurface cavity bounce in cauliflower/collar pores & cerulean glow in flutes
		// prevents cool sky ambient from greying out warm crevices.
		emitCol := mbpLerpRGBA(s1, warmAmberGlow, common.Smoothstep(0.18, 0.65, crownMask))
		emitStr := 0.038*(1.0-crownMask)*(0.35+0.65*planeRibbon) + (0.065*crownMask+0.045*collarBand)*(0.35+0.65*aoCrevice)

		return render.Fractal3DMaterial{
			Albedo:       albedo,
			Roughness:    common.Constrain(roughness, 0.10, 0.55),
			SSS:          common.Clamp01(sss),
			SSSTint:      sssTint,
			Pearlescence: common.Clamp01(pearlescence),
			Emission:     emitCol,
			EmissionStr:  emitStr,
		}
	}

	cfg := render.DefaultThinLensRenderConfig()
	cfg.MaxSteps = 160
	cfg.MinDist = 0.05
	cfg.MaxDist = 5.0
	cfg.PixelConeScale = 0.25
	cfg.AOScale = 0.045
	cfg.AOStrength = 1.24
	cfg.ShadowStrength = 0.64
	cfg.ShadowSoftness = 12.0
	cfg.SSSStrength = 0.86
	cfg.FogDensity = 0.07
	cfg.Exposure = 1.10
	cfg.Vibrance = 0.25
	cfg.KeyDir = render.V3(-0.46, 0.68, 0.57).Normalize()
	cfg.KeyColor = color.RGBA{R: 255, G: 244, B: 220, A: 255}
	cfg.KeyIntensity = 1.58
	cfg.SkyColor = mbpLerpRGBA(s2, s3, 0.22)
	cfg.SkyIntensity = 0.60
	cfg.RimColor = s4
	cfg.RimIntensity = 0.48
	cfg.BgTopColor = mbpLerpRGBA(color.RGBA{R: 10, G: 22, B: 38, A: 255}, s0, 0.45)
	cfg.BgBottomColor = mbpLerpRGBA(color.RGBA{R: 22, G: 44, B: 68, A: 255}, s1, 0.35)
	cfg.FogColor = mbpLerpRGBA(color.RGBA{R: 16, G: 32, B: 52, A: 255}, s0, 0.50)

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)
	render.RenderThinLensFractal3D(rc, cam, sceneFn, matFn, cfg)
	c.MergeRenderCanvas(rc)
}
