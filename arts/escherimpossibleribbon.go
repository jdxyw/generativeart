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

type escherImpossibleRibbon struct {
	cells   int
	stripes int
	warpAmp float64
}

// NewEscherImpossibleRibbon returns an EscherImpossibleRibbon generator that synthesizes
// an M.C. Escher × Oscar Reutersvärd × Frank Stella Isometric Impossible-Beam &
// Tumbling-Block Op-Art Silkscreen Print on Warm Cotton Rag Paper
// (埃舍尔等轴测不可能折带与三轴条纹丝网版画：六角折转窗与双极立方迷宫):
// partitioning a 60° isometric rhombille lattice into Top, Left, and Right cube/beam
// faces filled with continuous 3-axis (0°, +60°, -60°) Op-Art silkscreen stripes that
// wrap seamlessly around 3D isometric corners across a diagonal concave-well corridor,
// twin counter-positioned hexagonal optical portals, and a central 2-tier concentric
// hexagonal impossible-star medallion.
func NewEscherImpossibleRibbon(cells, stripes int, warpAmp float64) *escherImpossibleRibbon {
	if cells <= 0 {
		cells = 7
	}
	if stripes <= 0 {
		stripes = 5
	}
	if warpAmp <= 0 {
		warpAmp = 1.0
	}
	return &escherImpossibleRibbon{
		cells:   common.ConstrainInt(cells, 3, 18),
		stripes: common.ConstrainInt(stripes, 2, 12),
		warpAmp: common.Constrain(warpAmp, 0.0, 2.0),
	}
}

