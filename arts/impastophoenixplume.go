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

type impastoPhoenixPlume struct {
	slabs     int
	plumeArcs int
	wingSpan  float64
}

// NewImpastoPhoenixPlume returns an ImpastoPhoenixPlume generator that synthesizes
// a full-bleed 4-sub-layer flat-chisel & palette-knife oil impasto painting of
// Rising Phoenix Twin-Wing Dipole Vortices & Peacock Tail Ocelli
// (四层平头刮刀与分簇厚涂：浴火凤羽双翼偶极涡旋、流金中轴与孔雀眼斑尾翎):
// vector-antialiased 4-sub-layer chisel strokes driven by a central S-curve
// ascending spine, two counter-rotating fiery golden-crimson wing vortices, and
// two lower turquoise-emerald tail ocelli whirlpools.
func NewImpastoPhoenixPlume(slabs, plumeArcs int, wingSpan float64) *impastoPhoenixPlume {
	if slabs <= 0 {
		slabs = 2500
	}
	if plumeArcs <= 0 {
		plumeArcs = 8
	}
	if wingSpan <= 0 {
		wingSpan = 1.35
	}
	return &impastoPhoenixPlume{
		slabs:     common.ConstrainInt(slabs, 1200, 6000),
		plumeArcs: common.ConstrainInt(plumeArcs, 4, 16),
		wingSpan:  common.Constrain(wingSpan, 0.6, 2.2),
	}
}

