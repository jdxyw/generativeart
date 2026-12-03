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

type opArtBlazeVortex struct {
	rings    int
	teeth    int
	twistAmp float64
}

// NewOpArtBlazeVortex returns an OpArtBlazeVortex generator that synthesizes
// a museum-grade Bridget Riley "Blaze" × Architectural Fractured Sawtooth Chevron
// Op-Art Silkscreen Print on Warm Cotton Rag Paper
// (布里奇特·莱利《炽焰》锯齿折线漩涡欧普丝网版画：手性反转棱镜与八角折转窗):
// layering concentric C∞-beveled triangular-sawtooth "Blaze" chevron vortex rings
// with a +38° S-cut diagonal split-prism ribbon (inverted Carbon-Indigo ground,
// reversed chirality, 1.22x even-harmonic tooth density), twin counter-diagonal
// tilted diamond refraction windows at (0.74, 0.26) and (0.26, 0.74) with nested
// inner diamond frames, and a central 2-tier stepped octagonal aperture with
// concentric silkscreen bullseye medallions and double-hairline registration seams.
func NewOpArtBlazeVortex(rings, teeth int, twistAmp float64) *opArtBlazeVortex {
	if rings <= 0 {
		rings = 24
	}
	if teeth <= 0 {
		teeth = 18
	}
	if twistAmp <= 0 {
		twistAmp = 1.0
	}
	return &opArtBlazeVortex{
		rings:    common.ConstrainInt(rings, 12, 60),
		teeth:    common.ConstrainInt(teeth, 8, 48),
		twistAmp: common.Constrain(twistAmp, 0.35, 2.2),
	}
}

