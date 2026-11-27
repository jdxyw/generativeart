package arts

import (
	"image/color"
	"math"
	"math/rand"
	"sort"

	"github.com/jdxyw/generativeart"
	"github.com/jdxyw/generativeart/common"
	"github.com/jdxyw/generativeart/render"
)

type impastoAlpineCrest struct {
	slabs      int
	ridgeFolds int
	ridgeAmp   float64
}

// NewImpastoAlpineCrest returns an ImpastoAlpineCrest generator that synthesizes
// a full-bleed 4-sub-layer flat-chisel & palette-knife oil impasto painting of
// Folding Blue-and-Gold Alpine Ridges, Twin Sky Vortices & Canyon Rapids
// (四层平头刮刀与分簇厚涂：千里金碧群峰折带肌理、双曜云海星璇与峡谷激流):
// vector-antialiased 4-sub-layer chisel strokes that sculpt chevron-folded
// Azurite/Malachite/Gold mountain strata between a blazing solar sky vortex
// above and swirling turquoise river eddies below.
func NewImpastoAlpineCrest(slabs, ridgeFolds int, ridgeAmp float64) *impastoAlpineCrest {
	if slabs <= 0 {
		slabs = 2500
	}
	if ridgeFolds <= 0 {
		ridgeFolds = 5
	}
	if ridgeAmp <= 0 {
		ridgeAmp = 1.25
	}
	return &impastoAlpineCrest{
		slabs:      common.ConstrainInt(slabs, 1200, 6000),
		ridgeFolds: common.ConstrainInt(ridgeFolds, 3, 10),
		ridgeAmp:   common.Constrain(ridgeAmp, 0.5, 2.2),
	}
}

