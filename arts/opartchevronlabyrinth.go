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

type opArtChevronLabyrinth struct {
	columns  int
	chevrons int
	foldAmp  float64
}

// NewOpArtChevronLabyrinth returns an OpArtChevronLabyrinth generator that synthesizes
// a museum-grade Bridget Riley "Movement in Squares" × Frank Stella "Protractor"
// Hyperbolic Folding Chevron Silkscreen Print
// (欧普折纸山谷人字纹丝网版画：双曲折叠峡谷、量角器扇窗与双极反转方阵):
// combining strictly diffeomorphic hyperbolic vertical-cleft herringbone chevrons,
// a stepped horizontal counter-chevron corridor on Midnight Carbon-Indigo ground,
// two opposing Frank Stella concentric protractor fan windows at the upper-left and
// lower-right corners, and a central nested tilted rhombus sanctuary on warm cotton rag paper.
func NewOpArtChevronLabyrinth(columns, chevrons int, foldAmp float64) *opArtChevronLabyrinth {
	if columns <= 0 {
		columns = 18
	}
	if chevrons <= 0 {
		chevrons = 28
	}
	if foldAmp <= 0 {
		foldAmp = 1.0
	}
	return &opArtChevronLabyrinth{
		columns:  common.ConstrainInt(columns, 8, 48),
		chevrons: common.ConstrainInt(chevrons, 12, 64),
		foldAmp:  common.Constrain(foldAmp, 0.4, 1.8),
	}
}