// Generative renders the static OpArtBlazeVortex composition.
func (obv *opArtBlazeVortex) Generative(c *generativeart.Canva) {
	obv.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping OpArtBlazeVortex animation.
func (obv *opArtBlazeVortex) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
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
		seed = 20263901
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

	nRingsBase := float64(obv.rings)
	nTeethBase := float64(obv.teeth)
	twist := common.Constrain(obv.twistAmp, 0.45, 1.85)

	// 4% architectural museum mat border around the silkscreen print window
	const marginFrac = 0.04
	const innerSpan = 1.0 - 2.0*marginFrac
	pixScale := innerSpan * minDim
	twoPi := 2.0 * math.Pi

	// Precompute exact EVEN integer tooth counts for each architectural zone so polar
	// angle wrap at ±pi is 100% seamless for both toothFrac and toothParity (toothIdx % 2).
	teethZone0 := math.Max(8.0, 2.0*math.Round(nTeethBase*0.5))
	teethZone1 := math.Max(10.0, 2.0*math.Round(nTeethBase*1.22*0.5))
	teethPortalOuter := math.Max(8.0, 2.0*math.Round(nTeethBase*0.88*0.5))
	teethPortalInner := math.Max(10.0, 2.0*math.Round(nTeethBase*1.12*0.5))
	teethOctOuter := math.Max(10.0, 2.0*math.Round(nTeethBase*1.22*0.5))
	teethOctInner := math.Max(12.0, 2.0*math.Round(nTeethBase*1.44*0.5))

	// C∞ arcsin-cosine Bridget Riley sawtooth wave parameter:
	// Keeps 92% of each ring razor-straight while smoothly beveling the chevron turnaround
	// at integer uRing so d(zigzag)/dr is 100% continuous with zero width step-off.
	const kSaw = 0.986
	invTwoAsinK := 1.0 / (2.0 * math.Asin(kSaw))

	// Signed distance to a regular 8-sided stepped octagon with flat-top/diagonal symmetry
	sdOctagon := func(dx, dy, radius float64) float64 {
		ax, ay := math.Abs(dx), math.Abs(dy)
		dOrtho := math.Max(ax, ay)
		dDiag := (ax + ay) * 0.70710678
		return math.Max(dOrtho, dDiag) - radius
	}

	// Signed distance to a rotated square / diamond frame centered at (0,0)
	// with slight 12° architectural tilt on top of 45° diamond orientation
	cosDia, sinDia := 0.54463904, 0.83867057 // 57° = 45° + 12°
	sdTiltedDiamond := func(dx, dy, halfSize float64) float64 {
		rx := math.Abs(dx*cosDia + dy*sinDia)
		ry := math.Abs(-dx*sinDia + dy*cosDia)
		return math.Max(rx, ry) - halfSize
	}

	// Renders the 5-ink Bridget Riley "Blaze" sawtooth silkscreen triad for a given
	// polar sawtooth coordinate (angCoord, uRing) and exact 2D Euclidean pixel pitches.
	shadeBlazeSawtooth := func(
		angCoord, r, toothPitchPx, circToothPx, compressionRatio float64,
		ux, uy, theta float64,
		invertPolarity bool,
		colorShift, inkMicroGrain float64,
	) color.RGBA {
		toothIdx := int(math.Floor(angCoord))
		toothFrac := angCoord - float64(toothIdx)
		toothParity := ((toothIdx % 2) + 2) % 2

		// Base ground & structural tooth colors swap cleanly in inverted-polarity zones
		groundCol := cottonPaper
		structCol := carbonIndigo
		rimCol := deepInkRim
		if invertPolarity {
			groundCol = carbonIndigo
			structCol = cottonPaper
			rimCol = solarOchre
		}

		// Nyquist-safe sub-tooth attenuation near vortex cores where circumference shrinks
		nyquistChroma := common.Smoothstep(5.0, 9.5, circToothPx)
		nyquistWire := common.Smoothstep(8.0, 14.0, circToothPx)

		// 1) Primary Carbon-Indigo (or Cotton-Paper) structural sawtooth centered at toothFrac = 0.22
		darkHalfW := 0.136 - 0.015*compressionRatio
		structDistPx := (math.Abs(toothFrac-0.22) - darkHalfW) * toothPitchPx

		// 2) Vibrant Chromatic counter-tooth centered at toothFrac = 0.68
		chromaHalfW := 0.126 + 0.020*compressionRatio
		chromaDistPx := (math.Abs(toothFrac-0.68) - chromaHalfW) * toothPitchPx

		// 3) Fine Solar-Gold / Vermilion resonance hairline centered at toothFrac = 0.93
		wireHalfW := 0.036 + 0.012*(1.0-compressionRatio)
		wireDistPx := (math.Abs(toothFrac-0.93) - wireHalfW) * toothPitchPx

		// Smooth C∞ diagonal + radial + angular chromatic progression across the print:
		// Eliminates discrete rParity jumps so ribbons never suffer blocky mid-tooth color cuts!
		diagPhase := (ux*0.84-uy*0.62)*twoPi + 0.42*math.Sin(r*twoPi*1.5-phi) + 0.36*math.Sin(theta*2.0+phi) - phi + colorShift
		chromaWave := 0.5 + 0.5*math.Sin(diagPhase+float64(toothParity)*0.48)
		chromaT := common.Smoothstep(0.06, 0.94, chromaWave)

		var bodyChroma, edgeChroma, wireCol color.RGBA
		if chromaT < 0.42 {
			u := common.Smoothstep(0.0, 0.42, chromaT)
			bodyChroma = render.LerpOklab(kingfisherTeal, render.LerpOklab(kingfisherTeal, cottonPaper, 0.15), u)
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
			wireCol = render.LerpOklab(wireCol, solarOchre, 0.56)
		}

		// Exact 2D Euclidean level-set silkscreen AA (0.84px ramp)
		structCov := 1.0 - common.Smoothstep(-0.42, 0.42, structDistPx)
		chromaCov := (1.0 - common.Smoothstep(-0.42, 0.42, chromaDistPx)) * nyquistChroma
		wireCov := (1.0 - common.Smoothstep(-0.38, 0.38, wireDistPx)) * nyquistWire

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
								// 2. MULTI-ZONE ARCHITECTURAL OP-ART FRACTURE & CHIRALITY GEOMETRY
								//   Zone 0 (Base): Eccentric Bridget Riley "Blaze" Sawtooth Vortex
								//   Zone 1 (+38° Sweeping Diagonal S-Cut / Split-Prism Ribbon):
								//          Midnight Carbon-Indigo ground, reversed chirality, 1.22x teeth!
								//   Zone 2 & 3 (Counter-Diagonal Tilted Diamond Windows at
								//          (0.74, 0.26) and (0.26, 0.74)): Orthogonal quadrant balance
								//          with local recentered Blaze vortexes & nested diamond frames!
								//   Zone 4 (Central 2-Tier Stepped Octagonal Aperture at (0.50, 0.50)):
								//          Outer octagonal ring on Carbon-Indigo ground with reversed
								//          chirality; inner octagonal core with high-frequency radial
								//          sawtooths on Warm Cotton Paper + concentric jewel medallion!
								// =================================================================

								// (A) Sweeping Diagonal S-Cut / Split-Prism Ribbon tilted +38°
								// cos(38°) = 0.78801075, sin(38°) = 0.61566148
								cosP, sinP := 0.78801075, 0.61566148
								sPrism := dxC*cosP + dyC*sinP
								tPrism := -dxC*sinP + dyC*cosP
								sCurveCenter := 0.038 * math.Sin(sPrism*math.Pi*2.5)
								prismHalfW := 0.136 + 0.030*math.Cos(sPrism*math.Pi*2.4)
								sdPrism := math.Abs(tPrism-sCurveCenter) - prismHalfW

								// (B) Counter-Diagonal Tilted Square/Diamond Windows at (0.74, 0.26) & (0.26, 0.74)
								// Positioned orthogonal to the +38° prism corridor for 4-quadrant museum equilibrium
								dxWinA, dyWinA := ux-0.74, uy-0.26
								sdWinAOuter := sdTiltedDiamond(dxWinA, dyWinA, 0.144)
								sdWinAInner := sdTiltedDiamond(dxWinA, dyWinA, 0.080)

								dxWinB, dyWinB := ux-0.26, uy-0.74
								sdWinBOuter := sdTiltedDiamond(dxWinB, dyWinB, 0.144)
								sdWinBInner := sdTiltedDiamond(dxWinB, dyWinB, 0.080)

								// (C) Central Iconic 2-Tier Stepped Octagonal Aperture at (0.50, 0.50)
								sdOctOuter := sdOctagon(dxC, dyC, 0.232)
								sdOctInner := sdOctagon(dxC, dyC, 0.128)

								// Determine active architectural zone, its border distance, and subtle cast drop-shadow
								zone := 0
								borderDistPx := 999.0
								shadowDark := 0.0

								// Evaluate 4px offset silkscreen elevation cast shadows
								sPrismSh := (dxC-0.008)*cosP + (dyC-0.008)*sinP
								tPrismSh := -(dxC-0.008)*sinP + (dyC-0.008)*cosP
								sdPrismSh := math.Abs(tPrismSh-0.038*math.Sin(sPrismSh*math.Pi*2.5)) - (0.136 + 0.030*math.Cos(sPrismSh*math.Pi*2.4))
								sdWinASh := sdTiltedDiamond(dxWinA-0.008, dyWinA-0.008, 0.144)
								sdWinBSh := sdTiltedDiamond(dxWinB-0.008, dyWinB-0.008, 0.144)
								sdOctSh := sdOctagon(dxC-0.009, dyC-0.009, 0.232)

								if sdPrism < 0 {
									zone = 1
									borderDistPx = math.Min(borderDistPx, math.Abs(sdPrism)*pixScale)
								} else if sdPrismSh < 0 {
									shadowDark = math.Max(shadowDark, 0.22*(1.0-common.Smoothstep(0.0, 0.018, sdPrism)))
								}

								if sdWinAOuter < 0 {
									zone = 2
									borderDistPx = math.Min(math.Abs(sdWinAOuter), math.Abs(sdWinAInner)) * pixScale
								} else if sdWinASh < 0 && zone < 2 {
									shadowDark = math.Max(shadowDark, 0.26*(1.0-common.Smoothstep(0.0, 0.020, sdWinAOuter)))
								}

								if sdWinBOuter < 0 {
									zone = 3
									borderDistPx = math.Min(math.Abs(sdWinBOuter), math.Abs(sdWinBInner)) * pixScale
								} else if sdWinBSh < 0 && zone < 2 {
									shadowDark = math.Max(shadowDark, 0.26*(1.0-common.Smoothstep(0.0, 0.020, sdWinBOuter)))
								}

								if sdOctOuter < 0 {
									zone = 4
									borderDistPx = math.Min(math.Abs(sdOctOuter), math.Abs(sdOctInner)) * pixScale
								} else if sdOctSh < 0 {
									shadowDark = math.Max(shadowDark, 0.34*(1.0-common.Smoothstep(0.0, 0.022, sdOctOuter)))
								}

								// =================================================================
								// 3. ZONE-SPECIFIC "BLAZE" SAWTOOTH POLAR COORDINATES & CHIRALITY
								// =================================================================
								var cx, cy float64
								var effRings, effTeeth float64
								var dirSign, rotSign, chiralSign float64
								var slantAmp, spiralTwist, colorShift, phaseOff, coreRadius float64
								var invertPol bool

								switch zone {
								case 0:
									// Zone 0 (Base Field): Sweeping eccentric "Blaze" sawtooth vortex
									// centered at (0.50, 0.50) on Warm Cotton Paper ground.
									rRaw := math.Hypot(dxC, dyC)
									eccEnvelope := math.Sin(common.Constrain(rRaw*1.45, 0.0, 1.0) * math.Pi)
									cx = 0.50 + 0.026*eccEnvelope*math.Cos(phi)
									cy = 0.50 + 0.026*eccEnvelope*math.Sin(phi)
									effRings = nRingsBase
									effTeeth = teethZone0
									dirSign = +1.0
									rotSign = +1.0
									chiralSign = +1.0
									slantAmp = 0.86 * twist
									spiralTwist = 1.45 * twist
									colorShift = 0.0
									phaseOff = 0.0
									coreRadius = 0.032
									invertPol = false

								case 1:
									// Zone 1 (+38° Diagonal S-Cut / Split-Prism Ribbon):
									// Flips polarity to Midnight Carbon-Indigo ground, reverses sawtooth
									// chirality, and increases even-integer tooth density!
									cx, cy = 0.50, 0.50
									effRings = nRingsBase * 1.08
									effTeeth = teethZone1
									dirSign = -1.0
									rotSign = -1.0
									chiralSign = -1.0
									slantAmp = 0.92 * twist
									spiralTwist = -1.65 * twist
									colorShift = math.Pi * 0.82
									phaseOff = 0.35
									coreRadius = 0.032
									invertPol = true

								case 2:
									// Zone 2 (Upper-Right Tilted Diamond Window at (0.74, 0.26)):
									// Local recentered "Blaze" sawtooth vortex with nested inner diamond!
									cx, cy = 0.74, 0.26
									coreRadius = 0.025
									if sdWinAInner < 0 {
										effRings = nRingsBase * 1.24
										effTeeth = teethPortalInner
										dirSign = +1.0
										rotSign = -1.0
										chiralSign = +1.0
										slantAmp = 0.85 * twist
										spiralTwist = 1.65 * twist
										colorShift = math.Pi * 1.15
										invertPol = true
									} else {
										effRings = nRingsBase * 1.12
										effTeeth = teethPortalOuter
										dirSign = -1.0
										rotSign = +1.0
										chiralSign = -1.0
										slantAmp = 0.80 * twist
										spiralTwist = -1.35 * twist
										colorShift = math.Pi * 0.42
										invertPol = false
									}
									phaseOff = 0.20

								case 3:
									// Zone 3 (Lower-Left Tilted Diamond Window at (0.26, 0.74)):
									// Local recentered "Blaze" sawtooth vortex with opposing chirality!
									cx, cy = 0.26, 0.74
									coreRadius = 0.025
									if sdWinBInner < 0 {
										effRings = nRingsBase * 1.24
										effTeeth = teethPortalInner
										dirSign = -1.0
										rotSign = +1.0
										chiralSign = -1.0
										slantAmp = 0.85 * twist
										spiralTwist = -1.65 * twist
										colorShift = math.Pi * 0.28
										invertPol = true
									} else {
										effRings = nRingsBase * 1.12
										effTeeth = teethPortalOuter
										dirSign = +1.0
										rotSign = -1.0
										chiralSign = +1.0
										slantAmp = 0.80 * twist
										spiralTwist = 1.35 * twist
										colorShift = math.Pi * 1.38
										invertPol = false
									}
									phaseOff = -0.20

								default:
									// Zone 4 (Central Iconic 2-Tier Stepped Octagonal Aperture at (0.50, 0.50)):
									// Outer octagonal ring: reverses chirality & inverts polarity to Carbon-Indigo ground.
									// Inner octagonal core: crisp radial sawtooths on Warm Cotton Paper + jewel medallion!
									cx, cy = 0.50, 0.50
									coreRadius = 0.034
									if sdOctInner >= 0 {
										// Outer stepped octagonal ring
										effRings = nRingsBase * 1.14
										effTeeth = teethOctOuter
										dirSign = -1.0
										rotSign = +1.0
										chiralSign = -1.0
										slantAmp = 0.88 * twist
										spiralTwist = -1.50 * twist
										colorShift = math.Pi * 1.52
										phaseOff = 0.50
										invertPol = true
									} else {
										// Inner octagonal core: crisp radial sunburst sawtooths!
										effRings = nRingsBase * 1.30
										effTeeth = teethOctInner
										dirSign = +1.0
										rotSign = -1.0
										chiralSign = +1.0
										slantAmp = 0.90 * twist
										spiralTwist = 0.58 * twist
										colorShift = math.Pi * 0.18
										phaseOff = 0.0
										invertPol = false
									}
								}

								// Polar coordinates around active center (cx, cy)
								lx, ly := ux-cx, uy-cy
								r := math.Hypot(lx, ly)
								theta := math.Atan2(ly, lx)

								// Radial ring coordinate advancing by exact even integer ±2.0*p per loop -> 0-pixel seam!
								uRing := r*effRings + dirSign*p*2.0

								// C∞-beveled Bridget Riley sawtooth wave with period 2 in uRing:
								// Straight linear chevron arms across each ring with smooth, non-aliasing apex turnarounds!
								ringPhase := uRing * math.Pi
								cosRing := math.Cos(ringPhase)
								sinRing := math.Sin(ringPhase)
								zigzag := (math.Asin(kSaw*cosRing) * invTwoAsinK) * slantAmp * chiralSign
								dZigzagDuRing := (-math.Pi * kSaw * sinRing * invTwoAsinK) / math.Sqrt(1.0-kSaw*kSaw*cosRing*cosRing)

								// Radial envelope tapers slant smoothly inside innermost core to avoid center pinch
								coreTaper := common.Smoothstep(coreRadius*0.65, coreRadius*2.15, r)
								zigzag *= coreTaper

								// Angular sawtooth coordinate advancing by exact even integer ±2.0*p per loop -> 0-pixel seam!
								angCoord := (theta/twoPi)*effTeeth + zigzag + spiralTwist*r + rotSign*p*2.0 + phaseOff

								// Exact continuous 2D Euclidean pixel pitch for tooth edges:
								rSafe := math.Max(r, coreRadius*0.75)
								dAngDr := dZigzagDuRing*coreTaper*slantAmp*chiralSign*effRings + spiralTwist
								dAngDThetaOverR := (effTeeth / twoPi) / rSafe
								gradAngNorm := math.Hypot(dAngDr, dAngDThetaOverR)
								toothPitchPx := common.Constrain(pixScale/math.Max(1e-4, gradAngNorm), 2.4, 64.0)
								circToothPx := (twoPi * rSafe * pixScale) / effTeeth

								// Smooth, ring-continuous optical compression ratio (no parity jump across ring boundaries!)
								rmsRadialSlope := math.Hypot(slantAmp*coreTaper, spiralTwist/(effRings+1e-4))
								shearIntensity := math.Hypot(rmsRadialSlope, dAngDThetaOverR/(effTeeth+1e-4))
								compressionRatio := common.Constrain((shearIntensity-0.55)/1.15, 0.0, 1.0)

								sampleCol = shadeBlazeSawtooth(
									angCoord, r, toothPitchPx, circToothPx, compressionRatio,
									ux, uy, theta, invertPol, colorShift, inkMicro,
								)

								// Crisp Architectural Concentric Silkscreen Bullseye Medallion at each vortex center:
								// Replaces any sub-pixel radial singularity with a razor-sharp multi-ring Tate target!
								dCoreOuterPx := (r - coreRadius) * pixScale
								if dCoreOuterPx < 1.8 {
									rMid := coreRadius * 0.62
									rInner := coreRadius * 0.28
									dCoreMidPx := (r - rMid) * pixScale
									dCoreInnerPx := (r - rInner) * pixScale

									// Crisp 3-ring silkscreen target colors contrasting with the surrounding zone
									ring1Col := carbonIndigo
									ring2Col := solarOchre
									ring3Col := vermilionRed
									if invertPol {
										ring1Col = cottonPaper
										ring2Col = kingfisherTeal
										ring3Col = solarOchre
									}

									medCol := ring1Col
									covMid := 1.0 - common.Smoothstep(-0.42, 0.42, dCoreMidPx)
									medCol = render.LerpOklab(medCol, ring2Col, covMid)
									lineMid := 1.0 - common.Smoothstep(0.0, 0.78, math.Abs(dCoreMidPx))
									medCol = render.LerpOklab(medCol, deepInkRim, lineMid*0.92)

									covIn := 1.0 - common.Smoothstep(-0.42, 0.42, dCoreInnerPx)
									medCol = render.LerpOklab(medCol, ring3Col, covIn)
									lineIn := 1.0 - common.Smoothstep(0.0, 0.75, math.Abs(dCoreInnerPx))
									medCol = render.LerpOklab(medCol, deepInkRim, lineIn*0.92)

									covOuter := 1.0 - common.Smoothstep(-0.42, 0.42, dCoreOuterPx)
									sampleCol = render.LerpOklab(sampleCol, medCol, covOuter)

									// Double-hairline Solar-Ochre + Carbon-Indigo registration bezel around the medallion
									goldBezel := 1.0 - common.Smoothstep(0.0, 0.82, math.Abs(dCoreOuterPx-1.15))
									darkBezel := 1.0 - common.Smoothstep(0.0, 0.78, math.Abs(dCoreOuterPx))
									sampleCol = render.LerpOklab(sampleCol, solarOchre, goldBezel*0.92)
									sampleCol = render.LerpOklab(sampleCol, deepInkRim, darkBezel*0.95)
								}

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
