package render

import (
	"image/color"
	"math"
	"testing"

	"github.com/jdxyw/generativeart/common"
)

func TestPart12HolomorphicSACContinuityAndDEM(t *testing.T) {
	cfg := DefaultHolomorphicFractalConfig()
	cfg.MaxIter = 120
	cfg.StripeFreq = 5.0

	// Sample across an exterior escape iteration boundary and verify SAC has no step discontinuity
	cRe, cIm := -0.745, 0.113
	var prevSAC float64
	for i := 0; i <= 40; i++ {
		x := 0.58 + float64(i)*0.002
		s := EvalHolomorphicJulia(x, 0.44, cRe, cIm, 0, 0, cfg)
		if !s.Escaped {
			t.Fatalf("expected exterior point (%v, 0.44) to escape", x)
		}
		if s.StripeAvg < 0.0 || s.StripeAvg > 1.0 || math.IsNaN(s.StripeAvg) {
			t.Fatalf("invalid StripeAvg=%v", s.StripeAvg)
		}
		if s.TriIneqAvg < 0.0 || s.TriIneqAvg > 1.0 || math.IsNaN(s.TriIneqAvg) {
			t.Fatalf("invalid TriIneqAvg=%v", s.TriIneqAvg)
		}
		if s.DEM <= 0 || math.IsNaN(s.DEM) {
			t.Fatalf("expected positive DEM=%v", s.DEM)
		}
		if i > 0 && math.Abs(s.StripeAvg-prevSAC) > 0.12 {
			t.Fatalf("unexpected jump in StripeAvg across adjacent micro-step: %v -> %v", prevSAC, s.StripeAvg)
		}
		prevSAC = s.StripeAvg
	}

	// Verify interior point of Douady's Rabbit (-0.123 + 0.745i) returns bounded smooth interior metrics
	sIn := EvalHolomorphicJulia(0.0, 0.0, -0.123, 0.745, 0, 0, cfg)
	if sIn.Escaped || sIn.InteriorPot <= 0 || sIn.InteriorPot > 1.0 {
		t.Fatalf("expected bounded interior metrics, got %+v", sIn)
	}

	// Verify exact 2*pi StripePhase periodicity
	cfg0 := cfg
	cfg0.StripePhase = 0.0
	cfg2Pi := cfg
	cfg2Pi.StripePhase = 2.0 * math.Pi
	s0 := EvalHolomorphicMandelbrot(-0.745, 0.186, 0, 0, cfg0)
	s1 := EvalHolomorphicMandelbrot(-0.745, 0.186, 0, 0, cfg2Pi)
	if math.Abs(s0.StripeAvg-s1.StripeAvg) > 1e-12 {
		t.Fatalf("expected exact 2*pi StripePhase periodicity, diff=%v", math.Abs(s0.StripeAvg-s1.StripeAvg))
	}
}

func TestPart12KleinianWorleyAndMacroReliefBuffer(t *testing.T) {
	kb := EvalKleinianBotryoid3D(V3(0.35, -0.22, 0.18), V3(-0.6, 0.4, -0.3), 1.85, 0.25, 1.05, 1.0, 9)
	if kb.DE < 0 || math.IsNaN(kb.DE) || kb.BubbleDome < 0 || kb.BubbleDome > 1 {
		t.Fatalf("unexpected KleinianBotryoidSample: %+v", kb)
	}

	th, fp, rm := TerracedStrataHeight(0.43, 10.0, 0.75)
	if math.IsNaN(th) || fp < 0 || fp >= 1 || rm < 0 || rm > 1.0001 {
		t.Fatalf("unexpected TerracedStrataHeight: th=%v fp=%v rm=%v", th, fp, rm)
	}

	wc := EvalWorleyCellular2D(3.37, -1.82, 0.85, 202644)
	if wc.F1 < 0 || wc.F2 < wc.F1 || wc.EdgeDist < 0 {
		t.Fatalf("invalid WorleyCellSample: %+v", wc)
	}

	ne := common.NewNoiseEngine(2026)
	ax0, ay0, _, _ := AdvectCurlFieldRK2(ne, 0.4, -0.3, 2.2, 0.04, 0.0, 6)
	ax1, ay1, _, _ := AdvectCurlFieldRK2(ne, 0.4, -0.3, 2.2, 0.04, 2.0*math.Pi, 6)
	if math.Hypot(ax0-ax1, ay0-ay1) > 1e-12 {
		t.Fatalf("expected AdvectCurlFieldRK2 to be periodic in 2*pi")
	}

	// Render a synthetic 2x2-supersampled dome & canyon through MacroReliefBuffer + Vogel DoF
	rc := NewCanvas(64, 64)
	rc.SetRecordVector(false)
	mrb := NewMacroReliefBuffer(64, 64, 2)
	for sy := 0; sy < mrb.SH; sy++ {
		ny := float64(sy)/float64(mrb.SH)*2.0 - 1.0
		for sx := 0; sx < mrb.SW; sx++ {
			nx := float64(sx)/float64(mrb.SW)*2.0 - 1.0
			r2 := nx*nx + ny*ny
			z := math.Exp(-r2 * 2.5)
			col := color.RGBA{R: 48, G: 168, B: 146, A: 255}
			mrb.SetSample(sx, sy, z, col, 0.25, 0.65, 0.40)
		}
	}
	cfg := DefaultMacroLightingConfig()
	mrb.ShadeToCanvas(rc, cfg)
	img := rc.ResolveToRGBA(nil)
	cMid := img.RGBAAt(32, 32)
	if cMid.G == 0 && cMid.B == 0 {
		t.Fatalf("expected non-black shaded output at dome center, got %+v", cMid)
	}
}

