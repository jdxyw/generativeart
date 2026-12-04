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

type coralMeanderLitho struct {
	scale   int
	levels  int
	warpAmp float64
}

// NewCoralMeanderLitho returns a CoralMeanderLitho generator that synthesizes
// an Organic Biological Turing-Coral Morphogenesis & Japanese Mokuhanga
// Multi-Block Woodcut/Lithograph Print
// (有机图灵珊瑚迷宫木版石版画：苔藓翡翠、赤陶珊瑚与宣纸等高版印):
// constructing an exact periodic anisotropic Turing ring-spectrum wave
// superposition on a 2-stage divergence-free curl-warped plane, with exact
// analytical 2D Euclidean pixel-distance contour carving across 5 botanical
// woodblock ink plates on warm antique Japanese Kozō paper.
func NewCoralMeanderLitho(scale, levels int, warpAmp float64) *coralMeanderLitho {
	if scale <= 0 {
		scale = 11
	}
	if levels <= 0 {
		levels = 5
	}
	if warpAmp <= 0 {
		warpAmp = 1.0
	}
	return &coralMeanderLitho{
		scale:   common.ConstrainInt(scale, 5, 28),
		levels:  common.ConstrainInt(levels, 3, 12),
		warpAmp: common.Constrain(warpAmp, 0.2, 2.2),
	}
}