// Generative renders the static OpArtChevronLabyrinth composition.
func (ocl *opArtChevronLabyrinth) Generative(c *generativeart.Canva) {
	ocl.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping OpArtChevronLabyrinth animation.
func (ocl *opArtChevronLabyrinth) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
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

	nCols := math.Max(8.0, math.Round(float64(ocl.columns)*0.78))
	if int(nCols)%2 != 0 {
		nCols += 1.0
	}
	nChevs := float64(ocl.chevrons) * 0.78
	fold := common.Constrain(ocl.foldAmp, 0.5, 1.45)

	// 4% architectural museum mat border around the silkscreen print window
	const marginFrac = 0.04
	const innerSpan = 1.0 - 2.0*marginFrac
	pixScale := innerSpan * minDim
	twoPi := 2.0 * math.Pi

	// Strictly monotonic diffeomorphic hyperbolic cleft warp xWarp(u, v):
	// Creates two dramatic Bridget Riley "Movement in Squares" optical ravines
	// around u = 0.32 and u = 0.70 where column spacing compresses smoothly by ~4.6x
	// while maintaining dxWarp/du >= 0.54 everywhere (zero folding!).
	evalHyperbolicWarp := func(u, v float64) (wU, dwdU, dwdV, compressionRatio float64) {
		// Subtle harmonic cleft breathing that loops with 0-pixel seam via sin(phi) / cos(phi)
		c1 := 0.32 + 0.012*math.Sin(v*math.Pi-phi)
		dc1dV := 0.012 * math.Pi * math.Cos(v*math.Pi-phi)
		c2 := 0.70 - 0.012*math.Cos(v*math.Pi+phi)
		dc2dV := 0.012 * math.Pi * math.Sin(v*math.Pi+phi)

		const invS1 = 1.0 / 0.060
		const invS2 = 1.0 / 0.060
		a1 := 0.142 * fold * (1.0 + 0.05*math.Sin(phi))
		a2 := 0.142 * fold * (1.0 - 0.05*math.Sin(phi))

		rawF := func(x float64) (val, dxdU, dxdV float64) {
			arg1 := (x - c1) * invS1
			arg2 := (x - c2) * invS2
			t1 := math.Tanh(arg1)
			t2 := math.Tanh(arg2)
			sechSq1 := 1.0 - t1*t1
			sechSq2 := 1.0 - t2*t2

			val = x + a1*t1 + a2*t2
			dxdU = 1.0 + a1*invS1*sechSq1 + a2*invS2*sechSq2
			dxdV = -a1*invS1*sechSq1*dc1dV - a2*invS2*sechSq2*dc2dV
			return
		}

		f0, _, df0dV := rawF(0.0)
		f1, _, df1dV := rawF(1.0)
		fu, dfudU, dfudV := rawF(u)

		span := f1 - f0
		dSpandV := df1dV - df0dV
		invSpan := 1.0 / span

		wU = (fu - f0) * invSpan
		dwdU = dfudU * invSpan
		dwdV = ((dfudV - df0dV) - wU*dSpandV) * invSpan

		// Compression ratio in [0, 1]: 0 in open plateaus (dwdU ~ 0.56), 1 in deep ravines (dwdU ~ 2.45)
		compressionRatio = common.Constrain((dwdU-0.60)/1.65, 0.0, 1.0)
		return
	}

	// Renders the 5-ink museum silkscreen triad (structural band, chromatic counter-ribbon,
	// and solar-ochre/vermilion harmonic wire) with C1-continuous Oklab chromatic progression
	// and antialiased origami accordion facet lighting across every mitered fold seam.
	shadeChevronTriad := func(
		vScaled, cyclePitchPx, compressionRatio, foldEdgeDistPx, ux, uy, colParityF float64,
		invertPolarity bool,
		colorShift float64,
		inkMicroGrain float64,
		hasFoldSeam bool,
	) color.RGBA {
		bandIdx := int(math.Floor(vScaled))
		bandFrac := vScaled - float64(bandIdx)
		bandParity := ((bandIdx % 2) + 2) % 2

		groundCol := cottonPaper
		structCol := carbonIndigo
		rimCol := deepInkRim
		if invertPolarity {
			groundCol = carbonIndigo
			structCol = cottonPaper
			rimCol = solarOchre
		}

		// Antialiased facet mix across the vertical fold seam so odd/even pleats
		// never create a hard un-antialiased step jump at the mitered V-vertex!
		oddFacetMix := colParityF
		if hasFoldSeam {
			aaFold := common.Smoothstep(0.0, 0.70, foldEdgeDistPx)
			if colParityF > 0.5 {
				oddFacetMix = 0.5 + 0.5*aaFold
			} else {
				oddFacetMix = 0.5 * (1.0 - aaFold)
			}
		}

		// Primary structural chevron ribbon centered at u = 0.22
		darkHalfW := 0.136 - 0.014*compressionRatio
		structDistPx := (math.Abs(bandFrac-0.22) - darkHalfW) * cyclePitchPx

		// Chromatic silkscreen counter-ribbon centered at u = 0.68
		chromaHalfW := 0.126 + 0.020*compressionRatio
		chromaDistPx := (math.Abs(bandFrac-0.68) - chromaHalfW) * cyclePitchPx

		// Fine Solar-Ochre / Kingfisher / Vermilion harmonic resonance hairline at u = 0.93
		wireHalfW := 0.036 + 0.012*(1.0-compressionRatio)
		wireDistPx := (math.Abs(bandFrac-0.93) - wireHalfW) * cyclePitchPx

		// Continuous C1 chromatic progression across the field (zero step-jumps across columns or bands!):
		// Electric Kingfisher Teal -> Luminous Solar Ochre Gold -> Vermilion Silkscreen Red
		diagPhase := (ux*0.84 - uy*0.62 + 0.22*compressionRatio)*twoPi - phi + colorShift
		chromaWave := 0.5 + 0.5*math.Sin(diagPhase+float64(bandParity)*0.48)
		chromaT := common.Smoothstep(0.04, 0.96, chromaWave)

		tMid := common.Smoothstep(0.04, 0.52, chromaT)
		tHigh := common.Smoothstep(0.48, 0.96, chromaT)

		tealRich := render.LerpOklab(kingfisherTeal, cottonPaper, 0.08)
		bodyChroma := render.LerpOklab(
			render.LerpOklab(tealRich, solarOchre, tMid),
			vermilionRed,
			tHigh,
		)
		edgeChroma := render.LerpOklab(
			render.LerpOklab(solarOchre, kingfisherTeal, tMid),
			solarOchre,
			tHigh,
		)
		wireCol := render.LerpOklab(
			render.LerpOklab(vermilionRed, kingfisherTeal, tMid),
			solarOchre,
			tHigh,
		)

		// Antialiased 3D accordion origami ridge vs valley facet lighting + hyperbolic cleft depth
		if oddFacetMix > 1e-3 {
			if invertPolarity {
				groundCol = render.LerpOklab(groundCol, prussianMid, 0.16*oddFacetMix)
				bodyChroma = render.LerpOklab(bodyChroma, solarOchre, 0.10*oddFacetMix)
			} else {
				groundCol = render.LerpOklab(groundCol, paperShadow, (0.20+0.16*compressionRatio)*oddFacetMix)
				structCol = render.LerpOklab(structCol, prussianMid, 0.14*oddFacetMix)
			}
		}
		if !invertPolarity && compressionRatio > 0.15 {
			cleftShade := (compressionRatio - 0.15) / 0.85
			groundCol = render.LerpOklab(groundCol, paperShadow, 0.18*cleftShade)
		}
		if invertPolarity {
			wireCol = render.LerpOklab(wireCol, solarOchre, 0.55)
		}

		// Crisp Euclidean level-set silkscreen AA (0.85px ramp)
		structCov := 1.0 - common.Smoothstep(-0.42, 0.42, structDistPx)
		chromaCov := 1.0 - common.Smoothstep(-0.42, 0.42, chromaDistPx)
		wireScale := common.Smoothstep(7.5, 11.5, cyclePitchPx)
		wireCov := (1.0 - common.Smoothstep(-0.38, 0.38, wireDistPx)) * (0.35 + 0.65*wireScale)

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

		// Crisp vertical accordion fold-hinge hairline where V-chevrons meet at a mitered peak!
		if hasFoldSeam && foldEdgeDistPx < 1.25 {
			hingeCov := 1.0 - common.Smoothstep(0.0, 0.68, foldEdgeDistPx)
			hingeCol := regLineCol
			if invertPolarity {
				hingeCol = render.LerpOklab(solarOchre, kingfisherTeal, 0.35)
			}
			out = render.LerpOklab(out, hingeCol, hingeCov*0.36)
		}

		// Subtle risograph micro-tooth on ink coverage
		inkAmt := math.Max(structCov, math.Max(chromaCov, wireCov))
		if inkAmt > 0.05 && inkMicroGrain > 0 {
			out = render.LerpOklab(out, groundCol, inkMicroGrain*0.032*inkAmt)
		}
		return out
	}

	// Evaluates the hyperbolic herringbone chevron field in local coordinates (lx, ly)
	// with column multiplier colMult, chevron multiplier chevMult, chevron slope, and phase direction dirSign.
	evalChevronField := func(
		lx, ly, colMult, chevMult, chevronSlope, dirSign, colorShift, ux, uy, inkMicro float64,
		invertPol bool,
	) color.RGBA {
		wU, dwdU, dwdV, compRatio := evalHyperbolicWarp(lx, ly)
		effCols := math.Max(4.0, math.Round(nCols*colMult))
		effChevs := nChevs * chevMult

		uCol := wU * effCols
		colIdx := int(math.Floor(uCol))
		colFrac := uCol - float64(colIdx)
		colParity := ((colIdx % 2) + 2) % 2

		// Herringbone V-ribbons slant up (+slope) on even columns and down (-slope) on odd columns
		var vPeak float64
		if colParity == 0 {
			vPeak = colFrac
		} else {
			vPeak = 1.0 - colFrac
		}

		// Fold-symmetric 2D Euclidean pitch of vChev so left and right chevron wings
		// share the exact same perpendicular ribbon width at every vertical mitered hinge!
		dvChevDlx := math.Abs(chevronSlope) * effCols * dwdU
		dvChevDly := effChevs
		gradNormPx := math.Max(1e-4, math.Hypot(dvChevDlx, dvChevDly)/pixScale)
		cyclePitchPx := common.Constrain(1.0/gradNormPx, 4.0, 64.0)

		// Euclidean pixel distance to the nearest accordion column fold line
		colGradPx := math.Max(1e-4, math.Hypot(dwdU, dwdV)*effCols/pixScale)
		foldEdgeDistPx := math.Min(colFrac, 1.0-colFrac) / colGradPx

		// Exact even integer period (+2.0*p or -2.0*p) guarantees 0-pixel loop seam!
		vChev := ly*effChevs + chevronSlope*vPeak + dirSign*p*2.0

		return shadeChevronTriad(
			vChev, cyclePitchPx, compRatio, foldEdgeDistPx,
			ux, uy, float64(colParity),
			invertPol, colorShift, inkMicro, true,
		)
	}

	// Subpixel 2x2 supersampling offsets inside each pixel
	subOffsets := [2]float64{0.25, 0.75}
	const invSqrt2 = 0.7071067811865475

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
								// 2. MULTI-ZONE ARCHITECTURAL SILKSCREEN GEOMETRY
								//   Zone 0: Base Hyperbolic Vertical-Cleft Herringbone Chevrons
								//   Zone 1: Stepped Horizontal Counter-Chevron Band (uy in [0.39, 0.61])
								//           with 90°-rotated accordion chevrons on Carbon-Indigo ground
								//   Zone 2 & 3: Opposing Frank Stella Protractor Concentric Chevron
								//           Fan Windows at (0.0, 0.0) & (1.0, 1.0), radius 0.35, inner 0.205
								//   Zone 4: Central 3-Ring Nested Tilted Diamond Sanctuary at (0.50, 0.50)
								//           (outer 0.305, middle 0.205, inner diamond bullseye 0.112)
								// =================================================================

								// (A) Zone 1: Sweeping Horizontal Counter-Chevron Band across uy in [0.39, 0.61],
								// stepped crisply at the two vertical hyperbolic clefts (ux = 0.32 and ux = 0.70)
								stepOffset := func(x float64) float64 {
									return 0.018*math.Tanh((x-0.32)/0.036) - 0.018*math.Tanh((x-0.70)/0.036)
								}
								stepY := stepOffset(ux)
								bandMidY := 0.50 + stepY
								sdBand := math.Abs(uy-bandMidY) - 0.110

								// (B) Zone 2 & 3: Frank Stella Protractor Concentric Chevron Fan Windows
								// at upper-left corner (0.0, 0.0) and lower-right corner (1.0, 1.0)
								rArchUL := math.Hypot(ux, uy)
								sdArchUL := rArchUL - 0.350
								rArchLR := math.Hypot(ux-1.0, uy-1.0)
								sdArchLR := rArchLR - 0.350

								// (C) Zone 4: Central 3-Ring Nested Tilted Diamond / Rhombus Sanctuary at (0.50, 0.50)
								dDiamond := math.Abs(dxC) + math.Abs(dyC)
								sdDiamondOuter := (dDiamond - 0.305) * invSqrt2
								sdDiamondMid := (dDiamond - 0.205) * invSqrt2
								sdDiamondInner := (dDiamond - 0.112) * invSqrt2

								// First determine the active topmost architectural zone and its registration seam distance
								zone := 0
								borderDistPx := 999.0

								if sdBand < 0 {
									zone = 1
									borderDistPx = math.Abs(sdBand) * pixScale
								}
								if sdArchUL < 0 {
									zone = 2
									dOuter := math.Abs(sdArchUL) * pixScale
									dInner := math.Abs(rArchUL-0.205) * pixScale
									borderDistPx = math.Min(dOuter, dInner)
								}
								if sdArchLR < 0 {
									zone = 3
									dOuter := math.Abs(sdArchLR) * pixScale
									dInner := math.Abs(rArchLR-0.205) * pixScale
									borderDistPx = math.Min(dOuter, dInner)
								}
								if sdDiamondOuter < 0 {
									zone = 4
									borderDistPx = math.Min(
										math.Abs(sdDiamondOuter),
										math.Min(math.Abs(sdDiamondMid), math.Abs(sdDiamondInner)),
									) * pixScale
								}

								// Drop-shadow offsets (subtle 4px southeast silkscreen elevation!)
								// Strict painter's z-order: only layers strictly ABOVE `zone` can cast a shadow onto `zone`!
								uxSh, uySh := ux-0.008, uy-0.008
								shadowDark := 0.0
								if zone < 1 {
									sdBandSh := math.Abs(uySh-(0.50+stepOffset(uxSh))) - 0.110
									if sdBandSh < 0 {
										shadowDark = math.Max(shadowDark, 0.24*(1.0-common.Smoothstep(0.0, 0.018, sdBand)))
									}
								}
								if zone < 2 {
									sdArchULSh := math.Hypot(uxSh, uySh) - 0.350
									if sdArchULSh < 0 {
										shadowDark = math.Max(shadowDark, 0.28*(1.0-common.Smoothstep(0.0, 0.020, sdArchUL)))
									}
									sdArchLRSh := math.Hypot(uxSh-1.0, uySh-1.0) - 0.350
									if sdArchLRSh < 0 {
										shadowDark = math.Max(shadowDark, 0.28*(1.0-common.Smoothstep(0.0, 0.020, sdArchLR)))
									}
								}
								if zone < 4 {
									sdDiamondSh := (math.Abs(dxC-0.009) + math.Abs(dyC-0.009) - 0.305) * invSqrt2
									if sdDiamondSh < 0 {
										shadowDark = math.Max(shadowDark, 0.35*(1.0-common.Smoothstep(0.0, 0.022, sdDiamondOuter)))
									}
								}

								// =================================================================
								// 3. ZONE-SPECIFIC PATTERN EVALUATION
								// =================================================================
								switch zone {
								case 0:
									// Zone 0 (Base Field): Hyperbolic vertical-cleft herringbone chevrons
									// on Warm Cotton Paper ground
									sampleCol = evalChevronField(
										ux, uy,
										1.00, 1.00, 0.96, +1.0, 0.0,
										ux, uy, inkMicro, false,
									)

								case 1:
									// Zone 1 (Stepped Horizontal Counter-Chevron Corridor):
									// Rotates hyperbolic chevron pattern by 90° (horizontal accordion chevrons
									// locked to the stepped corridor contour!) on Midnight Carbon-Indigo ground!
									uyStepped := common.Constrain(uy-stepY, 0.0, 1.0)
									sampleCol = evalChevronField(
										uyStepped, ux,
										1.28, 1.04, 0.92, -1.0, math.Pi*0.78,
										ux, uy, inkMicro, true,
									)

								case 2, 3:
									// Zone 2 & 3: Frank Stella Protractor Concentric Chevron Fan Windows
									// at (0.0, 0.0) and (1.0, 1.0) with inner polarity-reversal ring at r = 0.205!
									var rArch, thetaArch, dirSign, colorShift, chevSlope float64
									var invertPol bool
									if zone == 2 {
										rArch = rArchUL
										thetaArch = math.Atan2(uy, ux) // in [0, pi/2]
										if rArch < 0.205 {
											invertPol = true
											dirSign = -1.0
											chevSlope = -0.44
											colorShift = math.Pi * 1.15
										} else {
											invertPol = false
											dirSign = +1.0
											chevSlope = +0.44
											colorShift = math.Pi * 0.35
										}
									} else {
										rArch = rArchLR
										thetaArch = math.Atan2(1.0-uy, 1.0-ux) // in [0, pi/2]
										if rArch < 0.205 {
											invertPol = false
											dirSign = +1.0
											chevSlope = +0.44
											colorShift = math.Pi * 0.20
										} else {
											invertPol = true
											dirSign = -1.0
											chevSlope = -0.44
											colorShift = math.Pi * 1.40
										}
									}

									// 6 radial 15° protractor sectors with mitered concentric chevron rings!
									ringFreq := nChevs * 0.94
									uSector := (thetaArch / (0.5 * math.Pi)) * 6.0
									sectorIdx := int(math.Floor(uSector))
									sectorFrac := uSector - float64(sectorIdx)
									sectorParity := ((sectorIdx % 2) + 2) % 2

									var vSectorPeak float64
									if sectorParity == 0 {
										vSectorPeak = sectorFrac
									} else {
										vSectorPeak = 1.0 - sectorFrac
									}

									arcSpanPx := math.Max(0.04, rArch) * (0.5 * math.Pi / 6.0) * pixScale
									dvDrPx := ringFreq / pixScale
									dvDthetaPx := math.Abs(chevSlope) / arcSpanPx
									cyclePitchPx := common.Constrain(1.0/math.Hypot(dvDrPx, dvDthetaPx), 4.5, 56.0)

									vRing := rArch*ringFreq + chevSlope*vSectorPeak + dirSign*p*2.0
									radialEdgePx := math.Min(sectorFrac, 1.0-sectorFrac) * arcSpanPx
									compRatio := common.Constrain((0.35-rArch)/0.35, 0.0, 1.0)

									sampleCol = shadeChevronTriad(
										vRing, cyclePitchPx, compRatio, radialEdgePx,
										ux, uy, float64(sectorParity),
										invertPol, colorShift, inkMicro, true,
									)

								default:
									// Zone 4: Central 3-Ring Nested Tilted Diamond Sanctuary at (0.50, 0.50)
									if dDiamond >= 0.205 {
										// Outer Diamond Ring: Vertical-cleft counter-chevrons on Warm Cotton Paper
										// whose +-45° chevron arms align parallel to the diamond's four walls!
										sampleCol = evalChevronField(
											1.0-ux, 1.0-uy,
											1.14, 1.08, -0.94, +1.0, math.Pi*0.52,
											ux, uy, inkMicro, false,
										)
									} else if dDiamond >= 0.112 {
										// Middle Diamond Ring: 90°-orthogonal horizontal counter-chevrons
										// on Midnight Carbon-Indigo ground!
										sampleCol = evalChevronField(
											uy, ux,
											1.14, 1.12, +0.94, -1.0, math.Pi*1.42,
											ux, uy, inkMicro, true,
										)
									} else {
										// Inner Diamond Core: Concentric Mitered Diamond Bullseye on Warm Cotton Paper
										// with 4 cardinal miter hinges along dxC = 0 and dyC = 0!
										ringFreq := nChevs * 1.08
										cyclePitchPx := common.Constrain(pixScale/ringFreq, 5.0, 48.0)
										vDiam := (dDiamond*invSqrt2)*ringFreq + p*2.0
										hingeDistPx := math.Min(math.Abs(dxC), math.Abs(dyC)) * pixScale
										quadParity := 0.0
										if (dxC >= 0) != (dyC >= 0) {
											quadParity = 1.0
										}
										compRatio := common.Constrain((0.112-dDiamond)/0.112, 0.0, 1.0)
										sampleCol = shadeChevronTriad(
											vDiam, cyclePitchPx, compRatio, hingeDistPx,
											ux, uy, quadParity,
											false, math.Pi*0.18, inkMicro, true,
										)
									}
								}

								// Apply subtle silkscreen cast drop shadow outside overlapping geometric zones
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
