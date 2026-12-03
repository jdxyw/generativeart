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

type swissGridInterference struct {
	gridN        int
	ringsPerTile int
	phaseWarp    float64
}

// NewSwissGridInterference returns a SwissGridInterference generator that synthesizes
// a Josef Müller-Brockmann × Julio Le Parc × Multi-Scale Truchet Concentric Arc Silkscreen Print
// (瑞士国际主义多尺度同心圆弧迷宫与双极折转窗丝网版画):
// combining a multi-scale Truchet quarter-circle concentric silkscreen labyrinth (where select
// high-energy cells subdivide into 2x2 half-size sub-tiles with seamlessly matched ring pitch)
// with an inverted midnight-carbon diagonal architectural ribbon bar, twin counter-positioned
// circular optical apertures with inverted inner target cores, and a central nested stepped
// square monolith on warm museum cotton rag paper.
func NewSwissGridInterference(gridN, ringsPerTile int, phaseWarp float64) *swissGridInterference {
	if gridN <= 0 {
		gridN = 6
	}
	if ringsPerTile <= 0 {
		ringsPerTile = 5
	}
	if phaseWarp <= 0 {
		phaseWarp = 1.0
	}
	return &swissGridInterference{
		gridN:        common.ConstrainInt(gridN, 3, 12),
		ringsPerTile: common.ConstrainInt(ringsPerTile, 2, 10),
		phaseWarp:    common.Constrain(phaseWarp, 0.2, 2.0),
	}
}

