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

type bridgetRileyCurrent struct {
	bands    int
	waves    int
	pinchAmp float64
}

// NewBridgetRileyCurrent returns a BridgetRileyCurrent generator that synthesizes
// an intricate museum-grade Bridget Riley "Cataract / Current" × Architectural Op-Art
// Fractured Silkscreen Print on Warm Cotton Paper
// (布里奇特·莱利欧普波浪丝网版画：断层正交折转、双极反转棱镜窗与多声部四色套印):
// layering a diffeomorphic flowing horizontal Op-Art wave current with an inverted
// midnight-carbon diagonal prism corridor, twin counter-rotating orthogonal-refraction
// optical portals (rotating waves by 90° and 45° across nested concentric rings),
// a central harmonic lens, and crisp hairline registration rules on warm cotton rag paper.
func NewBridgetRileyCurrent(bands, waves int, pinchAmp float64) *bridgetRileyCurrent {
	if bands <= 0 {
		bands = 38
	}
	if waves <= 0 {
		waves = 3
	}
	if pinchAmp <= 0 {
		pinchAmp = 1.0
	}
	return &bridgetRileyCurrent{
		bands:    common.ConstrainInt(bands, 20, 80),
		waves:    common.ConstrainInt(waves, 1, 8),
		pinchAmp: common.Constrain(pinchAmp, 0.4, 1.8),
	}
}

