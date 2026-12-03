package arts

import (
	"image/color"
	"math"
	"runtime"
	"sync"

	"github.com/jdxyw/generativeart"
	"github.com/jdxyw/generativeart/common"
	"github.com/jdxyw/generativeart/render"
)

type hyperbolicMoireFan struct {
	rings     int
	rays      int
	beatShift float64
}

// NewHyperbolicMoireFan returns a HyperbolicMoireFan generator that synthesizes
// a Jesús Rafael Soto × Julio Le Parc × Risograph Translucent Overprint Multi-Fan
// Optical Moiré Interference Print on Warm Cotton Rag Paper
// (多源光学莫尔干涉扇与孔版叠印丝网版画：双曲干涉波纹与阶梯反色棱镜):
// superposing eccentric concentric & radial-fan Risograph line screens (Carbon-Indigo,
// Electric Kingfisher Teal, Vermilion Silkscreen Red, and Luminous Solar Ochre Gold)
// across a stepped vertical polarity-inversion monolith, twin counter-positioned
// phase-shift circular lenses, and a central nested diamond angular-Moiré aperture.
func NewHyperbolicMoireFan(rings, rays int, beatShift float64) *hyperbolicMoireFan {
	if rings <= 0 {
		rings = 34
	}
	if rays <= 0 {
		rays = 48
	}
	if beatShift <= 0 {
		beatShift = 1.0
	}
	return &hyperbolicMoireFan{
		rings:     common.ConstrainInt(rings, 18, 72),
		rays:      common.ConstrainInt(rays, 24, 96),
		beatShift: common.Constrain(beatShift, 0.4, 2.0),
	}
}