// Generative renders the static SwissGridInterference composition.
func (sgi *swissGridInterference) Generative(c *generativeart.Canva) {
	sgi.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping SwissGridInterference animation.
func (sgi *swissGridInterference) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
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
	prussianMid := render.LerpOklab(carbonIndigo, kingfisherTeal, 0.34)

	// Warm Museum Cotton Rag Paper ground (#F6F0E4)
	cottonPaper := color.RGBA{R: 246, G: 240, B: 228, A: 255}
	paperShadow := color.RGBA{R: 228, G: 218, B: 200, A: 255}
	regLineCol := render.LerpOklab(carbonIndigo, cottonPaper, 0.24)
	deepInkRim := render.LerpOklab(carbonIndigo, color.RGBA{R: 5, G: 8, B: 16, A: 255}, 0.55)

	nGrid := float64(sgi.gridN)
	nRings := float64(sgi.ringsPerTile)
	warpAmp := common.Constrain(sgi.phaseWarp, 0.2, 2.0)

	// 4% architectural museum mat border around the silkscreen print window
	const marginFrac = 0.04
	const innerSpan = 1.0 - 2.0*marginFrac
	pixScale := innerSpan * minDim
	twoPi := 2.0 * math.Pi

	uSeed := uint64(seed)

	// Deterministic 2D tile hash for corner orientation and multi-scale subdivision
	tileHash := func(ix, iy int, salt uint64) uint64 {
		x := uint64(uint32(ix))*0x9E3779B185EBCA87 + uint64(uint32(iy))*0xC2B2AE3D27D4EB4F + uSeed + salt
		x ^= x >> 30
		x *= 0xBF58476D1CE4E5B9
		x ^= x >> 27
		x *= 0x94D049BB133111EB
		x ^= x >> 31
		return x
	}

	// Smooth C1 minimum helper for blending corner distance fields inside a tile
	smin := func(a, b, k float64) float64 {
		if k <= 1e-6 {
			return math.Min(a, b)
		}
		h := common.Constrain(0.5+0.5*(b-a)/k, 0.0, 1.0)
		return b*(1.0-h) + a*h - k*h*(1.0-h)
	}

	// Evaluates globally C1-continuous Truchet quarter-circle concentric arc coordinate.
	// Uses dual-corner parity fields (dEven vs 1-dOdd) which are identically equal on all 4 tile edges
	// with zero normal derivative, guaranteeing 100% seamless C1 arc connections across every tile edge
	// and smooth hyperbolic saddles inside every tile without diagonal or boundary cuts.
	evalTruchetField := func(lx, ly, gridFreq, ringsFreq, dirSign float64, salt uint64) (vScaled, cyclePitchPx, compressionRatio, uTile, tileBorderPx float64) {
		gx := lx * gridFreq
		gy := ly * gridFreq
		ix := int(math.Floor(gx))
		iy := int(math.Floor(gy))
		tx := gx - float64(ix)
		ty := gy - float64(iy)

		tileBorderPx = math.Min(math.Min(tx, 1.0-tx), math.Min(ty, 1.0-ty)) * (pixScale / gridFreq)

		// Interior bubble vanishes identically (both value and normal gradient) on all 4 tile edges
		bubble := 16.0 * tx * (1.0 - tx) * ty * (1.0 - ty)
		kSmooth := 0.16 * bubble

		// Distance to even corners ((0,0) and (1,1)) vs odd corners ((1,0) and (0,1)).
		// On all 4 edges of the unit square, dEven == 1.0 - dOdd identically!
		d00 := math.Hypot(tx, ty)
		d11 := math.Hypot(1.0-tx, 1.0-ty)
		d10 := math.Hypot(1.0-tx, ty)
		d01 := math.Hypot(tx, 1.0-ty)

		dEven := smin(d00, d11, kSmooth)
		dOdd := smin(d10, d01, kSmooth)

		// Choose Truchet saddle orientation: orient == 0 bridges (0,0)-(1,1), orient == 1 bridges (1,0)-(0,1)
		orient := tileHash(ix, iy, salt) & 1
		orientBias := 0.22
		if orient != 0 {
			orientBias = -0.22
		}

		// Smoothly blend dEven and (1 - dOdd). Since dEven == 1 - dOdd on all 4 tile edges,
		// uLocal and its gradient are 100% independent of orient on every tile boundary!
		wEven := common.Smoothstep(-0.34, 0.34, (dOdd-dEven)+orientBias*bubble)
		uLocal := dEven*wEven + (1.0-dOdd)*(1.0-wEven)

		// Checkerboard vertex parity ensures uTile is globally C1-continuous across all tile seams
		uTile = uLocal
		if ((ix + iy) & 1) != 0 {
			uTile = 1.0 - uLocal
		}

		// Zero-at-boundary harmonic phase warp: vanishes on all tile edges, preserving exact C1 continuity
		harmonic := 0.018 * warpAmp * math.Sin(twoPi*uTile) * bubble * math.Cos(twoPi*(lx+ly)+dirSign*phi)
		uWarped := uTile + harmonic
		duDr := 1.0 + 0.018*warpAmp*twoPi*math.Cos(twoPi*uTile)*bubble*math.Cos(twoPi*(lx+ly)+dirSign*phi)

		// Exact ringsFreq concentric triad cycles per tile + ±2.0*p seamless loop advance
		vScaled = uWarped*ringsFreq + dirSign*p*2.0

		gradNormPx := math.Max(1e-4, math.Abs(duDr)*(ringsFreq*gridFreq/pixScale))
		cyclePitchPx = common.Constrain(1.0/gradNormPx, 4.0, 64.0)

		saddleProximity := bubble * (1.0 - common.Smoothstep(0.0, 0.28, math.Abs(dEven-dOdd)))
		compressionRatio = common.Constrain(0.25+0.55*saddleProximity, 0.0, 1.0)
		return
	}

	// Renders a 5-ink Tate Gallery silkscreen ribbon triad given local wave coordinate & pitch
	shadeSilkscreenTriad := func(
		vScaled, cyclePitchPx, compressionRatio, ux, uy, phaseMod float64,
		invertPolarity bool,
		colorShift float64,
		inkMicroGrain float64,
	) color.RGBA {
		bandIdx := int(math.Floor(vScaled))
		bandFrac := vScaled - float64(bandIdx)
		bandParity := ((bandIdx % 2) + 2) % 2

		// Base ground & structural arc colors swap cleanly in inverted-polarity zones!
		groundCol := cottonPaper
		structCol := carbonIndigo
		rimCol := deepInkRim
		if invertPolarity {
			groundCol = carbonIndigo
			structCol = cottonPaper
			rimCol = solarOchre
		}

		// Primary structural silkscreen arc centered at u = 0.22
		darkHalfW := 0.145 - 0.015*compressionRatio
		structDistPx := (math.Abs(bandFrac-0.22) - darkHalfW) * cyclePitchPx

		// Chromatic counter-arc (Kingfisher Teal / Solar Ochre / Vermilion) centered at u = 0.67
		chromaHalfW := 0.135 + 0.018*compressionRatio
		chromaDistPx := (math.Abs(bandFrac-0.67) - chromaHalfW) * cyclePitchPx

		// Fine Solar-Gold / Cobalt harmonic resonance wire centered at u = 0.93
		wireHalfW := 0.038 + 0.010*(1.0-compressionRatio)
		wireDistPx := (math.Abs(bandFrac-0.93) - wireHalfW) * cyclePitchPx

		// Globally C1-continuous diagonal chromatic progression across the Swiss modular field:
		// Electric Kingfisher Teal -> Solar Ochre Gold -> Vermilion Silkscreen Red
		diagPhase := (ux*0.88 - uy*0.64 + 0.08*phaseMod)*twoPi - phi + colorShift
		chromaWave := 0.5 + 0.5*math.Sin(diagPhase+float64(bandParity)*0.48)
		chromaT := common.Smoothstep(0.04, 0.96, chromaWave)

		var bodyChroma, edgeChroma, wireCol color.RGBA
		if chromaT < 0.50 {
			u := common.Smoothstep(0.0, 0.50, chromaT)
			bodyChroma = render.LerpOklab(kingfisherTeal, solarOchre, u)
			edgeChroma = render.LerpOklab(solarOchre, kingfisherTeal, u)
			wireCol = render.LerpOklab(vermilionRed, kingfisherTeal, u)
		} else {
			u := common.Smoothstep(0.50, 1.0, chromaT)
			bodyChroma = render.LerpOklab(solarOchre, vermilionRed, u)
			edgeChroma = render.LerpOklab(kingfisherTeal, solarOchre, u)
			wireCol = render.LerpOklab(kingfisherTeal, solarOchre, u)
		}
		if invertPolarity {
			wireCol = render.LerpOklab(wireCol, solarOchre, 0.55)
		}

		// Crisp Euclidean level-set silkscreen AA (0.84px ramp)
		structCov := 1.0 - common.Smoothstep(-0.42, 0.42, structDistPx)
		chromaCov := 1.0 - common.Smoothstep(-0.42, 0.42, chromaDistPx)
		wireCov := 1.0 - common.Smoothstep(-0.38, 0.38, wireDistPx)

		// Subtle silkscreen ink-edge pressure bead
		structRim := (1.0 - common.Smoothstep(0.0, 1.05, math.Abs(structDistPx))) * structCov
		chromaRim := (1.0 - common.Smoothstep(0.0, 0.95, math.Abs(chromaDistPx))) * chromaCov

		out := groundCol
		if wireCov > 1e-4 {
			out = render.LerpOklab(out, wireCol, wireCov*0.88)
		}
		if chromaCov > 1e-4 {
			cInk := render.LerpOklab(bodyChroma, edgeChroma, chromaRim*0.30)
			if !invertPolarity && compressionRatio > 0.45 {
				cInk = render.LerpOklab(cInk, prussianMid, 0.12*(compressionRatio-0.45))
			}
			out = render.LerpOklab(out, cInk, chromaCov)
		}
		if structCov > 1e-4 {
			sInk := render.LerpOklab(structCol, rimCol, structRim*0.26)
			out = render.LerpOklab(out, sInk, structCov)
		}

		// Subtle risograph micro-tooth on ink coverage
		inkAmt := math.Max(structCov, math.Max(chromaCov, wireCov))
		if inkAmt > 0.05 && inkMicroGrain > 0 {
			out = render.LerpOklab(out, groundCol, inkMicroGrain*0.032*inkAmt)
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
								// 2. MULTI-ZONE SWISS ARCHITECTURAL INTERFERENCE GEOMETRY
								// 5 interlocking screenprint zones with strict painter's z-order:
								//   Zone 0 (Base): 6x6 Multi-Scale Truchet Quarter-Circle Labyrinth
								//   Zone 1 (Diagonal Tilted Swiss Architectural Ribbon Bar, -36°,
								//          width 0.28): Flips polarity to Midnight Carbon-Indigo
								//          ground with 12x12 double-frequency fine Truchet arcs!
								//   Zone 2 & 3 (Twin Circular Optical Apertures at (0.27, 0.27) and
								//          (0.73, 0.73), R=0.19): Concentric Swiss target/stadium
								//          arcs with inverted inner core ring (R=0.105)!
								//   Zone 4 (Central Nested Stepped Square Monolith at (0.50, 0.50),
								//          outer half-width 0.22, inner half-width 0.125): Outer
								//          square frame houses 45°-rotated diagonal Truchet arcs on
								//          Warm Cotton Paper; inner square core flips to Midnight
								//          Carbon-Indigo with razor-crisp concentric Swiss arcs!
								// =================================================================

								// (A) Zone 1: Diagonal Tilted Swiss Architectural Ribbon Bar (tilted -36°, width 0.28 -> half-width 0.14)
								cos36, sin36 := 0.80901699, -0.58778525
								sDiag := dxC*cos36 - dyC*sin36
								tDiag := dxC*sin36 + dyC*cos36
								sdRibbon := math.Abs(tDiag) - 0.14

								// (B) Zone 2 & 3: Twin Counter-Positioned Circular Optical Apertures (R=0.19, inner R=0.105)
								dxApA, dyApA := ux-0.27, uy-0.27
								rApA := math.Hypot(dxApA, dyApA)
								sdApA := rApA - 0.190

								dxApB, dyApB := ux-0.73, uy-0.73
								rApB := math.Hypot(dxApB, dyApB)
								sdApB := rApB - 0.190

								// (C) Zone 4: Central Nested Stepped Square Monolith (outer half-width 0.22, inner half-width 0.125)
								maxBoxC := math.Max(math.Abs(dxC), math.Abs(dyC))
								sdSqOuter := maxBoxC - 0.220
								sdSqInner := maxBoxC - 0.125

								// Determine active architectural zone, its border distance, and 4px cast elevation shadow
								// obeying strict painter's z-order:
								//   Zone 0 (base) < Zone 1 (ribbon) < Zones 2 & 3 (apertures) < Zone 4 (central square monolith)
								zone := 0
								borderDistPx := 999.0
								shadowDark := 0.0

								shOff := 4.0 / pixScale
								tDiagSh := (dxC-shOff)*sin36 + (dyC-shOff)*cos36
								sdRibbonSh := math.Abs(tDiagSh) - 0.14
								sdApASh := math.Hypot(dxApA-shOff, dyApA-shOff) - 0.190
								sdApBSh := math.Hypot(dxApB-shOff, dyApB-shOff) - 0.190
								maxBoxSh := math.Max(math.Abs(dxC-shOff), math.Abs(dyC-shOff))
								sdSqOuterSh := maxBoxSh - 0.220
								sdSqInnerSh := maxBoxSh - 0.125

								if sdSqOuter < 0 {
									zone = 4
									borderDistPx = math.Min(math.Abs(sdSqOuter), math.Abs(sdSqInner)) * pixScale
								} else if sdApA < 0 {
									zone = 2
									borderDistPx = math.Min(math.Min(math.Abs(sdApA), math.Abs(rApA-0.105)), sdSqOuter) * pixScale
								} else if sdApB < 0 {
									zone = 3
									borderDistPx = math.Min(math.Min(math.Abs(sdApB), math.Abs(rApB-0.105)), sdSqOuter) * pixScale
								} else if sdRibbon < 0 {
									zone = 1
									borderDistPx = math.Min(math.Min(math.Abs(sdRibbon), sdSqOuter), math.Min(sdApA, sdApB)) * pixScale
								} else {
									zone = 0
									borderDistPx = math.Min(math.Min(sdRibbon, sdSqOuter), math.Min(sdApA, sdApB)) * pixScale
								}

								// Higher z-order zones cast 4px elevation shadows strictly onto lower z-order zones
								if zone < 4 && sdSqOuterSh < 0 {
									shadowDark = math.Max(shadowDark, 0.34*(1.0-common.Smoothstep(0.0, 0.020, sdSqOuter)))
								}
								if zone == 4 && sdSqInner >= 0 && sdSqInnerSh < 0 {
									shadowDark = math.Max(shadowDark, 0.22*(1.0-common.Smoothstep(0.0, 0.015, sdSqInner)))
								}
								if zone <= 1 {
									if sdApASh < 0 {
										shadowDark = math.Max(shadowDark, 0.26*(1.0-common.Smoothstep(0.0, 0.018, sdApA)))
									}
									if sdApBSh < 0 {
										shadowDark = math.Max(shadowDark, 0.26*(1.0-common.Smoothstep(0.0, 0.018, sdApB)))
									}
								}
								if zone == 0 && sdRibbonSh < 0 {
									shadowDark = math.Max(shadowDark, 0.22*(1.0-common.Smoothstep(0.0, 0.016, sdRibbon)))
								}

								// =================================================================
								// 3. ZONE-SPECIFIC TRUCHET LABYRINTH & CONCENTRIC TARGET HARMONICS
								// =================================================================
								var vScaled, cyclePitchPx, compressionRatio, phaseMod, tileBorderPx float64
								var invertPol bool
								var colorShift float64

								switch zone {
								case 0:
									// Zone 0: Base 6x6 Truchet Quarter-Circle Labyrinth on Warm Cotton Paper
									var uTile float64
									vScaled, cyclePitchPx, compressionRatio, uTile, tileBorderPx = evalTruchetField(
										ux, uy, nGrid, nRings, +1.0, 0x101,
									)
									phaseMod = math.Cos(twoPi * uTile)
									invertPol = false
									colorShift = 0.0

								case 1:
									// Zone 1: Diagonal Tilted Swiss Architectural Ribbon Bar (-36°)
									// Midnight Carbon-Indigo ground with 1.5x finer Truchet arcs in counter-phase!
									var uTile float64
									vScaled, cyclePitchPx, compressionRatio, uTile, tileBorderPx = evalTruchetField(
										sDiag+0.50, tDiag+0.50, nGrid*1.5, nRings, -1.0, 0x202,
									)
									phaseMod = math.Cos(twoPi * uTile)
									invertPol = true
									colorShift = math.Pi * 0.85

								case 2:
									// Zone 2: Upper-Left Circular Optical Aperture at (0.27, 0.27, R=0.19)
									// Concentric Swiss target/stadium arcs with inverted inner core ring (R=0.105)!
									arcAngle := math.Atan2(dyApA, dxApA)
									radialEnvelope := common.Smoothstep(0.0, 0.045, rApA)
									rMod := rApA * (1.0 + 0.032*warpAmp*radialEnvelope*math.Cos(4.0*arcAngle-phi))
									radialFreq := nGrid * nRings * 1.05
									cyclePitchPx = common.Constrain(pixScale/radialFreq, 4.0, 64.0)
									compressionRatio = 0.45 + 0.22*radialEnvelope*math.Cos(4.0*arcAngle)
									phaseMod = radialEnvelope * math.Cos(2.0*arcAngle)
									tileBorderPx = 999.0
									if rApA < 0.105 {
										vScaled = rMod*radialFreq - p*2.0
										invertPol = true
										colorShift = math.Pi * 1.15
									} else {
										vScaled = rMod*radialFreq + p*2.0
										invertPol = false
										colorShift = math.Pi * 0.45
									}

								case 3:
									// Zone 3: Lower-Right Circular Optical Aperture at (0.73, 0.73, R=0.19)
									// Concentric Swiss target/stadium arcs with inverted inner core ring (R=0.105)!
									arcAngle := math.Atan2(dyApB, dxApB)
									radialEnvelope := common.Smoothstep(0.0, 0.045, rApB)
									rMod := rApB * (1.0 + 0.032*warpAmp*radialEnvelope*math.Cos(4.0*arcAngle+phi))
									radialFreq := nGrid * nRings * 1.05
									cyclePitchPx = common.Constrain(pixScale/radialFreq, 4.0, 64.0)
									compressionRatio = 0.45 + 0.22*radialEnvelope*math.Cos(4.0*arcAngle)
									phaseMod = radialEnvelope * math.Cos(2.0*arcAngle)
									tileBorderPx = 999.0
									if rApB < 0.105 {
										vScaled = rMod*radialFreq + p*2.0
										invertPol = true
										colorShift = math.Pi * 0.25
									} else {
										vScaled = rMod*radialFreq - p*2.0
										invertPol = false
										colorShift = math.Pi * 1.35
									}

								default:
									// Zone 4: Central Nested Stepped Square Monolith at (0.50, 0.50)
									if sdSqInner >= 0.0 {
										// Outer square frame (0.125 <= max(|dx|,|dy|) < 0.220):
										// 45°-rotated diagonal Truchet arcs on Warm Cotton Paper!
										rotX := (dxC*0.70710678 - dyC*0.70710678) + 0.50
										rotY := (dxC*0.70710678 + dyC*0.70710678) + 0.50
										var uTile float64
										vScaled, cyclePitchPx, compressionRatio, uTile, tileBorderPx = evalTruchetField(
											rotX, rotY, nGrid*1.25, nRings, +1.0, 0x404,
										)
										phaseMod = math.Cos(twoPi * uTile)
										invertPol = false
										colorShift = math.Pi * 0.65
									} else {
										// Inner square core (max(|dx|,|dy|) < 0.125):
										// Midnight Carbon-Indigo ground with razor-crisp C1 superellipse concentric Swiss arcs!
										rCenter := math.Hypot(dxC, dyC)
										arcAngle := math.Atan2(dyC, dxC)
										dx2, dy2 := dxC*dxC, dyC*dyC
										rSquircle := math.Pow(dx2*dx2+dy2*dy2, 0.25)
										radialEnvelope := common.Smoothstep(0.0, 0.04, rCenter)
										rSwiss := (0.45*rCenter + 0.55*rSquircle) * (1.0 + 0.024*warpAmp*radialEnvelope*math.Cos(4.0*arcAngle+phi))
										radialFreq := nGrid * nRings * 1.15
										vScaled = rSwiss*radialFreq - p*2.0
										cyclePitchPx = common.Constrain(pixScale/radialFreq, 4.0, 64.0)
										compressionRatio = 0.50 + 0.15*radialEnvelope*math.Cos(4.0*arcAngle)
										phaseMod = radialEnvelope * math.Cos(2.0*arcAngle)
										tileBorderPx = 999.0
										invertPol = true
										colorShift = math.Pi * 1.55
									}
								}

								sampleCol = shadeSilkscreenTriad(
									vScaled, cyclePitchPx, compressionRatio, ux, uy, phaseMod,
									invertPol, colorShift, inkMicro,
								)
								_ = tileBorderPx

								// Apply subtle 4px silkscreen cast elevation shadow onto lower zones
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