// Generative renders the static ImpastoPhoenixPlume composition.
func (ipp *impastoPhoenixPlume) Generative(c *generativeart.Canva) {
	ipp.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping ImpastoPhoenixPlume animation.
func (ipp *impastoPhoenixPlume) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	minDim := math.Min(fw, fh)
	scale := minDim / 600.0

	seed := c.Seed()
	if seed == 0 {
		seed = 20263606
	}
	rng := rand.New(rand.NewSource(seed))
	ne := common.NewNoiseEngine(seed)

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. CURATED PHOENIX GOLD, VERMILION & PEACOCK OCELLI OIL PALETTE
	// =========================================================================
	deepVoid := color.RGBA{R: 8, G: 9, B: 22, A: 255}
	navyUnder := color.RGBA{R: 18, G: 26, B: 68, A: 255}
	rubyUnder := color.RGBA{R: 96, G: 18, B: 46, A: 255}
	tealUnder := color.RGBA{R: 14, G: 68, B: 78, A: 255}

	oilGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Dunhuang,
		color.RGBA{R: 255, G: 214, B: 58, A: 255},  // 0.00: Phoenix Crest Sunburst Gold
		color.RGBA{R: 248, G: 112, B: 42, A: 255},  // 0.16: Blazing Amber-Tangerine
		color.RGBA{R: 222, G: 36, B: 58, A: 255},   // 0.34: Vermilion Flame Red
		color.RGBA{R: 158, G: 32, B: 108, A: 255},  // 0.50: Imperial Magenta Plum
		color.RGBA{R: 24, G: 76, B: 156, A: 255},   // 0.66: Royal Sapphire Plume
		color.RGBA{R: 18, G: 154, B: 168, A: 255},  // 0.82: Peacock Ocelli Turquoise
		color.RGBA{R: 48, G: 184, B: 122, A: 255},  // 0.92: Iridescent Emerald Tail
		color.RGBA{R: 255, G: 214, B: 58, A: 255},  // 1.00: Wrap
	)
	whiteGold := color.RGBA{R: 255, G: 249, B: 220, A: 255}

	wSpan := ipp.wingSpan

	// 1. Rich Textured Oil Underpainting Ground
	for py := 0; py < h; py++ {
		uy := float64(py) / fh
		for px := 0; px < w; px++ {
			ux := float64(px) / fw
			nVal := 0.5 + 0.5*ne.Perlin2D(ux*2.3+1.2, uy*2.3-0.9)
			base := render.LerpOklab(deepVoid, navyUnder, nVal*0.84)
			base = render.LerpOklab(base, rubyUnder, common.Smoothstep(0.65, 0.12, uy)*0.58)
			base = render.LerpOklab(base, tealUnder, common.Smoothstep(0.45, 0.94, uy)*0.54)
			rL, gL, bL, _ := render.ColorToLinearRGB(base)
			rc.SetPixelLinear(px, py, rL, gL, bL, 1.0)
		}
	}

	// =========================================================================
	// 2. TWIN-WING DIPOLE VORTICES, ASCENDING SPINE & TAIL OCELLI FLOW FIELD
	// =========================================================================
	vortices := [4]struct {
		cx, cy float64
		rad    float64
		spin   float64
	}{
		{0.24, 0.35, 0.34, -1.35}, // Left Phoenix Wing Vortex (1.35 * 1.48 = 1.998 rad inward spiral!)
		{0.76, 0.35, 0.34, +1.35}, // Right Phoenix Wing Vortex
		{0.30, 0.77, 0.30, +1.34}, // Lower-Left Tail Ocellus Whirlpool
		{0.70, 0.77, 0.30, -1.34}, // Lower-Right Tail Ocellus Whirlpool
	}

	evalPhoenixKnifeAngle := func(px, py float64) float64 {
		ux, uy := px/fw, py/fh

		// Central ascending S-curve Phoenix Spine jet around ux = 0.50 + 0.10*sin(uy*pi*1.8)
		spineX := 0.50 + 0.10*math.Sin(uy*math.Pi*1.8)
		dSpine := math.Abs(ux - spineX)
		wSpine := math.Exp(-(dSpine * dSpine) / (0.18 * 0.18))
		// Ascending tangent along the sinuous spine (dy < 0 = upward!)
		dxSpine := 0.10 * (math.Pi * 1.8) * math.Cos(uy*math.Pi*1.8)
		vx := -dxSpine * wSpine * 1.35
		vy := -1.0 * wSpine * 1.35

		for _, vt := range vortices {
			dx, dy := ux-vt.cx, uy-vt.cy
			r := math.Hypot(dx, dy)
			wV := math.Exp(-(r * r) / (vt.rad * vt.rad)) * wSpan
			th := math.Atan2(dy, dx)
			sAng := th + vt.spin*1.46
			vx += math.Cos(sAng) * wV * 1.85
			vy += math.Sin(sAng) * wV * 1.85
		}

		curl := ne.Curl2DAnalytical(ux*1.18+0.8, uy*1.18-1.1, 2)
		vx += 0.24 * curl.X
		vy += 0.24 * curl.Y
		return math.Atan2(vy, vx)
	}

	const trackNodes = 25
	traceLongTrack := func(x0, y0, stepPx, bend float64) []render.Point {
		pts := make([]render.Point, trackNodes)
		cx, cy := x0, y0
		pts[0] = render.Pt(cx, cy)
		for s := 1; s < trackNodes; s++ {
			t := float64(s) / float64(trackNodes-1)
			ang := evalPhoenixKnifeAngle(cx, cy) + bend*(t-0.5)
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

		dCenter := math.Abs(ux - 0.50)
		hue := math.Mod(0.55*uy+0.45*dCenter+10.0, 1.0)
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

	baseTracks := ipp.slabs / 2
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
		w1 := ne.FBM2D(uxM*2.4+1.1, uyM*2.4-0.9, 2, 2.0, 0.5)

		// Phoenix chromatic anatomy:
		// Central spine & upper wings: Sunburst Gold -> Tangerine -> Vermilion Flame
		// Outer wingtips & lower tail ocelli: Magenta -> Sapphire -> Peacock Turquoise & Emerald!
		dSpine := math.Abs(uxM - (0.50 + 0.10*math.Sin(uyM*math.Pi*1.8)))
		hue := math.Mod(0.58*uyM+0.62*dSpine+0.16*w1+(rng.Float64()-0.5)*0.06+10.0, 1.0)
		colBase := oilGrad.SampleOklab(hue)
		colMarble := oilGrad.SampleOklab(math.Mod(hue+0.12, 1.0))

		inten := common.Clamp01(1.0 - dSpine*1.2)
		if tier == 0 {
			colBase = render.LerpOklab(colBase, navyUnder, 0.26)
		} else if tier == 2 {
			colBase = render.LerpOklab(colBase, whiteGold, 0.24+0.20*inten)
		}
		colBead := render.LerpOklab(colBase, whiteGold, 0.64)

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
				sortOrder:  float64(tier)*10.0 + (1.0-uyM)*2.2 + 0.05*tau,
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