// Generative renders the static ImpastoAlpineCrest composition.
func (iac *impastoAlpineCrest) Generative(c *generativeart.Canva) {
	iac.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping ImpastoAlpineCrest animation.
func (iac *impastoAlpineCrest) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	minDim := math.Min(fw, fh)
	scale := minDim / 600.0

	seed := c.Seed()
	if seed == 0 {
		seed = 20263605
	}
	rng := rand.New(rand.NewSource(seed))
	ne := common.NewNoiseEngine(seed)

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. CURATED QIANLI JIANGSHAN & ALPINE IMPASTO OIL PALETTE
	// =========================================================================
	deepVoid := color.RGBA{R: 7, G: 11, B: 24, A: 255}
	navyUnder := color.RGBA{R: 16, G: 32, B: 74, A: 255}
	amberUnder := color.RGBA{R: 96, G: 38, B: 26, A: 255}
	jadeUnder := color.RGBA{R: 12, G: 66, B: 68, A: 255}

	oilGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Dunhuang,
		color.RGBA{R: 254, G: 210, B: 58, A: 255},  // 0.00: Solar Halo Gold
		color.RGBA{R: 244, G: 108, B: 44, A: 255},  // 0.16: Sunset Cinnabar Ochre
		color.RGBA{R: 208, G: 38, B: 64, A: 255},   // 0.32: Alizarin Crimson Peak
		color.RGBA{R: 24, G: 74, B: 158, A: 255},   // 0.50: Azurite Alpine Cobalt
		color.RGBA{R: 18, G: 150, B: 164, A: 255},  // 0.68: Glacier Turquoise
		color.RGBA{R: 46, G: 182, B: 118, A: 255},  // 0.84: Malachite Emerald Slope
		color.RGBA{R: 254, G: 210, B: 58, A: 255},  // 1.00: Wrap
	)
	whiteGold := color.RGBA{R: 255, G: 248, B: 218, A: 255}

	nFolds := float64(iac.ridgeFolds)
	rAmp := iac.ridgeAmp

	// Mountain S-curve jet crest yCrest(ux) separating the swirling Solar Sky from the Alpine Folds
	evalCrestY := func(ux float64) (float64, float64) {
		arg1 := ux*math.Pi*2.0 - 0.55
		yC := 0.48 - 0.14*math.Sin(arg1)
		dyC := -0.14 * (math.Pi * 2.0) * math.Cos(arg1)
		return yC, dyC
	}

	// 1. Rich Textured Oil Underpainting Ground
	for py := 0; py < h; py++ {
		uy := float64(py) / fh
		for px := 0; px < w; px++ {
			ux := float64(px) / fw
			yC, _ := evalCrestY(ux)
			nVal := 0.5 + 0.5*ne.Perlin2D(ux*2.4+1.1, uy*2.4-0.7)
			base := render.LerpOklab(deepVoid, navyUnder, nVal*0.85)
			if uy < yC {
				base = render.LerpOklab(base, amberUnder, common.Smoothstep(yC, 0.04, uy)*0.62)
			} else {
				base = render.LerpOklab(base, jadeUnder, common.Smoothstep(yC, 0.94, uy)*0.58)
			}
			rL, gL, bL, _ := render.ColorToLinearRGB(base)
			rc.SetPixelLinear(px, py, rL, gL, bL, 1.0)
		}
	}

	// =========================================================================
	// 2. CO-ROTATING JET-STREAM VORTICES & S-CURVE ALPINE RIDGE FLOW FIELD
	// Upper sky vortices have spin < 0 (bottom edge flows RIGHT +x);
	// Lower lagoon vortices have spin > 0 (top edge ALSO flows RIGHT +x);
	// Both mesh seamlessly with the rightward S-curve mountain ridge jet stream,
	// guaranteeing zero head-on saddle collisions and zero eyeball loops!
	// =========================================================================
	vortices := [4]struct {
		cx, cy float64
		rad    float64
		spin   float64
	}{
		{0.27, 0.25, 0.33, -1.98}, // Upper-Left Solar Sky Vortex (inward logarithmic spiral -> bottom flows +x)
		{0.76, 0.22, 0.30, -1.96}, // Upper-Right Cloud Eddy (inward logarithmic spiral -> bottom flows +x)
		{0.30, 0.77, 0.31, +1.96}, // Lower-Left Canyon Whirlpool (inward logarithmic spiral -> top flows +x)
		{0.73, 0.75, 0.33, +1.98}, // Lower-Right Turquoise Lagoon Vortex (inward logarithmic spiral -> top flows +x)
	}

	evalAlpineKnifeAngle := func(px, py float64) float64 {
		ux, uy := px/fw, py/fh
		yC, dyC := evalCrestY(ux)

		// Sweeping S-curve mountain ridge jet stream centered along yC(ux)
		dCrest := uy - yC
		wJet := math.Exp(-(dCrest * dCrest) / (0.22 * 0.22))
		vx := 1.0 * (0.55 + 1.45*wJet)
		vy := dyC * (0.55 + 1.45*wJet)

		for _, vt := range vortices {
			dx, dy := ux-vt.cx, uy-vt.cy
			r := math.Hypot(dx, dy)
			wV := math.Exp(-(r * r) / (vt.rad * vt.rad)) * rAmp
			th := math.Atan2(dy, dx)
			sAng := th + vt.spin
			vx += math.Cos(sAng) * wV * 1.85
			vy += math.Sin(sAng) * wV * 1.85
		}

		curl := ne.Curl2DAnalytical(ux*1.15+1.1, uy*1.15-0.8, 2)
		vx += 0.25 * curl.X
		vy += 0.25 * curl.Y
		return math.Atan2(vy, vx)
	}

	const trackNodes = 25
	traceLongTrack := func(x0, y0, stepPx, bend float64) []render.Point {
		pts := make([]render.Point, trackNodes)
		cx, cy := x0, y0
		pts[0] = render.Pt(cx, cy)
		for s := 1; s < trackNodes; s++ {
			t := float64(s) / float64(trackNodes-1)
			ang := evalAlpineKnifeAngle(cx, cy) + bend*(t-0.5)
			cx += math.Cos(ang) * stepPx
			cy += math.Sin(ang) * stepPx
			pts[s] = render.Pt(cx, cy)
		}
		return pts
	}

	// =========================================================================
	// 3. LAYER 1: 1,400 WIDE DARK-AND-MIDTONE UNDERPAINTING KNIFE BLOCK-INS
	// =========================================================================
	for i := 0; i < 1400; i++ {
		x0 := (rng.Float64()*1.18 - 0.09) * fw
		y0 := (rng.Float64()*1.18 - 0.09) * fh
		ux, uy := common.Clamp01(x0/fw), common.Clamp01(y0/fh)

		stepPx := (4.8 + 3.8*rng.Float64()) * scale
		bend := (rng.Float64() - 0.5) * 0.18
		track := traceLongTrack(x0, y0, stepPx, bend)
		tau0 := rng.Float64()

		nShade := 0.5 + 0.5*ne.FBM2D(ux*2.4+1.7, uy*2.4-1.2, 2, 2.0, 0.5)
		hue := math.Mod(0.68*uy+0.18*ux+0.18*nShade+10.0, 1.0)
		col := render.LerpOklab(oilGrad.SampleOklab(hue), deepVoid, 0.50)
		hw := (3.4 + 2.8*rng.Float64()) * scale

		tau := math.Mod(tau0+phase, 1.0)
		env := math.Sin(tau * math.Pi)
		pts := extractSlidingWindow(track, tau)
		if p := buildChiselSubRibbon(pts, 0, hw*(0.45+0.55*env), 0.35, 0, 0, 8); p != nil {
			rc.RasterizePath(p, col, 0.72*env)
		}
	}

	// =========================================================================
	// 4. LAYER 2: UNIDIRECTIONAL ROTATING 4-SUB-LAYER PALETTE-KNIFE STROKES
	// =========================================================================
	type knifeJob struct {
		pts        []render.Point
		halfWidth  float64
		chiselSkew float64
		colBase    color.RGBA
		colMarble  color.RGBA
		colBead    color.RGBA
		alphaScale float64
		tier       int
		sortOrder  float64
		seedIdx    int
	}

	baseTracks := iac.slabs / 2
	if baseTracks < 950 {
		baseTracks = 1380
	}
	if baseTracks > 1600 {
		baseTracks = 1520
	}
	jobs := make([]knifeJob, 0, baseTracks*2)

	for i := 0; i < baseTracks; i++ {
		fIdx := float64(i) / float64(baseTracks)
		bx := (rng.Float64()*1.14 - 0.07) * fw
		by := (rng.Float64()*1.14 - 0.07) * fh

		tier := 0
		if fIdx > 0.50 {
			tier = 1
		}
		if fIdx > 0.78 {
			tier = 2
		}

		sizeScale := 1.12 - 0.32*float64(tier)
		stepPx := (4.5 + 4.2*rng.Float64()) * sizeScale * scale
		hw := (3.6 + 3.4*rng.Float64()) * sizeScale * scale
		bend := (rng.Float64() - 0.5) * 0.22
		track := traceLongTrack(bx, by, stepPx, bend)

		tau0 := rng.Float64()
		skew := 0.32 + 0.25*(rng.Float64()-0.5)

		midPt := track[trackNodes/2]
		uxM, uyM := common.Clamp01(midPt.X/fw), common.Clamp01(midPt.Y/fh)
		yC, _ := evalCrestY(uxM)
		w1 := ne.FBM2D(uxM*2.4+1.1, uyM*2.4-0.9, 2, 2.0, 0.5)

		// Stratified Qianli Jiangshan color mapping:
		// Sky (uyM < yC): Gold / Tangerine / Crimson
		// Alpine Ridge Crest (uyM near yC): Sunlit Gold & Cinnabar
		// Mountain Body & River Rapids (uyM > yC): Azurite Cobalt, Glacier Turquoise & Malachite Emerald!
		var hue float64
		dSun := math.Hypot(uxM-0.72, uyM-0.22)
		if uyM < yC {
			hue = math.Mod(dSun*0.75+0.12*w1+10.0, 1.0) * 0.38
		} else {
			relDepth := (uyM - yC) / (1.0 - yC + 1e-4)
			foldWave := 0.08 * math.Sin(uxM*math.Pi*nFolds*2.0)
			hue = math.Mod(0.46+relDepth*0.48+foldWave+0.12*w1+10.0, 1.0)
		}

		colBase := oilGrad.SampleOklab(hue)
		colMarble := oilGrad.SampleOklab(math.Mod(hue+0.14, 1.0))

		// Extra golden rim lighting right along the mountain crest!
		crestGlow := math.Exp(-math.Pow((uyM-yC)*12.0, 2.0))
		if tier == 0 {
			colBase = render.LerpOklab(colBase, navyUnder, 0.26)
		} else if tier == 2 {
			colBase = render.LerpOklab(colBase, whiteGold, 0.22+0.28*crestGlow)
		}
		colBead := render.LerpOklab(colBase, whiteGold, 0.65)

		for twin := 0; twin < 2; twin++ {
			tau := math.Mod(tau0+phase+float64(twin)*0.5, 1.0)
			env := common.Smoothstep(0.0, 0.22, tau) * common.Smoothstep(1.0, 0.78, tau)
			if env < 0.08 {
				continue
			}
			pts := extractSlidingWindow(track, tau)
			jobs = append(jobs, knifeJob{
				pts:        pts,
				halfWidth:  hw * (0.55 + 0.45*env),
				chiselSkew: skew,
				colBase:    colBase,
				colMarble:  colMarble,
				colBead:    colBead,
				alphaScale: env,
				tier:       tier,
				sortOrder:  float64(tier)*10.0 + uyM*2.5 + 0.05*tau,
				seedIdx:    i*2 + twin,
			})
		}
	}

	sort.Slice(jobs, func(i, j int) bool {
		return jobs[i].sortOrder < jobs[j].sortOrder
	})

	for _, jb := range jobs {
		hw := jb.halfWidth
		aScale := jb.alphaScale
		idx := jb.seedIdx

		if pSh := buildChiselSubRibbon(jb.pts, 0, hw*1.04, jb.chiselSkew, 1.25*scale, 1.55*scale, 9); pSh != nil {
			rc.RasterizePath(pSh, deepVoid, 0.52*aScale)
		}
		if pMain := buildChiselSubRibbon(jb.pts, 0, hw*0.92, jb.chiselSkew, 0, 0, 8); pMain != nil {
			rc.RasterizePath(pMain, jb.colBase, 0.94*aScale)
		}
		subOffsets := [3]float64{-0.56 * hw, 0.04 * hw, 0.56 * hw}
		subWidths := [3]float64{0.34 * hw, 0.38 * hw, 0.32 * hw}
		subLens := [3]int{9, 8 + (idx % 2), 7 + ((idx + 1) % 3)}
		for s := 0; s < 3; s++ {
			sCol := jb.colBase
			if s == 1 {
				sCol = jb.colMarble
			} else if s == 2 {
				sCol = render.LerpOklab(jb.colBase, jb.colMarble, 0.55)
			}
			if pSub := buildChiselSubRibbon(jb.pts, subOffsets[s], subWidths[s], jb.chiselSkew, 0, 0, subLens[s]); pSub != nil {
				rc.RasterizePath(pSub, sCol, 0.92*aScale)
			}
		}
		if jb.tier >= 1 {
			if pBead := buildChiselSubRibbon(jb.pts, -0.78*hw, math.Max(0.55*scale, hw*0.18), jb.chiselSkew, -0.3*scale, -0.3*scale, 9); pBead != nil {
				rc.RasterizePath(pBead, jb.colBead, 0.78*aScale)
			}
		}
	}

	c.MergeRenderCanvas(rc)
}