func TestPart12ThinLensFractal3DRaymarch(t *testing.T) {
	ab := EvalAmazingBox3D(V3(0.4, -0.3, 0.2), V3(1, 1, 1), V3(0.1, -0.2, 0.3), -1.85, 0.25, 1.0, 0.14, 0.08, 8, false)
	if math.IsNaN(ab.DE) {
		t.Fatalf("EvalAmazingBox3D returned NaN")
	}
	pk := EvalPseudoKleinian3D(V3(0.2, 0.3, 0.1), V3(0.92, 0.91, 0.92), V3(0, 0, 0), 1.0, 0.25, 0.05, 8)
	if math.IsNaN(pk.DE) {
		t.Fatalf("EvalPseudoKleinian3D returned NaN")
	}
	ap := EvalApollonianSpheres3D(V3(0.2, -0.1, 0.3), V3(0, 0, 0), 1.32, 0.48, 6)
	if math.IsNaN(ap.DE) {
		t.Fatalf("EvalApollonianSpheres3D returned NaN")
	}
	bj := EvalBaroqueJuliabulb3D(V3(0.28, 0.52, 0.42), BaroqueJuliabulbSpec{
		JuliaC:       V3(0.23, 0.55, 0.35),
		JuliaMix:     0.31,
		Power:        8.0,
		PolarTwist:   -0.16,
		ParityTwist:  -0.08,
		AzimuthTwist: 0.42,
		Iters:        12,
	})
	if math.IsNaN(bj.DE) || bj.AngularVal < 0 || bj.AngularVal > 1 {
		t.Fatalf("EvalBaroqueJuliabulb3D returned invalid sample: %+v", bj)
	}

	rc := NewCanvas(64, 64)
	rc.SetRecordVector(false)
	cam := ThinLensCamera3D{
		Pos:       V3(0, 0.8, 2.8),
		Target:    V3(0, 0, 0),
		Up:        V3(0, 1, 0),
		FOVDeg:    38.0,
		FocusDist: 2.9,
		Aperture:  0.03,
	}
	cfg := DefaultThinLensRenderConfig()
	cfg.SamplesPerPixel = 2
	RenderThinLensFractal3D(rc, cam, func(p Vec3) Fractal3DSample {
		return Fractal3DSample{DE: p.Len() - 0.9, AngularVal: 0.5}
	}, func(info Fractal3DShadeInfo) Fractal3DMaterial {
		return Fractal3DMaterial{
			Albedo:       color.RGBA{R: 235, G: 185, B: 110, A: 255},
			Roughness:    0.25,
			SSS:          0.5,
			Pearlescence: 0.4,
		}
	}, cfg)
	img := rc.ResolveToRGBA(nil)
	center := img.RGBAAt(32, 32)
	if center.R < 40 {
		t.Fatalf("expected lit 3D sphere at center, got %+v", center)
	}
}