// Generative renders the static BridgetRileyCurrent composition.
func (brc *bridgetRileyCurrent) Generative(c *generativeart.Canva) {
	brc.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping BridgetRileyCurrent animation.
func (brc *bridgetRileyCurrent) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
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

	nBands := float64(brc.bands)
	nWaves := float64(brc.waves)
	pinch := common.Constrain(brc.pinchAmp, 0.5, 1.35)

	// 4% architectural museum mat border around the silkscreen print window
	const marginFrac = 0.04
	const innerSpan = 1.0 - 2.0*marginFrac
	pixScale := innerSpan * minDim
	twoPi := 2.0 * math.Pi
	fourPi := 4.0 * math.Pi

	// Evaluates a strictly diffeomorphic Bridget Riley wave coordinate (vWarp, dvdux, dvduy)
	// in an arbitrary rotated/scaled coordinate frame (lx, ly) with phase direction dirSign.
	evalRileyWave := func(lx, ly, waveFreq, dirSign, phaseOff float64) (vWarp, dvdlx, dvdly, theta1 float64) {
		cX1 := lx*twoPi + dirSign*phi + phaseOff
		cX2 := lx*twoPi*waveFreq - dirSign*phi - phaseOff
		theta1 = ly*twoPi - 1.20*math.Sin(cX1)
		theta2 := ly*fourPi + 0.90*math.Sin(cX2)

		dT1x := -1.20 * twoPi * math.Cos(cX1)
		dT1y := twoPi
		dT2x := 0.90 * twoPi * waveFreq * math.Cos(cX2)
		dT2y := fourPi

		shearArg := ly*twoPi - dirSign*phi
		psi1 := lx*twoPi*waveFreq - 1.30*(ly-0.5) + 0.36*math.Sin(shearArg) + dirSign*phi
		psi2 := lx*fourPi*waveFreq + 0.90*(ly-0.5) - 0.20*math.Cos(shearArg) - dirSign*phi

		dP1x := twoPi * waveFreq
		dP1y := -1.30 + 0.36*twoPi*math.Cos(shearArg)
		dP2x := fourPi * waveFreq
		dP2y := 0.90 + 0.20*twoPi*math.Sin(shearArg)

		a1 := (0.16 * pinch) / twoPi
		a2 := (0.13 * pinch) / fourPi
		b1 := 0.052 * pinch
		b2 := 0.013 * pinch

		vWarp = ly +
			a1*math.Sin(theta1) +
			a2*math.Sin(theta2) +
			b1*math.Sin(psi1) +
			b2*math.Cos(psi2)

		dvdlx = a1*math.Cos(theta1)*dT1x +
			a2*math.Cos(theta2)*dT2x +
			b1*math.Cos(psi1)*dP1x -
			b2*math.Sin(psi2)*dP2x

		dvdly = 1.0 +
			a1*math.Cos(theta1)*dT1y +
			a2*math.Cos(theta2)*dT2y +
			b1*math.Cos(psi1)*dP1y -
			b2*math.Sin(psi2)*dP2y
		return
	}

	// Renders a 5-ink Bridget Riley silkscreen ribbon triad given local wave coordinate & pitch
	shadeRileyTriad := func(
		vScaled, cyclePitchPx, compressionRatio, ux, uy, theta1 float64,
		invertPolarity bool,
		colorShift float64,
		inkMicroGrain float64,
	) color.RGBA {
		bandIdx := int(math.Floor(vScaled))
		bandFrac := vScaled - float64(bandIdx)
		bandParity := ((bandIdx % 2) + 2) % 2

		// Base ground & structural ribbon colors swap cleanly in inverted-polarity zones!
		groundCol := cottonPaper
		structCol := carbonIndigo
		rimCol := deepInkRim
		if invertPolarity {
			groundCol = carbonIndigo
			structCol = cottonPaper
			rimCol = solarOchre
		}

		// Primary structural ribbon centered at u = 0.22
		darkHalfW := 0.135 - 0.016*compressionRatio
		structDistPx := (math.Abs(bandFrac-0.22) - darkHalfW) * cyclePitchPx

		// Chromatic counter-ribbon centered at u = 0.68
		chromaHalfW := 0.125 + 0.022*compressionRatio
		chromaDistPx := (math.Abs(bandFrac-0.68) - chromaHalfW) * cyclePitchPx

		// Fine Solar-Gold / Cobalt harmonic resonance hairline centered at u = 0.93
		// Swells crisply in calmer valleys and sharpens into an optical wire in pinch corridors!
		wireHalfW := 0.036 + 0.012*(1.0-compressionRatio)
		wireDistPx := (math.Abs(bandFrac-0.93) - wireHalfW) * cyclePitchPx

		// Smooth diagonal chromatic progression across the field:
		// Electric Kingfisher Teal -> Solar Ochre Gold -> Vermilion Silkscreen Red
		diagPhase := (ux*0.86 - uy*0.62 + 0.10*math.Sin(theta1))*twoPi - phi + colorShift
		chromaWave := 0.5 + 0.5*math.Sin(diagPhase+float64(bandParity)*0.48)
		chromaT := common.Smoothstep(0.06, 0.94, chromaWave)

		var bodyChroma, edgeChroma, wireCol color.RGBA
		if chromaT < 0.42 {
			u := common.Smoothstep(0.0, 0.42, chromaT)
			bodyChroma = render.LerpOklab(kingfisherTeal, render.LerpOklab(kingfisherTeal, cottonPaper, 0.16), u)
			edgeChroma = solarOchre
			wireCol = vermilionRed
		} else if chromaT < 0.58 {
			u := (chromaT - 0.42) / 0.16
			bodyChroma = render.LerpOklab(solarOchre, vermilionRed, common.Smoothstep(0.55, 1.0, u)*0.35)
			edgeChroma = kingfisherTeal
			wireCol = kingfisherTeal
		} else {
			u := common.Smoothstep(0.58, 1.0, chromaT)
			bodyChroma = render.LerpOklab(solarOchre, vermilionRed, 0.35+0.65*u)
			edgeChroma = solarOchre
			wireCol = solarOchre
		}
		if invertPolarity {
			wireCol = render.LerpOklab(wireCol, solarOchre, 0.55)
		}

		// Crisp Euclidean level-set silkscreen AA (0.85px ramp)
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
								// 2. ARCHITECTURAL OP-ART FRACTURE & REFRACTION GEOMETRY
								// 4 interlocking screenprint zones with crisp registration seams:
								//   Zone 0 (Base): Horizontal Bridget Riley "Cataract" Current
								//   Zone 1 (Diagonal Tilted Prism Ribbon): Inverted Carbon-Indigo
								//          polarity + 1.25x harmonic cadence + counter-flow!
								//   Zone 2 (Twin Concentric Orthogonal Portals at upper-right &
								//          lower-left): 90°-rotated vertical undulating waves!
								//   Zone 3 (Central Nested Concentric Op-Art Medallion Lens):
								//          3-ring alternating +45° / -45° chevron-refraction core!
								// =================================================================

								// (A) Sweeping Diagonal Architectural Prism Corridor (tilted -34°)
								cosD, sinD := 0.829038, -0.559193
								sDiag := dxC*cosD - dyC*sinD
								tDiag := dxC*sinD + dyC*cosD
								// Gently pinched hourglass / chevron waist along the diagonal corridor
								corridorHalfW := 0.145 + 0.038*math.Cos(sDiag*math.Pi*2.8)
								sdCorridor := math.Abs(tDiag) - corridorHalfW

								// (B) Upper-Right & Lower-Left Eccentric Optical Portals (90° refraction!)
								rPortalA := math.Hypot(ux-0.75, uy-0.25)
								sdPortalA := rPortalA - 0.195
								rPortalB := math.Hypot(ux-0.25, uy-0.75)
								sdPortalB := rPortalB - 0.195

								// (C) Central Iconic 3-Ring Op-Art Refraction Medallion (at 0.50, 0.50)
								rCenter := math.Hypot(dxC, dyC)
								sdCenterOuter := rCenter - 0.255
								sdCenterMid := rCenter - 0.168
								sdCenterInner := rCenter - 0.088

								// Determine active architectural zone, its border distance, and subtle cast drop-shadow
								zone := 0
								borderDistPx := 999.0
								shadowDark := 0.0

								// Check drop shadows cast onto lower zones (subtle 4px offset silkscreen elevation!)
								sDiagSh := (dxC-0.008)*cosD - (dyC-0.008)*sinD
								tDiagSh := (dxC-0.008)*sinD + (dyC-0.008)*cosD
								sdCorridorSh := math.Abs(tDiagSh) - (0.145 + 0.038*math.Cos(sDiagSh*math.Pi*2.8))
								sdPortalASh := math.Hypot(ux-0.75-0.008, uy-0.25-0.008) - 0.195
								sdPortalBSh := math.Hypot(ux-0.25-0.008, uy-0.75-0.008) - 0.195
								sdCenterSh := math.Hypot(dxC-0.009, dyC-0.009) - 0.255

								if sdCorridor < 0 {
									zone = 1
									borderDistPx = math.Min(borderDistPx, math.Abs(sdCorridor)*pixScale)
								} else if sdCorridorSh < 0 {
									shadowDark = math.Max(shadowDark, 0.22*(1.0-common.Smoothstep(0.0, 0.018, sdCorridor)))
								}

								if sdPortalA < 0 {
									zone = 2
									borderDistPx = math.Min(borderDistPx, math.Abs(sdPortalA)*pixScale)
									// Inner concentric ring inside Portal A
									dSubRingA := math.Abs(rPortalA-0.105) * pixScale
									borderDistPx = math.Min(borderDistPx, dSubRingA)
								} else if sdPortalASh < 0 && zone < 2 {
									shadowDark = math.Max(shadowDark, 0.26*(1.0-common.Smoothstep(0.0, 0.020, sdPortalA)))
								}

								if sdPortalB < 0 {
									zone = 3
									borderDistPx = math.Min(borderDistPx, math.Abs(sdPortalB)*pixScale)
									dSubRingB := math.Abs(rPortalB-0.105) * pixScale
									borderDistPx = math.Min(borderDistPx, dSubRingB)
								} else if sdPortalBSh < 0 && zone < 2 {
									shadowDark = math.Max(shadowDark, 0.26*(1.0-common.Smoothstep(0.0, 0.020, sdPortalB)))
								}

								if sdCenterOuter < 0 {
									zone = 4
									borderDistPx = math.Min(math.Abs(sdCenterOuter), math.Min(math.Abs(sdCenterMid), math.Abs(sdCenterInner))) * pixScale
								} else if sdCenterSh < 0 {
									shadowDark = math.Max(shadowDark, 0.34*(1.0-common.Smoothstep(0.0, 0.022, sdCenterOuter)))
								}

								// =================================================================
								// 3. ZONE-SPECIFIC WAVE ORIENTATION, POLARITY & FREQUENCY HARMONICS
								// =================================================================
								var lx, ly float64
								var bandMult, waveFreq, dirSign, phaseOff, colorShift float64
								var invertPol bool

								switch zone {
								case 0:
									// Base Field: Sweeping Horizontal Bridget Riley Current on Warm Cotton Paper
									lx, ly = ux, uy
									bandMult = 1.00
									waveFreq = nWaves
									dirSign = +1.0
									phaseOff = 0.0
									colorShift = 0.0
									invertPol = false

								case 1:
									// Diagonal Architectural Prism Corridor:
									// Inverted Carbon-Indigo polarity, tilted -34° along corridor axis, 1.18x frequency!
									lx, ly = sDiag+0.50, tDiag+0.50
									bandMult = 1.18
									waveFreq = nWaves
									dirSign = -1.0
									phaseOff = math.Pi * 0.5
									colorShift = math.Pi * 0.85
									invertPol = true

								case 2:
									// Upper-Right Optical Portal: 90° Orthogonal Vertical Undulating Waves!
									// Inner core ring (rPortalA < 0.105) flips polarity & counter-flows!
									lx, ly = uy, ux
									bandMult = 1.08
									waveFreq = nWaves
									if rPortalA < 0.105 {
										dirSign = -1.0
										invertPol = true
										colorShift = math.Pi * 1.1
										bandMult = 1.24
									} else {
										dirSign = +1.0
										invertPol = false
										colorShift = math.Pi * 0.45
									}
									phaseOff = 1.2

								case 3:
									// Lower-Left Optical Portal: 90° Orthogonal Vertical Undulating Waves!
									lx, ly = uy, 1.0-ux
									bandMult = 1.08
									waveFreq = nWaves
									if rPortalB < 0.105 {
										dirSign = +1.0
										invertPol = true
										colorShift = math.Pi * 0.25
										bandMult = 1.24
									} else {
										dirSign = -1.0
										invertPol = false
										colorShift = math.Pi * 1.35
									}
									phaseOff = -1.2

								default:
									// Zone 4: Central 3-Ring Op-Art Refraction Medallion!
									// Outer ring: +45° diagonal waves (warm paper ground)
									// Middle ring: -45° counter-diagonal waves (inverted carbon-indigo ground!)
									// Inner core:  0° ultra-crisp high-frequency horizontal waves (warm paper ground)
									if rCenter >= 0.168 {
										// Outer ring (+45°)
										lx = dxC*0.707107 + dyC*0.707107 + 0.50
										ly = -dxC*0.707107 + dyC*0.707107 + 0.50
										bandMult = 1.05
										waveFreq = nWaves
										dirSign = +1.0
										invertPol = false
										colorShift = math.Pi * 0.65
									} else if rCenter >= 0.088 {
										// Middle ring (-45°, inverted polarity!)
										lx = dxC*0.707107 - dyC*0.707107 + 0.50
										ly = dxC*0.707107 + dyC*0.707107 + 0.50
										bandMult = 1.22
										waveFreq = nWaves
										dirSign = -1.0
										invertPol = true
										colorShift = math.Pi * 1.55
									} else {
										// Inner core bullseye (0° crisp high-frequency shimmer)
										lx, ly = ux, uy
										bandMult = 1.32
										waveFreq = nWaves
										dirSign = +1.0
										invertPol = false
										colorShift = math.Pi * 0.15
									}
									phaseOff = 0.0
								}

								vWarp, dvdlx, dvdly, theta1 := evalRileyWave(lx, ly, waveFreq, dirSign, phaseOff)

								// Exact 2D Euclidean pixel pitch in the local rotated frame
								effBands := nBands * bandMult
								gradNormPx := math.Max(1e-4, math.Hypot(dvdlx, dvdly)*(effBands/pixScale))
								cyclePitchPx := common.Constrain(1.0/gradNormPx, 3.0, 64.0)

								slopeFactor := math.Hypot(dvdlx*0.32, dvdly)
								compressionRatio := common.Constrain((slopeFactor-0.72)/0.92, 0.0, 1.0)

								// Exact even integer period (+2.0*p or -2.0*p) guarantees 0-pixel loop seam!
								vScaled := vWarp*effBands + dirSign*p*2.0
								sampleCol = shadeRileyTriad(vScaled, cyclePitchPx, compressionRatio, ux, uy, theta1, invertPol, colorShift, inkMicro)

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