// Generative renders the static EscherImpossibleRibbon composition.
func (eir *escherImpossibleRibbon) Generative(c *generativeart.Canva) {
	eir.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping EscherImpossibleRibbon animation.
func (eir *escherImpossibleRibbon) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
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

	nCells := float64(eir.cells)
	nStripes := float64(eir.stripes)
	warpAmp := common.Constrain(eir.warpAmp, 0.0, 2.0)

	// 4% architectural museum mat border around the silkscreen print window
	const marginFrac = 0.04
	const innerSpan = 1.0 - 2.0*marginFrac
	pixScale := innerSpan * minDim
	twoPi := 2.0 * math.Pi
	sqrt3 := 1.7320508075688772
	halfSqrt3 := 0.8660254037844386
	invSqrt3 := 0.5773502691896258

	// Exact Euclidean signed distance to a regular pointy-top hexagon of inradius rIn.
	hexSDF := func(dx, dy, rIn float64) float64 {
		px, py := math.Abs(dx), math.Abs(dy)
		// Reflect across the 30° sector bisector normal (-0.5, sqrt(3)/2)
		dot := -0.5*px + halfSqrt3*py
		if dot > 0.0 {
			px += dot
			py -= sqrt3 * dot
		}
		py = math.Abs(py)
		py -= common.Constrain(py, 0.0, rIn*invSqrt3)
		d := math.Hypot(px-rIn, py)
		if px < rIn {
			return -d
		}
		return d
	}

	// Evaluates the 60° Isometric Rhombille (Tumbling-Block / Impossible Cube) lattice
	// centered at (cxZone, cyZone), returning:
	//   faceID:        0 = Top Face (0° stripes), 1 = Left Face (+60° stripes), 2 = Right Face (-60° stripes)
	//   a, b:          rhombus face coordinates in [0, 1]^2
	//   stripeCoord:   continuous 3-axis stripe coordinate (a + b) in [0, 2] that meets
	//                  at exact integer intervals along every shared 60° cube edge
	//   stripePitchPx: perpendicular pixel pitch of one full stripe cycle
	//   dInnerPx:      exact Euclidean distance in pixels to the 3 interior Y-ridge edges (a=0 or b=0)
	//   dOuterPx:      exact Euclidean distance in pixels to the 6 outer hex silhouette edges (a=1 or b=1)
	//   cubeParity:    true 2D integer parity of the hexagonal cell for chromatic counterpoint
	evalIsometricRhombille := func(
		lx, ly, cxZone, cyZone, effCells, effStripes, rotAngle, dirSign float64,
		invertCube bool,
	) (faceID int, a, b, stripeCoord, stripePitchPx, dInnerPx, dOuterPx float64, cubeParity int) {
		// Gentle macro-field silkscreen wave modulation that vanishes at (cxZone, cyZone)
		// and preserves exact C0 stripe continuity across every shared cube edge
		dxZ := lx - cxZone
		dyZ := ly - cyZone
		warp := 0.009 * warpAmp
		wx := dxZ + warp*math.Sin(dxZ*twoPi)*math.Cos(dyZ*twoPi+dirSign*phi)
		wy := dyZ + warp*math.Sin(dyZ*twoPi)*math.Sin(dxZ*twoPi-dirSign*phi)

		// Rotate around zone center (cxZone, cyZone) when requested by portal/medallion tier
		rx, ry := wx, wy
		if rotAngle != 0.0 {
			cA, sA := math.Cos(rotAngle), math.Sin(rotAngle)
			rx, ry = rx*cA-ry*sA, rx*sA+ry*cA
		}

		// Scale into pointy-top hexagonal lattice where circumradius R = 1, inradius = sqrt(3)/2
		hexScale := effCells * sqrt3
		hx := rx * hexScale
		hy := ry * hexScale

		// Axial / cube coordinates (q, r, s) for nearest hexagon center
		q := (sqrt3/3.0)*hx - (1.0/3.0)*hy
		r := (2.0 / 3.0) * hy
		s := -q - r

		rq := math.Round(q)
		rr := math.Round(r)
		rs := math.Round(s)

		dq := math.Abs(rq - q)
		dr := math.Abs(rr - r)
		ds := math.Abs(rs - s)
		if dq > dr && dq > ds {
			rq = -rr - rs
		} else if dr > ds {
			rr = -rq - rs
		} else {
			rs = -rq - rr
		}

		// Local offset from hexagon center in hex units
		cx := sqrt3 * (rq + 0.5*rr)
		cy := 1.5 * rr
		dx := hx - cx
		dy := hy - cy

		// Three signed perpendicular coordinates normalized by inradius sqrt(3)/2:
		// u0 = dx / (sqrt(3)/2), u1 = (-0.5*dx - (sqrt(3)/2)*dy) / (sqrt(3)/2), u2 = (0.5*dx - (sqrt(3)/2)*dy) / (sqrt(3)/2)
		u0 := dx / halfSqrt3
		u1 := (-0.5*dx - halfSqrt3*dy) / halfSqrt3
		u2 := (0.5*dx - halfSqrt3*dy) / halfSqrt3

		// True 2D coloring parity across both q and r axial coordinates
		cubeParity = ((int(rq) + int(rr)*2) % 3 + 3) % 3

		// Flip convex cube into concave Escher well when requested by zone
		if invertCube {
			u0, u1, u2 = -u0, -u1, -u2
		}

		// Partition hexagon into 3 isometric 60°/120° rhombi:
		//   Top Face   (u1 >= 0 && u2 >= 0): stripes along 0°   via u1 + u2
		//   Left Face  (u0 <  0 && u2 <  0): stripes along +60° via -u0 - u2
		//   Right Face (u0 >= 0 && u1 <  0): stripes along -60° via u0 - u1
		// Across ALL 3 interior Y-edges (a=0 or b=0) AND all 6 outer hex edges (a=1 or b=1),
		// stripeCoord = a + b is 100% continuous across neighboring faces!
		if u1 >= 0.0 && u2 >= 0.0 {
			faceID = 0 // Top Face (0° horizontal silkscreen bands)
			a = common.Constrain(u1, 0.0, 1.0)
			b = common.Constrain(u2, 0.0, 1.0)
		} else if u0 < 0.0 && u2 < 0.0 {
			faceID = 1 // Left Face (+60° isometric silkscreen bands)
			a = common.Constrain(-u0, 0.0, 1.0)
			b = common.Constrain(-u2, 0.0, 1.0)
		} else {
			faceID = 2 // Right Face (-60° isometric silkscreen bands)
			a = common.Constrain(u0, 0.0, 1.0)
			b = common.Constrain(-u1, 0.0, 1.0)
		}

		stripeCoord = a + b

		// Exact Euclidean distances in pixels to interior Y-ridge vs outer hex edges
		hexUnitPx := pixScale / hexScale
		dInnerPx = halfSqrt3 * math.Min(a, b) * hexUnitPx
		dOuterPx = halfSqrt3 * math.Min(1.0-a, 1.0-b) * hexUnitPx

		// Gradient norm of (a + b) in hex space is 1 / (sqrt(3)/2), so one stripe cycle
		// in (a + b)*effStripes has exact perpendicular pitch in pixels:
		stripePitchPx = common.Constrain((halfSqrt3*hexUnitPx)/effStripes, 6.0, 64.0)
		return
	}

	// Shades an isometric cube face with razor-sharp 5-ink Tate Gallery silkscreen stripes
	// and an unmistakable 3-tier architectural chiaroscuro hierarchy:
	//   Top Face   (faceID 0): High-luminance sunlit warm cotton paper + solar ochre gold + vermilion
	//   Left Face  (faceID 1): Mid-luminance cool celadon/kingfisher teal + carbon-indigo
	//   Right Face (faceID 2): Deep-shadow carbon-indigo + prussian teal + glowing vermilion/gold
	shadeIsometricFace := func(
		faceID int,
		vScaled, cyclePitchPx, dInnerPx, dOuterPx, ux, uy float64,
		cubeParity int,
		invertPolarity bool,
		colorShift, inkMicroGrain float64,
	) color.RGBA {
		bandIdx := int(math.Floor(vScaled))
		bandFrac := vScaled - float64(bandIdx)
		bandParity := ((bandIdx % 2) + 2) % 2

		// Smooth diagonal chromatic wave across the print
		diagPhase := (ux*0.82 - uy*0.64)*twoPi - phi + colorShift + float64(cubeParity)*0.45
		chromaWave := 0.5 + 0.5*math.Sin(diagPhase+float64(bandParity)*0.38)
		chromaT := common.Smoothstep(0.08, 0.92, chromaWave)

		var groundCol, primaryCol, primaryRim, counterCol, counterRim, wireCol color.RGBA

		switch faceID {
		case 0:
			// Top Face (0° horizontal ribbons): Sunlit Zenith Plane
			if !invertPolarity {
				groundCol = cottonPaper
				primaryCol = render.LerpOklab(solarOchre, vermilionRed, 0.16+0.48*chromaT)
				primaryRim = vermilionRed
				counterCol = render.LerpOklab(vermilionRed, solarOchre, 0.22+0.55*(1.0-chromaT))
				counterRim = carbonIndigo
				wireCol = carbonIndigo
			} else {
				// Inverted Vault Top: Deep Carbon-Indigo ground with crisp Warm Ivory & Kingfisher Teal ribbons
				groundCol = carbonIndigo
				primaryCol = cottonPaper
				primaryRim = solarOchre
				counterCol = kingfisherTeal
				counterRim = cottonPaper
				wireCol = solarOchre
			}

		case 1:
			// Left Face (+60° isometric ribbons): Cool Halftone Teal Plane
			if !invertPolarity {
				groundCol = render.LerpOklab(kingfisherTeal, cottonPaper, 0.54)
				primaryCol = kingfisherTeal
				primaryRim = prussianMid
				counterCol = carbonIndigo
				counterRim = deepInkRim
				wireCol = cottonPaper
			} else {
				// Inverted Vault Left: Luminous Warm Cotton Paper with Electric Teal & Carbon-Indigo ribbons
				groundCol = cottonPaper
				primaryCol = kingfisherTeal
				primaryRim = prussianMid
				counterCol = carbonIndigo
				counterRim = deepInkRim
				wireCol = vermilionRed
			}

		default:
			// Right Face (-60° isometric ribbons): Deep Shadow Carbon-Indigo Plane
			if !invertPolarity {
				groundCol = carbonIndigo
				primaryCol = render.LerpOklab(kingfisherTeal, carbonIndigo, 0.22)
				primaryRim = kingfisherTeal
				counterCol = render.LerpOklab(vermilionRed, solarOchre, 0.25+0.55*chromaT)
				counterRim = solarOchre
				wireCol = solarOchre
			} else {
				// Inverted Vault Right: Deepest Midnight Rim with glowing Solar Gold & Vermilion ribbons
				groundCol = deepInkRim
				primaryCol = solarOchre
				primaryRim = cottonPaper
				counterCol = vermilionRed
				counterRim = solarOchre
				wireCol = cottonPaper
			}
		}

		// Three interlocking silkscreen bands inside each unit period u in [0, 1):
		//   1. Primary architectural ribbon centered at u = 0.24
		//   2. Counterpoint ribbon centered at u = 0.67
		//   3. Fine harmonic registration wire centered at u = 0.93
		// All three positions are identical across Face 0, Face 1, and Face 2 so every
		// ribbon wraps across all 60° cube edges with zero phase offset!
		primHalfW := 0.150
		primDistPx := (math.Abs(bandFrac-0.24) - primHalfW) * cyclePitchPx

		countHalfW := 0.132
		countDistPx := (math.Abs(bandFrac-0.67) - countHalfW) * cyclePitchPx

		wireHalfW := 0.036
		wireDistPx := (math.Abs(bandFrac-0.93) - wireHalfW) * cyclePitchPx

		// True Euclidean level-set silkscreen AA (0.84px ramp)
		primCov := 1.0 - common.Smoothstep(-0.42, 0.42, primDistPx)
		countCov := 1.0 - common.Smoothstep(-0.42, 0.42, countDistPx)
		wireCov := 1.0 - common.Smoothstep(-0.38, 0.38, wireDistPx)

		// Subtle silkscreen ink-edge pressure bead
		primBead := (1.0 - common.Smoothstep(0.0, 1.0, math.Abs(primDistPx))) * primCov
		countBead := (1.0 - common.Smoothstep(0.0, 0.95, math.Abs(countDistPx))) * countCov

		out := groundCol
		if wireCov > 1e-4 {
			out = render.LerpOklab(out, wireCol, wireCov*0.90)
		}
		if primCov > 1e-4 {
			pInk := render.LerpOklab(primaryCol, primaryRim, primBead*0.24)
			out = render.LerpOklab(out, pInk, primCov)
		}
		if countCov > 1e-4 {
			cInk := render.LerpOklab(counterCol, counterRim, countBead*0.22)
			out = render.LerpOklab(out, cInk, countCov)
		}

		// Crisp architectural isometric Y-ridge highlight + outer cube edge registration hairline
		// (No wide dark vignette smudge — keeps silkscreen colors 100% pure and luminous!)
		if dInnerPx < 1.55 {
			ridgeHighlight := 1.0 - common.Smoothstep(0.0, 0.65, math.Abs(dInnerPx-0.90))
			ridgeCol := cottonPaper
			if invertPolarity {
				ridgeCol = solarOchre
			}
			out = render.LerpOklab(out, ridgeCol, ridgeHighlight*0.68)
		}
		edgeDistPx := math.Min(dInnerPx, dOuterPx)
		if edgeDistPx < 0.85 {
			edgeLine := 1.0 - common.Smoothstep(0.0, 0.62, edgeDistPx)
			edgeInk := deepInkRim
			if invertPolarity {
				edgeInk = render.LerpOklab(deepInkRim, solarOchre, 0.35)
			}
			out = render.LerpOklab(out, edgeInk, edgeLine*0.88)
		}

		// Subtle risograph micro-tooth on ink coverage
		inkAmt := math.Max(primCov, math.Max(countCov, wireCov))
		if inkAmt > 0.05 && inkMicroGrain > 0 {
			out = render.LerpOklab(out, groundCol, inkMicroGrain*0.028*inkAmt)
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
								// 2. MULTI-ZONE ARCHITECTURAL SILKSCREEN GEOMETRY (STRICT PAINTER'S Z-ORDER)
								//   Zone 0 (Base): 60° Isometric Rhombille Ribbon Field
								//   Zone 1 (Sweeping 60° Isometric Diagonal Beam Corridor):
								//          Flips cube orientation upside-down (concave Escher wells)
								//          & flips polarity to deep Midnight Carbon-Indigo ground!
								//   Zone 2 & 3 (Counter-Positioned Regular Hexagonal Portals at
								//          (0.74, 0.26) and (0.26, 0.74), outer inradius 0.175,
								//          inner nested hexagon 0.095): ±30° lattice refraction
								//          with concentric cube star centered in each portal!
								//   Zone 4 (Central 3-Tier Concentric Hexagonal Impossible-Star
								//          Medallion at (0.50, 0.50), inradii 0.255 / 0.172 / 0.092):
								//          Alternating warm/inverted-indigo concentric rings with a
								//          monumental central isometric cube bullseye!
								// =================================================================

								// (A) Sweeping 60° Isometric Diagonal Beam Corridor (tilted -30°)
								cosD, sinD := halfSqrt3, -0.5
								sDiag := dxC*cosD - dyC*sinD
								tDiag := dxC*sinD + dyC*cosD
								corridorHalfW := 0.138 + 0.032*math.Cos(sDiag*math.Pi*3.0)
								sdCorridor := math.Abs(tDiag) - corridorHalfW

								// (B) Upper-Right (0.74, 0.26) & Lower-Left (0.26, 0.74) Regular Hexagonal Portals
								dxPA, dyPA := ux-0.74, uy-0.26
								sdPortalA := hexSDF(dxPA, dyPA, 0.175)
								sdPortalAInner := hexSDF(dxPA, dyPA, 0.095)

								dxPB, dyPB := ux-0.26, uy-0.74
								sdPortalB := hexSDF(dxPB, dyPB, 0.175)
								sdPortalBInner := hexSDF(dxPB, dyPB, 0.095)

								// (C) Central 3-Tier Concentric Hexagonal Impossible-Star Medallion at (0.50, 0.50)
								sdCenterOuter := hexSDF(dxC, dyC, 0.255)
								sdCenterMid := hexSDF(dxC, dyC, 0.172)
								sdCenterInner := hexSDF(dxC, dyC, 0.092)

								// Step 1: Resolve active topmost zone and its internal boundary distances
								zone := 0
								borderDistPx := 999.0

								if sdCorridor < 0.0 {
									zone = 1
									borderDistPx = -sdCorridor * pixScale
								}
								if sdPortalA < 0.0 {
									zone = 2
									borderDistPx = math.Min(-sdPortalA, math.Abs(sdPortalAInner)) * pixScale
								}
								if sdPortalB < 0.0 {
									zone = 3
									borderDistPx = math.Min(-sdPortalB, math.Abs(sdPortalBInner)) * pixScale
								}
								if sdCenterOuter < 0.0 {
									zone = 4
									borderDistPx = math.Min(-sdCenterOuter, math.Min(math.Abs(sdCenterMid), math.Abs(sdCenterInner))) * pixScale
								}

								// Step 2: Strict Painter's Z-Order cast drop shadows & outer border rules
								// ONLY layers strictly above the active `zone` can cast shadows or borders onto `zone`!
								shadowDark := 0.0
								sDiagSh := (dxC-0.008)*cosD - (dyC-0.008)*sinD
								tDiagSh := (dxC-0.008)*sinD + (dyC-0.008)*cosD
								sdCorridorSh := math.Abs(tDiagSh) - (0.138 + 0.032*math.Cos(sDiagSh*math.Pi*3.0))
								sdPortalASh := hexSDF(dxPA-0.008, dyPA-0.008, 0.175)
								sdPortalBSh := hexSDF(dxPB-0.008, dyPB-0.008, 0.175)
								sdCenterSh := hexSDF(dxC-0.009, dyC-0.009, 0.255)

								if zone == 0 {
									borderDistPx = math.Min(borderDistPx, sdCorridor*pixScale)
									if sdCorridorSh < 0.0 {
										shadowDark = math.Max(shadowDark, 0.24*(1.0-common.Smoothstep(0.0, 0.018, sdCorridor)))
									}
								}
								if zone < 2 {
									borderDistPx = math.Min(borderDistPx, math.Min(sdPortalA, sdPortalB)*pixScale)
									if sdPortalASh < 0.0 {
										shadowDark = math.Max(shadowDark, 0.28*(1.0-common.Smoothstep(0.0, 0.020, sdPortalA)))
									}
									if sdPortalBSh < 0.0 {
										shadowDark = math.Max(shadowDark, 0.28*(1.0-common.Smoothstep(0.0, 0.020, sdPortalB)))
									}
								}
								if zone < 4 {
									borderDistPx = math.Min(borderDistPx, sdCenterOuter*pixScale)
									if sdCenterSh < 0.0 {
										shadowDark = math.Max(shadowDark, 0.34*(1.0-common.Smoothstep(0.0, 0.022, sdCenterOuter)))
									}
								}

								// =================================================================
								// 3. ZONE-SPECIFIC ISOMETRIC ORIENTATION, CONCAVITY & HARMONICS
								// =================================================================
								baseCells := math.Max(2.5, 0.56*nCells)
								effStripes := math.Max(2.0, math.Round(0.60*nStripes))

								var cxZone, cyZone, scaleMult, rotAngle, dirSign, colorShift float64
								var invertPol, invertCube bool

								switch zone {
								case 0:
									// Base Field: Monumental 60° Isometric Rhombille Ribbon Labyrinth
									cxZone, cyZone = 0.50, 0.50
									scaleMult = 1.00
									rotAngle = 0.0
									dirSign = +1.0
									colorShift = 0.0
									invertPol = false
									invertCube = false

								case 1:
									// Diagonal Isometric Beam Corridor:
									// Flips cube orientation upside-down (concave Escher wells) & inverts polarity!
									cxZone, cyZone = 0.50, 0.50
									scaleMult = 1.08
									rotAngle = 0.0
									dirSign = -1.0
									colorShift = math.Pi * 0.85
									invertPol = true
									invertCube = true

								case 2:
									// Upper-Right Regular Hexagonal Optical Portal centered at (0.74, 0.26):
									// 30° rotated isometric lattice + nested inner hexagon at 0.095!
									cxZone, cyZone = 0.74, 0.26
									if sdPortalAInner < 0.0 {
										scaleMult = 1.16
										rotAngle = -math.Pi / 6.0
										dirSign = +1.0
										colorShift = math.Pi * 1.15
										invertPol = true
										invertCube = true
									} else {
										scaleMult = 1.05
										rotAngle = math.Pi / 6.0
										dirSign = -1.0
										colorShift = math.Pi * 0.45
										invertPol = false
										invertCube = false
									}

								case 3:
									// Lower-Left Regular Hexagonal Optical Portal centered at (0.26, 0.74):
									// Counter-rotated -30° isometric lattice + nested inner hexagon at 0.095!
									cxZone, cyZone = 0.26, 0.74
									if sdPortalBInner < 0.0 {
										scaleMult = 1.16
										rotAngle = math.Pi / 6.0
										dirSign = -1.0
										colorShift = math.Pi * 0.30
										invertPol = true
										invertCube = true
									} else {
										scaleMult = 1.05
										rotAngle = -math.Pi / 6.0
										dirSign = +1.0
										colorShift = math.Pi * 1.35
										invertPol = false
										invertCube = true
									}

								default:
									// Zone 4: Central 3-Tier Concentric Hexagonal Impossible-Star Medallion at (0.50, 0.50)!
									// Outer hexagonal ring (0.172 <= r < 0.255): +30° rotated warm-ground isometric cubes
									// Middle hexagonal ring (0.092 <= r < 0.172): -30° rotated inverted-polarity concave wells
									// Inner hexagonal core (r < 0.092): 0° canonical centered Impossible Star Cube bullseye!
									cxZone, cyZone = 0.50, 0.50
									if sdCenterMid >= 0.0 {
										scaleMult = 1.04
										rotAngle = math.Pi / 6.0
										dirSign = +1.0
										colorShift = math.Pi * 0.65
										invertPol = false
										invertCube = false
									} else if sdCenterInner >= 0.0 {
										scaleMult = 1.12
										rotAngle = -math.Pi / 6.0
										dirSign = -1.0
										colorShift = math.Pi * 1.55
										invertPol = true
										invertCube = true
									} else {
										scaleMult = 1.18
										rotAngle = 0.0
										dirSign = +1.0
										colorShift = math.Pi * 0.18
										invertPol = false
										invertCube = false
									}
								}

								faceID, _, _, stripeCoord, stripePitchPx, dInnerPx, dOuterPx, cubeParity :=
									evalIsometricRhombille(ux, uy, cxZone, cyZone, baseCells*scaleMult, effStripes, rotAngle, dirSign, invertCube)

								// Exact even integer period (±2.0*p) guarantees a 0-pixel loop seam
								// as stripes wrap continuously around all 3 isometric cube faces!
								vScaled := stripeCoord*effStripes + dirSign*p*2.0

								sampleCol = shadeIsometricFace(
									faceID, vScaled, stripePitchPx, dInnerPx, dOuterPx,
									ux, uy, cubeParity, invertPol, colorShift, inkMicro,
								)

								// Apply strict painter's z-ordered silkscreen cast drop shadow onto lower zones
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