// Generative renders the static HyperbolicMoireFan composition.
func (hmf *hyperbolicMoireFan) Generative(c *generativeart.Canva) {
	hmf.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping HyperbolicMoireFan animation.
func (hmf *hyperbolicMoireFan) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	minDim := math.Min(fw, fh)

	// Seamless 360° phase wrapping: phase=0.0 and phase=1.0 both map to p=0.0.
	p := phase - math.Floor(phase)
	phi := 2.0 * math.Pi * p

	seed := c.Seed()
	if seed == 0 {
		seed = 20263801
	}
	ne := common.NewNoiseEngine(seed)

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. CURATED 5-INK TATE GALLERY / RISOGRAPH SILKSCREEN PALETTE
	// Supports -palette switching via render.ResolveCyclicGradient
	// =========================================================================
	palGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Dunhuang,
		color.RGBA{R: 15, G: 20, B: 36, A: 255},   // 0.00: Deep Carbon-Indigo Ink (#0F1424)
		color.RGBA{R: 14, G: 148, B: 158, A: 255}, // 0.25: Electric Kingfisher Teal (#0E949E)
		color.RGBA{R: 244, G: 180, B: 38, A: 255}, // 0.50: Luminous Solar Ochre Gold (#F4B426)
		color.RGBA{R: 224, G: 52, B: 36, A: 255},  // 0.75: Vermilion Silkscreen Red (#E03424)
		color.RGBA{R: 15, G: 20, B: 36, A: 255},   // 1.00: Wrap
	)

	carbonIndigo := palGrad.SampleOklab(0.00)
	kingfisherTeal := palGrad.SampleOklab(0.25)
	solarOchre := palGrad.SampleOklab(0.50)
	vermilionRed := palGrad.SampleOklab(0.75)

	// Warm Museum Cotton Rag Paper ground (#F6F0E4)
	cottonPaper := color.RGBA{R: 246, G: 240, B: 228, A: 255}
	paperShadow := color.RGBA{R: 228, G: 218, B: 200, A: 255}
	regLineCol := render.LerpOklab(carbonIndigo, cottonPaper, 0.24)
	deepInkRim := render.LerpOklab(carbonIndigo, color.RGBA{R: 5, G: 8, B: 16, A: 255}, 0.55)
	prussianMid := render.LerpOklab(carbonIndigo, kingfisherTeal, 0.36)
	fieryTangerine := render.LerpOklab(vermilionRed, solarOchre, 0.48)

	// Scale ring density to gallery-grade silkscreen fineness (~52 base cycles across window)
	// so every hyperbolic Moiré interference band spans 7-8 razor-sharp carrier lines
	// while staying well above the 3.5px Nyquist limit.
	nRings := float64(hmf.rings) * 1.48
	nRays := float64(hmf.rays)
	beat := common.Constrain(hmf.beatShift, 0.5, 1.6)

	// 4% architectural museum mat border around the silkscreen print window
	const marginFrac = 0.04
	const innerSpan = 1.0 - 2.0*marginFrac
	pixScale := innerSpan * minDim
	twoPi := 2.0 * math.Pi

	// Twin eccentric Moiré wave foci positioned inside the central occluded region
	// so across the entire visible base field (Zone 0) their wave vectors intersect at
	// the acute Moiré sweet spot (10°-26°), generating bold confocal hyperbolic arches!
	fxA := 0.425 + 0.018*math.Sin(phi)
	fyA := 0.445 + 0.018*math.Cos(phi)
	fxB := 0.575 - 0.018*math.Sin(phi)
	fyB := 0.555 - 0.018*math.Cos(phi)

	// Signed distance to the Stepped Vertical Architectural Monolith Band (Zone 1):
	// Spans ux in [0.38, 0.62] across the main body (uy in [0.16, 0.84]),
	// stepping cleanly inward to ux in [0.43, 0.57] in the top & bottom architectural capitals!
	evalSteppedMonolithSD := func(ux, uy float64) float64 {
		dx := math.Abs(ux - 0.50)
		dy := math.Abs(uy - 0.50)
		// Union of main vertical column ([0.38, 0.62] x [0.16, 0.84])
		// and stepped upper/lower crown ([0.43, 0.57] x [0.04, 0.96])
		sdMain := math.Max(dx-0.120, dy-0.340)
		sdCrown := math.Max(dx-0.070, dy-0.460)
		return math.Min(sdMain, sdCrown)
	}

	// Evaluates antialiased Risograph line-screen ink coverage in [0, 1] and ink-edge rim bead
	// given continuous screen phase uScreen, local pixel pitch cyclePitchPx, and duty half-width.
	evalScreenLayer := func(uScreen, cyclePitchPx, halfWidth, nyquistAtten float64) (cov, rim float64) {
		if nyquistAtten <= 1e-4 || halfWidth <= 1e-4 {
			return 0.0, 0.0
		}
		frac := uScreen - math.Floor(uScreen)
		distToCenter := math.Abs(frac - 0.5)
		distPx := (distToCenter - halfWidth) * cyclePitchPx
		rawCov := 1.0 - common.Smoothstep(-0.42, 0.42, distPx)
		cov = rawCov * nyquistAtten
		rim = (1.0 - common.Smoothstep(0.0, 1.00, math.Abs(distPx))) * cov
		return cov, rim
	}

	// Evaluates a curved radial-hyperbolic wave screen around focus (fx, fy)
	// returning both continuous phase u and exact analytical 2D Euclidean gradient (dux, duy).
	evalCurvedRadialScreen := func(
		ux, uy, fx, fy, freq, shearX, shearY, rippleAmp, ripplePhase, timeShift float64,
	) (u, dux, duy, r float64) {
		dx := ux - fx
		dy := uy - fy
		r2 := dx*dx + dy*dy
		r = math.Sqrt(r2)
		// Smooth regularized radius avoids 1/r singularity near the focus
		rReg := math.Sqrt(r2 + 0.0004)
		invR := 1.0 / rReg
		ang := math.Atan2(dy, dx)

		// Radial envelope vanishes smoothly at r -> 0 so angular ripple has bounded gradient
		radEnv := common.Smoothstep(0.015, 0.11, r)
		sin4 := math.Sin(4.0*ang + ripplePhase)
		cos4 := math.Cos(4.0*ang + ripplePhase)

		u = rReg*freq + shearX*(ux-0.50) + shearY*(uy-0.50) + radEnv*rippleAmp*sin4 + timeShift

		// Analytical partial derivatives du/dux and du/duy
		drx := dx * invR
		dry := dy * invR
		dAngX := -dy / (r2 + 0.0008)
		dAngY := dx / (r2 + 0.0008)

		dux = freq*drx + shearX + radEnv*rippleAmp*4.0*cos4*dAngX
		duy = freq*dry + shearY + radEnv*rippleAmp*4.0*cos4*dAngY
		return
	}

	// Tate Modern Op-Art × Risograph Silkscreen Hyperbolic Moiré Compositor:
	// Renders clean, jewel-like emergent hyperbolic interference bands where:
	// - Constructive Moiré bands (uA ≈ uB mod 1) open wide cotton-paper / midnight-indigo
	//   corridors accented by a fine harmonic wire and luminous Solar-Gold intersection cores.
	// - Interleaved Moiré bands (uA - uB ≈ 0.5 mod 1) double the spatial line density with
	//   crisp alternating Carbon-Indigo and Kingfisher-Teal / Vermilion-Red / Solar-Ochre ribbons.
	shadeRisographOverprint := func(
		covA, rimA float64,
		covB, rimB float64,
		covC, rimC float64,
		deltaU, colorShift float64,
		invertPolarity bool,
		inkMicroGrain float64,
	) color.RGBA {
		// Smooth jewel-toned chromatic cycle tied directly to the hyperbolic Moiré phase deltaU:
		// Electric Kingfisher Teal -> Luminous Solar Ochre Gold -> Vermilion Silkscreen Red
		chromaWave := 0.5 + 0.5*math.Sin(deltaU*twoPi+colorShift)
		chromaT := common.Smoothstep(0.06, 0.94, chromaWave)

		var inkB, edgeB, wireCol, overlapGlow color.RGBA
		if chromaT < 0.42 {
			u := common.Smoothstep(0.0, 0.42, chromaT)
			inkB = render.LerpOklab(kingfisherTeal, render.LerpOklab(kingfisherTeal, cottonPaper, 0.14), u)
			edgeB = solarOchre
			wireCol = vermilionRed
			overlapGlow = solarOchre
		} else if chromaT < 0.58 {
			u := (chromaT - 0.42) / 0.16
			inkB = render.LerpOklab(solarOchre, vermilionRed, common.Smoothstep(0.50, 1.0, u)*0.36)
			edgeB = kingfisherTeal
			wireCol = kingfisherTeal
			overlapGlow = fieryTangerine
		} else {
			u := common.Smoothstep(0.58, 1.0, chromaT)
			inkB = render.LerpOklab(solarOchre, vermilionRed, 0.36+0.64*u)
			edgeB = solarOchre
			wireCol = kingfisherTeal
			overlapGlow = solarOchre
		}

		if !invertPolarity {
			// =================================================================
			// LIGHT POLARITY: Crisp Silkscreen Overprint on Warm Cotton Rag Paper (#F6F0E4)
			// =================================================================
			out := cottonPaper

			// 1. Fine harmonic resonance wire in the open constructive Moiré corridors
			if covC > 1e-4 {
				wInk := render.LerpOklab(wireCol, solarOchre, rimC*0.24)
				out = render.LerpOklab(out, wInk, covC*0.88)
			}

			// 2. Chromatic wave screen B (Kingfisher Teal / Solar Ochre / Vermilion Red)
			if covB > 1e-4 {
				bCol := render.LerpOklab(inkB, edgeB, rimB*0.28)
				out = render.LerpOklab(out, bCol, covB*0.96)
			}

			// 3. Structural wave screen A (Deep Carbon-Indigo) with luminous Moiré intersection!
			// Where Screen A and Screen B constructively converge (covA * covB > 0),
			// the core ignites with jewel-like Solar Ochre / Fiery Tangerine framed by Indigo rims!
			if covA > 1e-4 {
				sCol := render.LerpOklab(carbonIndigo, deepInkRim, rimA*0.26)
				if covB > 1e-4 {
					interT := covB * (1.0 - 0.45*rimA)
					sCol = render.LerpOklab(sCol, overlapGlow, interT*0.76)
					sCol = render.LerpOklab(sCol, prussianMid, rimA*covB*0.32)
				}
				out = render.LerpOklab(out, sCol, covA*0.96)
			}

			inkMax := math.Max(covA, math.Max(covB, covC))
			if inkMax > 0.05 && inkMicroGrain > 0 {
				out = render.LerpOklab(out, cottonPaper, inkMicroGrain*0.028*inkMax)
			}
			return out
		}

		// =====================================================================
		// INVERTED POLARITY: Midnight Carbon-Indigo Ground (#0F1424) with
		// Luminous Silkscreen Overprint (Warm Ivory, Solar Gold, Teal, Vermilion)
		// =====================================================================
		out := carbonIndigo
		invWire := render.LerpOklab(wireCol, solarOchre, 0.52)

		// 1. Fine harmonic resonance wire in the midnight-indigo constructive corridors
		if covC > 1e-4 {
			out = render.LerpOklab(out, invWire, covC*0.88)
		}

		// 2. Chromatic wave screen B (Electric Teal / Solar Gold / Vermilion Red)
		if covB > 1e-4 {
			bCol := render.LerpOklab(inkB, solarOchre, rimB*0.30)
			out = render.LerpOklab(out, bCol, covB*0.95)
		}

		// 3. Structural wave screen A (Warm Cotton Ivory) with Solar-Gold Moiré crest glow
		if covA > 1e-4 {
			aCol := render.LerpOklab(cottonPaper, solarOchre, rimA*0.28+covB*0.68)
			out = render.LerpOklab(out, aCol, covA*0.95)
		}

		inkMax := math.Max(covA, math.Max(covB, covC))
		if inkMax > 0.05 && inkMicroGrain > 0 {
			out = render.LerpOklab(out, carbonIndigo, inkMicroGrain*0.028*inkMax)
		}
		return out
	}

	// Subpixel 2x2 supersampling offsets inside each pixel
	subOffsets := [2]float64{0.25, 0.75}

	workers := runtime.NumCPU()
	if workers < 1 {
		workers = 1
	}

	var wg sync.WaitGroup
	for wk := 0; wk < workers; wk++ {
		y0 := (wk * h) / workers
		y1 := ((wk + 1) * h) / workers
		wg.Add(1)
		go func(rowStart, rowEnd int) {
			defer wg.Done()
			for py := rowStart; py < rowEnd; py++ {
				for px := 0; px < w; px++ {
					var accR, accG, accB float64

					fpx, fpy := float64(px), float64(py)
					fiberA := ne.Perlin2D(fpx*0.24, fpy*0.08)
					fiberB := ne.Perlin2D(fpx*0.08+71.3, fpy*0.24+37.9)
					paperGrain := (fiberA*0.55 + fiberB*0.45) * 0.0085
					inkMicro := 0.5 + 0.5*ne.Perlin2D(fpx*0.62+13.1, fpy*0.62-9.4)

					for sy := 0; sy < 2; sy++ {
						uyCanvas := (fpy + subOffsets[sy]) / fh
						for sx := 0; sx < 2; sx++ {
							uxCanvas := (fpx + subOffsets[sx]) / fw

							dxMargin := math.Min(uxCanvas-marginFrac, (1.0-marginFrac)-uxCanvas) * fw
							dyMargin := math.Min(uyCanvas-marginFrac, (1.0-marginFrac)-uyCanvas) * fh
							dWindowPx := math.Min(dxMargin, dyMargin)

							var sampleCol color.RGBA

							if dWindowPx < 0.0 {
								// Clean Tate Gallery cotton rag paper mat border + registration rule
								outerDistPx := -dWindowPx
								regAlpha := 1.0 - common.Smoothstep(0.0, 0.90, math.Abs(outerDistPx-3.5))
								basePaper := cottonPaper
								if outerDistPx < 3.5 {
									basePaper = render.LerpOklab(cottonPaper, paperShadow, 0.18)
								}
								sampleCol = render.LerpOklab(basePaper, regLineCol, regAlpha*0.76)
							} else {
								ux := common.Constrain((uxCanvas-marginFrac)/innerSpan, 0.0, 1.0)
								uy := common.Constrain((uyCanvas-marginFrac)/innerSpan, 0.0, 1.0)
								dxC, dyC := ux-0.50, uy-0.50

								// =================================================================
								// 2. MULTI-ZONE ARCHITECTURAL GEOMETRY & PAINTER'S Z-ORDER
								//   Zone 0: Base Warm Cotton Rag Paper Twin-Focus Hyperbolic Moiré
								//   Zone 1: Stepped Vertical Architectural Monolith (ux in [0.38, 0.62])
								//           with inverted Midnight Carbon-Indigo polarity!
								//   Zone 2: Upper-Right Circular Phase-Shift Lens (0.76, 0.24, R=0.185)
								//   Zone 3: Lower-Left Circular Phase-Shift Lens (0.24, 0.76, R=0.185)
								//   Zone 4: Central Nested Stepped Diamond Aperture (0.50, 0.50,
								//           outer half-diag 0.245, inner half-diag 0.130)
								// =================================================================

								// (A) Zone 1: Stepped Vertical Architectural Monolith Band
								sdMonolith := evalSteppedMonolithSD(ux, uy)

								// (B) Zone 2 & 3: Counter-Positioned Circular Phase-Shift Lenses
								rLensUR := math.Hypot(ux-0.76, uy-0.24)
								sdLensUR := rLensUR - 0.185
								rLensLL := math.Hypot(ux-0.24, uy-0.76)
								sdLensLL := rLensLL - 0.185

								// (C) Zone 4: Central Nested Stepped Diamond Aperture (L1 metric)
								// Exact Euclidean distance to L1 diamond is (|dx|+|dy| - halfDiag) / sqrt(2)
								const invSqrt2 = 0.70710678
								dDiamondL1 := math.Abs(dxC) + math.Abs(dyC)
								sdDiamondOuter := (dDiamondL1 - 0.245) * invSqrt2
								sdDiamondInner := (dDiamondL1 - 0.130) * invSqrt2

								// Cast drop-shadow offsets (subtle 4px painter's elevation)
								sdMonolithSh := evalSteppedMonolithSD(ux-0.007, uy-0.007)
								sdLensURSh := math.Hypot(ux-0.76-0.007, uy-0.24-0.007) - 0.185
								sdLensLLSh := math.Hypot(ux-0.24-0.007, uy-0.76-0.007) - 0.185
								sdDiamondSh := (math.Abs(dxC-0.008) + math.Abs(dyC-0.008) - 0.245) * invSqrt2

								zone := 0
								borderDistPx := 999.0

								if sdMonolith < 0 {
									zone = 1
									borderDistPx = math.Abs(sdMonolith) * pixScale
									// Internal architectural horizontal step hairline inside Zone 1
									if math.Abs(ux-0.50) < 0.070 {
										dInnerStep := math.Abs(math.Abs(uy-0.50)-0.340) * pixScale
										borderDistPx = math.Min(borderDistPx, dInnerStep)
									}
								}

								if sdLensUR < 0 {
									zone = 2
									// Strict Painter's Z-Order: overwrite borderDistPx so occluded Zone 1 borders never bleed through!
									borderDistPx = math.Min(math.Abs(sdLensUR), math.Abs(rLensUR-0.096)) * pixScale
								}

								if sdLensLL < 0 {
									zone = 3
									// Strict Painter's Z-Order: overwrite borderDistPx so occluded lower borders never bleed through!
									borderDistPx = math.Min(math.Abs(sdLensLL), math.Abs(rLensLL-0.096)) * pixScale
								}

								if sdDiamondOuter < 0 {
									zone = 4
									// Strict Painter's Z-Order: central diamond aperture sits at top of z-stack
									borderDistPx = math.Min(math.Abs(sdDiamondOuter), math.Abs(sdDiamondInner)) * pixScale
								}

								// Strict Painter's Z-Order for cast drop shadows:
								// A zone only receives shadows cast by zones strictly ABOVE it in z-order!
								shadowDark := 0.0
								if zone < 1 && sdMonolith >= 0 && sdMonolithSh < 0 {
									shadowDark = math.Max(shadowDark, 0.22*(1.0-common.Smoothstep(0.0, 0.018, sdMonolith)))
								}
								if zone < 2 && sdLensUR >= 0 && sdLensURSh < 0 {
									shadowDark = math.Max(shadowDark, 0.26*(1.0-common.Smoothstep(0.0, 0.019, sdLensUR)))
								}
								if zone < 3 && sdLensLL >= 0 && sdLensLLSh < 0 {
									shadowDark = math.Max(shadowDark, 0.26*(1.0-common.Smoothstep(0.0, 0.019, sdLensLL)))
								}
								if zone < 4 && sdDiamondOuter >= 0 && sdDiamondSh < 0 {
									shadowDark = math.Max(shadowDark, 0.34*(1.0-common.Smoothstep(0.0, 0.022, sdDiamondOuter)))
								}

								// =================================================================
								// 3. MULTI-SCREEN RISOGRAPH MOIRÉ INTERFERENCE EVALUATION
								// =================================================================
								var invertPol bool
								var uA, duxA, duyA float64
								var uB, duxB, duyB float64
								var nyqA, nyqB float64 = 1.0, 1.0
								var colorShift float64
								var halfWA, halfWB float64 = 0.165, 0.155

								switch zone {
								case 0:
									// Base Field: Warm Cotton Paper with twin-focus confocal hyperbolic Moiré fans
									invertPol = false
									colorShift = 0.0
									uA, duxA, duyA, _ = evalCurvedRadialScreen(
										ux, uy, fxA, fyA,
										nRings*1.00, +3.1*beat, -2.3*beat,
										0.20*beat, +phi, -2.0*p,
									)
									uB, duxB, duyB, _ = evalCurvedRadialScreen(
										ux, uy, fxB, fyB,
										nRings*1.125, -3.1*beat, +2.3*beat,
										-0.20*beat, -phi, +2.0*p,
									)

								case 1:
									// Stepped Vertical Architectural Monolith Band:
									// Inverted Midnight Carbon-Indigo ground with orthogonal hyperbolic arch Moiré!
									invertPol = true
									colorShift = math.Pi * 0.75
									halfWA, halfWB = 0.160, 0.150

									fMonoA := nRings * 1.06
									fMonoB := nRings * 1.20
									hypSq := dxC*dxC + 0.0085
									hypArch := math.Sqrt(hypSq) - 0.092
									dHypX := dxC / math.Sqrt(hypSq)

									sinY1 := math.Sin(dyC*twoPi*2.0 + phi)
									cosY1 := math.Cos(dyC*twoPi*2.0 + phi)
									sinY2 := math.Sin(dyC*twoPi*2.0 - phi)
									cosY2 := math.Cos(dyC*twoPi*2.0 - phi)

									uA = (dyC+0.56*beat*hypArch+0.13*dxC)*fMonoA + 0.22*sinY1 - 2.0*p
									duxA = (0.56*beat*dHypX + 0.13) * fMonoA
									duyA = fMonoA + 0.22*twoPi*2.0*cosY1

									uB = (dyC-0.46*beat*hypArch-0.13*dxC)*fMonoB - 0.22*sinY2 + 2.0*p + 0.25
									duxB = (-0.46*beat*dHypX - 0.13) * fMonoB
									duyB = fMonoB - 0.22*twoPi*2.0*cosY2

								case 2, 3:
									// Twin Circular Phase-Shift Lenses (UR at 0.76,0.24 & LL at 0.24,0.76):
									// Refracted dipolar hyperbolic crescent waves in outer ring +
									// counter-tilted midnight-indigo hyperbolic bullseye core!
									var lx, ly, rLens, signDir float64
									if zone == 2 {
										lx, ly = ux-0.76, uy-0.24
										rLens = rLensUR
										signDir = +1.0
									} else {
										lx, ly = ux-0.24, uy-0.76
										rLens = rLensLL
										signDir = -1.0
									}

									if rLens < 0.096 {
										// Inner lens bullseye core: inverted Midnight Carbon-Indigo polarity
										invertPol = true
										colorShift = signDir * math.Pi * 0.45
										halfWA, halfWB = 0.160, 0.150
										// Rotated 45° hyperbolic wave doublet
										rx := (lx + signDir*ly) * 0.70710678
										ry := (-signDir*lx + ly) * 0.70710678
										fCoreA := nRings * 1.16
										fCoreB := nRings * 1.30
										arch := math.Sqrt(ry*ry+0.0025) - 0.05
										dArch := ry / math.Sqrt(ry*ry+0.0025)

										uA = (rx+0.42*beat*arch)*fCoreA - 2.0*p
										duxA = fCoreA * 0.70710678 * (1.0 - signDir*0.42*beat*dArch)
										duyA = fCoreA * 0.70710678 * (signDir + 0.42*beat*dArch)

										uB = (rx-0.38*beat*arch)*fCoreB + 2.0*p + 0.50
										duxB = fCoreB * 0.70710678 * (1.0 + signDir*0.38*beat*dArch)
										duyB = fCoreB * 0.70710678 * (signDir - 0.38*beat*dArch)
									} else {
										// Outer lens annulus: 90°-refracted eccentric crescent-hyperbolic Moiré
										invertPol = false
										colorShift = -signDir * math.Pi * 0.65
										halfWA, halfWB = 0.165, 0.155
										c1x, c1y := 0.76-signDir*0.032, 0.24+signDir*0.028
										c2x, c2y := 0.76+signDir*0.032, 0.24-signDir*0.028
										if zone == 3 {
											c1x, c1y = 0.24-signDir*0.032, 0.76+signDir*0.028
											c2x, c2y = 0.24+signDir*0.032, 0.76-signDir*0.028
										}
										uA, duxA, duyA, _ = evalCurvedRadialScreen(
											ux, uy, c1x, c1y,
											nRings*1.08, -2.4*signDir, +2.8*signDir,
											0.16*beat, signDir*phi, -2.0*p,
										)
										uB, duxB, duyB, _ = evalCurvedRadialScreen(
											ux, uy, c2x, c2y,
											nRings*1.22, +2.4*signDir, -2.8*signDir,
											-0.16*beat, -signDir*phi, +2.0*p+0.50,
										)
									}

								default:
									// Zone 4: Central Nested Stepped Diamond Aperture
									if dDiamondL1 >= 0.130 {
										// Outer Diamond Ring: Seamless Counter-Spiraling Radial Spoke Fan Moiré!
										// Both Fan A and Fan B use exact integer nRays spokes around (0.50, 0.50),
										// so uA - uB has zero branch-cut discontinuity and forms bold diamond-petal Moiré rings!
										invertPol = false
										colorShift = math.Pi * 0.25
										halfWA, halfWB = 0.168, 0.158

										rC2 := dxC*dxC + dyC*dyC
										rC := math.Sqrt(rC2)
										rSafe := math.Max(rC, 0.045)
										angC := math.Atan2(dyC, dxC)

										dAngX := -dyC / (rSafe * rSafe)
										dAngY := dxC / (rSafe * rSafe)
										drX := dxC / rSafe
										drY := dyC / rSafe

										spiralA := nRings * 0.36 * beat
										spiralB := nRings * 0.32 * beat
										sin4A := math.Sin(4.0*angC + phi)
										cos4A := math.Cos(4.0*angC + phi)
										sin4B := math.Sin(4.0*angC - phi)
										cos4B := math.Cos(4.0*angC - phi)

										uA = (angC/twoPi)*nRays + rC*spiralA + 0.18*sin4A - 2.0*p
										duxA = (nRays/twoPi+0.72*cos4A)*dAngX + spiralA*drX
										duyA = (nRays/twoPi+0.72*cos4A)*dAngY + spiralA*drY

										uB = (angC/twoPi)*nRays - rC*spiralB - 0.18*sin4B + 2.0*p
										duxB = (nRays/twoPi-0.72*cos4B)*dAngX - spiralB*drX
										duyB = (nRays/twoPi-0.72*cos4B)*dAngY - spiralB*drY
									} else {
										// Inner Diamond Core: Inverted Midnight Carbon-Indigo ground
										// with high-precision hyperbolic chevron-diamond Moiré!
										invertPol = true
										colorShift = math.Pi * 1.15
										halfWA, halfWB = 0.160, 0.150

										fCoreA := nRings * 1.18
										fCoreB := nRings * 1.34
										hypX := math.Sqrt(dxC*dxC+0.0020) - 0.045
										hypY := math.Sqrt(dyC*dyC+0.0020) - 0.045
										dHypX := dxC / math.Sqrt(dxC*dxC+0.0020)
										dHypY := dyC / math.Sqrt(dyC*dyC+0.0020)

										uA = (0.72*dxC+0.68*dyC+0.48*beat*(hypX-hypY))*fCoreA - 2.0*p
										duxA = (0.72 + 0.48*beat*dHypX) * fCoreA
										duyA = (0.68 - 0.48*beat*dHypY) * fCoreA

										uB = (0.72*dxC+0.68*dyC-0.48*beat*(hypX-hypY))*fCoreB + 2.0*p + 0.50
										duxB = (0.72 - 0.48*beat*dHypX) * fCoreB
										duyB = (0.68 + 0.48*beat*dHypY) * fCoreB
									}
								}

								// Exact 2D Euclidean pixel pitch for Screen A and Screen B
								gradAPx := math.Max(1e-4, math.Hypot(duxA, duyA)/pixScale)
								pitchAPx := common.Constrain(1.0/gradAPx, 3.4, 64.0)
								nyqA *= common.Smoothstep(2.4, 3.8, pitchAPx)
								covA, rimA := evalScreenLayer(uA, pitchAPx, halfWA, nyqA)

								gradBPx := math.Max(1e-4, math.Hypot(duxB, duyB)/pixScale)
								pitchBPx := common.Constrain(1.0/gradBPx, 3.4, 64.0)
								nyqB *= common.Smoothstep(2.4, 3.8, pitchBPx)
								covB, rimB := evalScreenLayer(uB, pitchBPx, halfWB, nyqB)

								// Continuous hyperbolic Moiré beat phase deltaU = uA - uB
								deltaU := uA - uB
								// Constructive Moiré envelope: reaches 1.0 in the open constructive hyperbolic bands
								// where Screen A and Screen B align in phase, revealing a crisp harmonic wire in the valley!
								beatAlign := 0.5 + 0.5*math.Cos(deltaU*twoPi)
								wireEnv := common.Smoothstep(0.38, 0.92, beatAlign)
								uMid := 0.5*(uA+uB) + 0.50
								pitchMidPx := 0.5 * (pitchAPx + pitchBPx)
								covC, rimC := evalScreenLayer(uMid, pitchMidPx, 0.044*wireEnv, wireEnv*math.Min(nyqA, nyqB))

								sampleCol = shadeRisographOverprint(
									covA, rimA,
									covB, rimB,
									covC, rimC,
									deltaU, colorShift,
									invertPol,
									inkMicro,
								)

								// Apply subtle silkscreen cast drop shadow outside overlapping geometric windows
								if shadowDark > 1e-4 {
									sampleCol = render.LerpOklab(sampleCol, deepInkRim, shadowDark)
								}

								// Crisp Architectural Double-Hairline Registration Seam along every zone boundary
								// (Inner Solar-Ochre gold line + outer Carbon-Indigo razor frame!)
								if borderDistPx < 2.2 {
									goldLine := 1.0 - common.Smoothstep(0.0, 0.85, math.Abs(borderDistPx-1.25))
									darkLine := 1.0 - common.Smoothstep(0.0, 0.80, borderDistPx)
									sampleCol = render.LerpOklab(sampleCol, solarOchre, goldLine*0.92)
									sampleCol = render.LerpOklab(sampleCol, deepInkRim, darkLine*0.94)
								}

								// Subtle print-window edge darkening (1.2px)
								if dWindowPx < 1.2 {
									edgeDark := 1.0 - common.Smoothstep(0.0, 1.2, dWindowPx)
									sampleCol = render.LerpOklab(sampleCol, deepInkRim, edgeDark*0.58)
								}
							}

							rL, gL, bL, _ := render.ColorToLinearRGB(sampleCol)
							accR += rL
							accG += gL
							accB += bL
						}
					}

					invSamples := 0.25
					rFinal := common.Constrain(accR*invSamples+paperGrain, 0.0, 1.0)
					gFinal := common.Constrain(accG*invSamples+paperGrain*0.96, 0.0, 1.0)
					bFinal := common.Constrain(accB*invSamples+paperGrain*0.88, 0.0, 1.0)
					rc.SetPixelLinear(px, py, rFinal, gFinal, bFinal, 1.0)
				}
			}
		}(y0, y1)
	}
	wg.Wait()

	c.MergeRenderCanvas(rc)
}