// Generative renders the static CoralMeanderLitho woodblock print.
func (cml *coralMeanderLitho) Generative(c *generativeart.Canva) {
	cml.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping CoralMeanderLitho animation.
func (cml *coralMeanderLitho) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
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
		seed = 20264109
	}
	ne := common.NewNoiseEngine(seed)

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. 5-PLATE MOKUHANGA UKIYO-E / AEGEAN MINERAL WOODBLOCK PALETTE
	// Exact 6-stop uniform spacing (0.00, 0.20, 0.40, 0.60, 0.80, 1.00)
	// Supports -palette switching via render.ResolveCyclicGradient
	// =========================================================================
	palGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.UkiyoE,
		color.RGBA{R: 13, G: 31, B: 72, A: 255},   // 0.00: Plate 0 Deep Prussian Ultramarine (#0D1F48)
		color.RGBA{R: 23, G: 100, B: 166, A: 255}, // 0.20: Plate 1 Aegean Sapphire Cerulean (#1764A6)
		color.RGBA{R: 29, G: 178, B: 180, A: 255}, // 0.40: Plate 2 Luminous Kingfisher Turquoise (#1DB2B4)
		color.RGBA{R: 230, G: 66, B: 52, A: 255},  // 0.60: Plate 3 Japanese Shu-iro Vermilion Coral (#E64234)
		color.RGBA{R: 248, G: 188, B: 56, A: 255}, // 0.80: Plate 4 Radiant Sunburst Gold (#F8BC38)
		color.RGBA{R: 13, G: 31, B: 72, A: 255},   // 1.00: Cyclic wrap
	)

	pineCharcoal := palGrad.SampleOklab(0.00)
	forestTeal := palGrad.SampleOklab(0.20)
	mossEmerald := palGrad.SampleOklab(0.40)
	terracottaCoral := palGrad.SampleOklab(0.60)
	burnishedGold := palGrad.SampleOklab(0.80)

	// Warm Antique Japanese Kozō Paper (#F6EFE2) & Luminous Porcelain Ivory (#FBF4E4)
	kozoPaper := color.RGBA{R: 246, G: 239, B: 226, A: 255}
	parchmentIvory := render.LerpOklab(color.RGBA{R: 251, G: 244, B: 228, A: 255}, burnishedGold, 0.08)
	celadonSage := render.LerpOklab(mossEmerald, parchmentIvory, 0.44)
	sumiKeyInk := render.LerpOklab(pineCharcoal, color.RGBA{R: 8, G: 14, B: 30, A: 255}, 0.65)
	persimmonWarm := render.LerpOklab(terracottaCoral, burnishedGold, 0.42)
	shadedCoral := render.LerpOklab(terracottaCoral, color.RGBA{R: 158, G: 26, B: 58, A: 255}, 0.34)
	lichenHighlight := render.LerpOklab(celadonSage, parchmentIvory, 0.42)
	abyssTeal := render.LerpOklab(pineCharcoal, forestTeal, 0.36)

	// Ultra-clean 2.5% deckled archival parchment border
	const marginFrac = 0.025
	const innerSpan = 1.0 - 2.0*marginFrac
	pixScale := innerSpan * minDim
	twoPi := 2.0 * math.Pi

	// =========================================================================
	// 2. PRECOMPUTED TURING RING-SPECTRUM WAVE TABLE (M = 14) & CURL MODES
	// =========================================================================
	const numWaves = 14
	invSqrtM := 1.0 / math.Sqrt(float64(numWaves))
	k0 := float64(cml.scale) * twoPi * 0.78
	wAmp := cml.warpAmp
	subLevels := float64(cml.levels)

	type turingWave struct {
		kx, ky   float64
		k2x, k2y float64
		phase    float64
		phase2   float64
		dir      float64
		weight   float64
	}

	var waves [numWaves]turingWave
	goldenAngle := math.Pi * (3.0 - math.Sqrt(5.0))
	seedPhase := float64(seed%10000) * 0.00062831853

	for m := 0; m < numWaves; m++ {
		fm := float64(m)
		// Distribute wave directions uniformly across [0, pi) with subtle golden-angle
		// offset so no two waves are antiparallel twins, yielding uniform, plump
		// labyrinthine brain-coral meanders and clean tri-junction saddles.
		ang := (fm+0.5)*(math.Pi/float64(numWaves)) + 0.09*math.Sin(fm*goldenAngle+seedPhase)
		// Gentle organic reef anisotropy along the diagonal current
		aniso := 1.0 + 0.04*math.Cos(2.0*(ang-0.68))
		km := k0 * aniso

		dir := 1.0
		if m%2 == 1 {
			dir = -1.0
		}
		ph1 := math.Mod(fm*goldenAngle*3.71+seedPhase*float64(m+1), twoPi)
		ph2 := math.Mod(fm*goldenAngle*5.13-seedPhase*float64(m+3), twoPi)

		// Secondary harmonic vector for rounded coral polyp terminations
		ang2 := ang + 0.48*dir
		waves[m] = turingWave{
			kx:     km * math.Cos(ang),
			ky:     km * math.Sin(ang),
			k2x:    km * 1.50 * math.Cos(ang2),
			k2y:    km * 1.50 * math.Sin(ang2),
			phase:  ph1,
			phase2: ph2,
			dir:    dir,
			weight: 1.0 + 0.08*math.Cos(fm*1.9),
		}
	}

	// Divergence-free streamfunction modes for Curl2D(x, y):
	// Curl2D(x, y) = (dPsi/dy, -dPsi/dx), guaranteeing div(Curl2D) == 0 everywhere
	// and providing exact analytical Jacobian derivatives for dT/dux, dT/duy.
	type curlMode struct {
		fx, fy float64
		phase  float64
		amp    float64
	}
	curlModes := [6]curlMode{
		{fx: 1.00 * twoPi, fy: 0.72 * twoPi, phase: 0.45 + seedPhase, amp: 0.28},
		{fx: -0.68 * twoPi, fy: 1.12 * twoPi, phase: 1.82 - seedPhase, amp: 0.24},
		{fx: 1.24 * twoPi, fy: -0.84 * twoPi, phase: 3.10 + seedPhase*1.7, amp: 0.20},
		{fx: 0.42 * twoPi, fy: 1.38 * twoPi, phase: 4.55 - seedPhase*0.8, amp: 0.17},
		{fx: -1.32 * twoPi, fy: -0.56 * twoPi, phase: 2.35 + seedPhase*2.1, amp: 0.14},
		{fx: 0.88 * twoPi, fy: 1.18 * twoPi, phase: 5.40 - seedPhase*1.3, amp: 0.12},
	}

	// evalCurl2D returns the divergence-free 2D curl vector (cx, cy) and its exact
	// 2x2 Jacobian partial derivatives (dcx_dx, dcx_dy, dcy_dx, dcy_dy).
	evalCurl2D := func(x, y, tShift float64) (cx, cy, dcxDx, dcxDy, dcyDx, dcyDy float64) {
		for i := 0; i < len(curlModes); i++ {
			cm := curlModes[i]
			arg := cm.fx*x + cm.fy*y + cm.phase + tShift
			s, co := math.Sincos(arg)
			// Psi_i = (amp / twoPi) * sin(arg)
			// cx = dPsi/dy = amp * (fy / twoPi) * cos(arg)
			// cy = -dPsi/dx = -amp * (fx / twoPi) * cos(arg)
			wy := cm.amp * (cm.fy / twoPi)
			wx := -cm.amp * (cm.fx / twoPi)

			cx += wy * co
			cy += wx * co

			dcxDx -= wy * cm.fx * s
			dcxDy -= wy * cm.fy * s
			dcyDx -= wx * cm.fx * s
			dcyDy -= wx * cm.fy * s
		}
		return
	}

	// evalTuringField evaluates the exact periodic anisotropic Turing-Labyrinth
	// spectral field T(ux, uy, phi) in [-1, 1], its exact analytical gradient
	// (dTdux, dTduy), and the warped domain coordinates (qx, qy).
	evalTuringField := func(ux, uy float64) (T, dTdux, dTduy, qx, qy float64) {
		// 2-stage divergence-free organic domain warp:
		// Gentle, non-pinching streamfunction flow keeps coral meanders plump and cohesive
		const s1 = 1.15
		const s2 = 2.15
		a1 := 0.085 * wAmp
		a2 := 0.028 * wAmp

		// Subtle breathing phase modulation on the streamfunction (zero-seam periodic)
		breath := 0.16 * math.Sin(phi)
		c1x, c1y, dc1xDx, dc1xDy, dc1yDx, dc1yDy := evalCurl2D(ux*s1, uy*s1, breath)
		c2x, c2y, dc2xDx, dc2xDy, dc2yDx, dc2yDy := evalCurl2D(ux*s2+1.7, uy*s2-1.3, -breath)

		qx = ux + a1*c1x + a2*c2x
		qy = uy + a1*c1y + a2*c2y

		// Exact 2x2 Jacobian of q(ux, uy)
		dqxDux := 1.0 + a1*s1*dc1xDx + a2*s2*dc2xDx
		dqxDuy := a1*s1*dc1xDy + a2*s2*dc2xDy
		dqyDux := a1*s1*dc1yDx + a2*s2*dc2yDx
		dqyDuy := 1.0 + a1*s1*dc1yDy + a2*s2*dc2yDy

		// Sum M = 14 plane waves on the Turing instability ring k0
		var sum1, dsum1Dqx, dsum1Dqy float64
		var sum2, dsum2Dqx, dsum2Dqy float64

		for m := 0; m < numWaves; m++ {
			wv := waves[m]
			theta := wv.kx*qx + wv.ky*qy + wv.phase + wv.dir*phi
			s, co := math.Sincos(theta)
			sum1 += wv.weight * co
			dsum1Dqx -= wv.weight * wv.kx * s
			dsum1Dqy -= wv.weight * wv.ky * s

			// Weak coupled activator harmonic creates rounded coral polyp crowns
			theta2 := wv.k2x*qx + wv.k2y*qy + wv.phase2 - wv.dir*phi
			s2w, co2w := math.Sincos(theta2)
			sum2 += wv.weight * co2w
			dsum2Dqx -= wv.weight * wv.k2x * s2w
			dsum2Dqy -= wv.weight * wv.k2y * s2w
		}

		raw := invSqrtM * (sum1 + 0.08*sum2)
		drawDqx := invSqrtM * (dsum1Dqx + 0.08*dsum2Dqx)
		drawDqy := invSqrtM * (dsum1Dqy + 0.08*dsum2Dqy)

		// Balanced reaction-diffusion compression (beta = 0.88) preserves wide,
		// breathable Mokuhanga terraces across all 5 botanical plates
		const beta = 0.88
		tanhBeta := math.Tanh(beta)
		th := math.Tanh(beta * raw)
		sech2 := 1.0 - th*th
		dTdRaw := (beta * sech2) / tanhBeta

		T = common.Constrain(th/tanhBeta, -1.0, 1.0)
		dTdqx := dTdRaw * drawDqx
		dTdqy := dTdRaw * drawDqy

		// Chain rule: grad_u(T) = J_q^T * grad_q(T)
		dTdux = dTdqx*dqxDux + dTdqy*dqyDux
		dTduy = dTdqx*dqxDuy + dTdqy*dqyDuy
		return
	}

	// =========================================================================
	// 3. PARALLEL 2x2 SUPERSAMPLED MOKUHANGA LITHOGRAPH RENDERER
	// =========================================================================
	subOffsets := [2]float64{0.25, 0.75}
	// Balanced 5-plate thresholds giving generous terrace widths to Emerald,
	// Celadon-Sage, and Terracotta-Coral plates as well as Abyss and Gold/Ivory Crown
	plateThresholds := [4]float64{-0.48, -0.14, 0.16, 0.46}

	numWorkers := runtime.NumCPU() * 2
	if numWorkers < 1 {
		numWorkers = 1
	}
	if numWorkers > h {
		numWorkers = h
	}

	var wg sync.WaitGroup
	rowsPerWorker := (h + numWorkers - 1) / numWorkers

	for workerID := 0; workerID < numWorkers; workerID++ {
		y0 := workerID * rowsPerWorker
		y1 := y0 + rowsPerWorker
		if y1 > h {
			y1 = h
		}
		if y0 >= y1 {
			continue
		}

		wg.Add(1)
		go func(rowStart, rowEnd int) {
			defer wg.Done()

			for py := rowStart; py < rowEnd; py++ {
				fy := float64(py)
				uyCenter := (fy + 0.5) / fh

				// Authentic horizontal cherry-wood block grain (bokashi baren rubbing texture)
				woodWave := math.Sin(fy*0.42+2.4*math.Sin(fy*0.045)) * 0.5
				woodWave2 := math.Cos(fy*1.15+1.8*math.Cos(fy*0.09)) * 0.5

				for px := 0; px < w; px++ {
					fx := float64(px)
					uxCenter := (fx + 0.5) / fw

					// Fine Japanese Kozō mulberry paper fiber tooth
					nFiber1 := ne.Perlin2D(uxCenter*110.0, uyCenter*110.0)
					nFiber2 := ne.Perlin2D(uxCenter*29.0+4.3, uyCenter*29.0-2.7)
					// Subtle horizontal cherry-wood block grain (baren rubbing texture)
					nWood := ne.Perlin2D(uxCenter*5.5, uyCenter*68.0+woodWave*0.20)
					barenGrain := 0.5 + 0.22*nWood + 0.12*woodWave2
					paperGrain := (nFiber1*0.60 + nFiber2*0.40) * 0.012

					// Organic deckled border wobble (hand-torn Kozō paper margin)
					deckleWobble := 0.0020*math.Sin(uxCenter*34.0+uyCenter*19.0) +
						0.0012*nFiber2

					var accR, accG, accB float64

					for sy := 0; sy < 2; sy++ {
						v := (fy + subOffsets[sy]) / fh
						for sx := 0; sx < 2; sx++ {
							u := (fx + subOffsets[sx]) / fw

							// Signed pixel distance to the 2.5% deckled print block edge
							effMargin := marginFrac + deckleWobble
							dLeft := (u - effMargin) * fw
							dRight := (1.0 - effMargin - u) * fw
							dTop := (v - effMargin) * fh
							dBottom := (1.0 - effMargin - v) * fh
							dBlockPx := math.Min(math.Min(dLeft, dRight), math.Min(dTop, dBottom))

							var sampleCol color.RGBA

							if dBlockPx < 0.0 {
								// Outside woodblock impression: warm antique Kozō paper margin
								outerPx := -dBlockPx
								// Subtle debossed plate-mark shadow just outside the woodblock edge
								deboss := math.Exp(-outerPx*0.45) * 0.14
								sampleCol = render.LerpOklab(kozoPaper, pineCharcoal, deboss)
							} else {
								// Normalized interior coordinates in [0, 1]^2
								ux := (u - marginFrac) / innerSpan
								uy := (v - marginFrac) / innerSpan

								T, dTdux, dTduy, qx, qy := evalTuringField(ux, uy)

								// Exact 2D Euclidean gradient norm in pixel units
								gradNormU := math.Hypot(dTdux, dTduy)
								gradNormPx := math.Max(1e-4, gradNormU/pixScale)

								// Directional lighting derivative along NW->SE botanical illumination
								// for subtle carved woodblock relief beveling on contour ridges
								lightDeriv := (0.68*dTdux + 0.73*dTduy) / math.Max(1e-3, gradNormU)

								// Diagonal sunlit reef bloom weight: concentrates warm Terracotta-Coral
								// along the sunlit diagonal reef current while preserving rich saturation
								reefDiag := 0.5 + 0.5*math.Sin((qx-0.65*qy)*twoPi*0.75+0.4*math.Cos((qx+qy)*twoPi*0.5))
								sunlitBloom := common.Constrain(0.68+0.32*reefDiag, 0.0, 1.0)

								// ---------------------------------------------------------
								// PLATE 0: Deepest Valley / Sea-Floor Abyss (T < -0.48)
								// Deep Pine-Charcoal Ink (#0E2226) with clean contour-parallel
								// sarashi-me chisel clearing flutes (zero blotchy noise)
								// ---------------------------------------------------------
								t0 := common.Constrain((T+1.0)/0.52, 0.0, 1.0)
								plate0Col := render.LerpOklab(sumiKeyInk, abyssTeal, common.Smoothstep(0.0, 1.0, t0)*0.62+0.08*(barenGrain-0.5))
								// Clean contour-parallel woodblock clearing grooves in the deepest troughs
								abyssFlute := 0.5 + 0.5*math.Cos((T+1.0)*subLevels*math.Pi*3.2)
								fluteMask := common.Smoothstep(0.0, 0.75, 1.0-t0)
								plate0Col = render.LerpOklab(plate0Col, forestTeal, abyssFlute*fluteMask*0.18)

								// ---------------------------------------------------------
								// PLATE 1: Lower Coral Canyon Wall (-0.48 <= T < -0.14)
								// Lush Forest-Teal & Moss Emerald (#1B5E58 -> #2F8A76)
								// ---------------------------------------------------------
								t1 := common.Constrain((T - (-0.48))/0.34, 0.0, 1.0)
								plate1Base := render.LerpOklab(forestTeal, mossEmerald, common.Smoothstep(0.0, 1.0, t1))
								plate1Col := render.LerpOklab(plate1Base, celadonSage, 0.22*t1+0.08*(barenGrain-0.5))

								// ---------------------------------------------------------
								// PLATE 2: Mid Terraced Lichen Ridge (-0.14 <= T < 0.16)
								// Soft Celadon-Sage & Lichen Mist (#8DC4A8) with clean
								// bokashi gradation from emerald shadow to warm sage mist
								// ---------------------------------------------------------
								t2 := common.Constrain((T - (-0.14))/0.30, 0.0, 1.0)
								plate2Base := render.LerpOklab(mossEmerald, celadonSage, 0.28+0.72*common.Smoothstep(0.0, 1.0, t2))
								plate2Col := render.LerpOklab(plate2Base, lichenHighlight, common.Smoothstep(0.15, 0.95, t2)*0.46+0.08*(barenGrain-0.5))

								// ---------------------------------------------------------
								// PLATE 3: Upper Sunlit Coral Crest (0.16 <= T < 0.46)
								// Lush Terracotta-Coral & Persimmon (#D95C44) with warm
								// burnished gold bokashi toward the upper crown
								// ---------------------------------------------------------
								t3 := common.Constrain((T-0.16)/0.30, 0.0, 1.0)
								coralCore := render.LerpOklab(shadedCoral, terracottaCoral, sunlitBloom)
								coralCrest := render.LerpOklab(coralCore, persimmonWarm, common.Smoothstep(0.08, 0.92, t3)*0.76)
								plate3Col := render.LerpOklab(coralCrest, burnishedGold, common.Smoothstep(0.55, 1.0, t3)*0.28+0.06*(barenGrain-0.5))

								// ---------------------------------------------------------
								// PLATE 4: Highest Burnished Gold & Kozō Ivory Polyp Crown (T >= 0.46)
								// Smooth contour-following Burnished Gold (#E8B446) rim bokashi
								// graduating into Warm Kozō Ivory (#F6EEDB) with delicate central
								// coral spine septum (free of synthetic grid checkerboards)
								// ---------------------------------------------------------
								t4 := common.Constrain((T-0.46)/0.54, 0.0, 1.0)
								dPx34 := (T - plateThresholds[3]) / gradNormPx
								// Rich burnished gold collar along the outer 3.5px of the crown
								goldCollar := math.Exp(-math.Pow(math.Max(0.0, dPx34)/3.2, 1.6))
								// Smooth bokashi transition from burnished gold rim to warm Kozō ivory plateau
								crownBokashi := common.Constrain(goldCollar*0.82+(1.0-common.Smoothstep(0.0, 0.68, t4))*0.38, 0.0, 0.94)
								plate4Col := render.LerpOklab(parchmentIvory, burnishedGold, crownBokashi)
								// Subtle central coral polyp calice ridge line along the very highest spine
								if t4 > 0.48 {
									spineLine := math.Exp(-math.Pow((t4-0.68)/0.14, 2.0))
									plate4Col = render.LerpOklab(plate4Col, persimmonWarm, spineLine*0.36)
								}

								// ---------------------------------------------------------
								// COMPOSITE THE 5 MOKUHANGA PLATES USING EXACT PIXEL DISTANCE
								// dPx = (T - thresh) / |grad_px T|
								// ---------------------------------------------------------
								dPx01 := (T - plateThresholds[0]) / gradNormPx
								dPx12 := (T - plateThresholds[1]) / gradNormPx
								dPx23 := (T - plateThresholds[2]) / gradNormPx

								col := plate0Col
								col = render.LerpOklab(col, plate1Col, common.Smoothstep(-0.55, 0.55, dPx01))
								col = render.LerpOklab(col, plate2Col, common.Smoothstep(-0.55, 0.55, dPx12))
								col = render.LerpOklab(col, plate3Col, common.Smoothstep(-0.55, 0.55, dPx23))
								col = render.LerpOklab(col, plate4Col, common.Smoothstep(-0.55, 0.55, dPx34))

								// Distance in pixels to the nearest primary woodblock plate boundary
								minPlateDistPx := math.Min(
									math.Min(math.Abs(dPx01), math.Abs(dPx12)),
									math.Min(math.Abs(dPx23), math.Abs(dPx34)),
								)

								// ---------------------------------------------------------
								// DELICATE SECONDARY TOPOGRAPHIC CONTOUR CARVING
								// Masked away from primary key-block boundaries (minPlateDistPx > 1.8px)
								// so contour lines never collide or muddy the narrow terrace steps
								// ---------------------------------------------------------
								terraceClearance := common.Smoothstep(1.6, 2.8, minPlateDistPx)
								if terraceClearance > 1e-3 && T > -0.44 && T < 0.42 {
									subScaled := (T + 1.0) * 0.5 * (subLevels * 2.4)
									subFrac := subScaled - math.Floor(subScaled)
									if subFrac > 0.5 {
										subFrac = 1.0 - subFrac
									}
									subDistPx := subFrac / (gradNormPx * 0.5 * subLevels * 2.4)
									subLine := (1.0 - common.Smoothstep(0.18, 0.72, subDistPx)) * 0.24 * terraceClearance
									col = render.LerpOklab(col, sumiKeyInk, subLine)
								}

								// ---------------------------------------------------------
								// CRISP MOKUHANGA SUMI KEY-BLOCK CONTOUR LINES (~1.05px)
								// Separating every primary contour plate with clean sunlit rim relief
								// ---------------------------------------------------------
								// Signed distance to whichever plate boundary is closest (positive on upper terrace)
								signedNearestPx := dPx01
								if math.Abs(dPx12) < math.Abs(signedNearestPx) {
									signedNearestPx = dPx12
								}
								if math.Abs(dPx23) < math.Abs(signedNearestPx) {
									signedNearestPx = dPx23
								}
								if math.Abs(dPx34) < math.Abs(signedNearestPx) {
									signedNearestPx = dPx34
								}

								// Subtle sunlit bevel highlight strictly on the upper lip (signedNearestPx > 0)
								// so lower emerald/celadon/terracotta terraces remain richly saturated
								if signedNearestPx > 0.0 {
									bevelHighlight := math.Exp(-math.Pow((signedNearestPx-1.15)/0.75, 2.0)) *
										common.Constrain(lightDeriv*0.6+0.4, 0.0, 1.0) * 0.18
									col = render.LerpOklab(col, parchmentIvory, bevelHighlight)
								}

								// Sumi-e key-block ink line (~1.05px wide, razor-crisp Euclidean distance)
								keyHalfWidth := 0.52 + 0.05*nFiber1
								keyLine := 1.0 - common.Smoothstep(keyHalfWidth-0.35, keyHalfWidth+0.35, minPlateDistPx)
								if keyLine > 1e-3 {
									col = render.LerpOklab(col, sumiKeyInk, keyLine*0.92)
								}

								// Traditional Mokuhanga block-edge key rule along the 2.5% Kozō border
								if dBlockPx < 1.6 {
									borderRule := 1.0 - common.Smoothstep(0.35, 1.45, dBlockPx)
									col = render.LerpOklab(col, sumiKeyInk, borderRule*0.78)
								}

								sampleCol = col
							}

							rL, gL, bL, _ := render.ColorToLinearRGB(sampleCol)
							accR += rL
							accG += gL
							accB += bL
						}
					}

					invSamples := 0.25
					rFinal := common.Constrain(accR*invSamples+paperGrain, 0.0, 1.0)
					gFinal := common.Constrain(accG*invSamples+paperGrain*0.95, 0.0, 1.0)
					bFinal := common.Constrain(accB*invSamples+paperGrain*0.86, 0.0, 1.0)
					rc.SetPixelLinear(px, py, rFinal, gFinal, bFinal, 1.0)
				}
			}
		}(y0, y1)
	}
	wg.Wait()

	c.MergeRenderCanvas(rc)
}
