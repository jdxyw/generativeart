package arts

import (
	"image/color"
	"math"
	"math/rand"
	"sort"

	"github.com/jdxyw/generativeart"
	"github.com/jdxyw/generativeart/common"
	"github.com/jdxyw/generativeart/render"
	"github.com/tdewolff/canvas"
)

type paletteKnifeImpasto struct {
	slabs     int
	canvasTex float64
	knifeCurl float64
}

// NewPaletteKnifeImpasto returns a PaletteKnifeImpasto generator that synthesizes
// a full-bleed multi-layered flat-chisel & palette-knife oil impasto painting
// (四层平头刮刀与分簇厚涂三涡旋星夜油画): vector-antialiased angled chisel & palette-knife
// strokes that continuously orbit and swirl around three coupled vortices via
// periodic conveyor-belt streamline advection, where every stroke is built from
// 4 physical sub-layers (3D drop shadow, flat chisel body, staggered marbled
// sub-ribbons, and a raised leading-edge paint bead).
func NewPaletteKnifeImpasto(slabs int, canvasTex, knifeCurl float64) *paletteKnifeImpasto {
	if slabs <= 0 {
		slabs = 2400
	}
	if canvasTex <= 0 {
		canvasTex = 1.0
	}
	if knifeCurl <= 0 {
		knifeCurl = 1.35
	}
	return &paletteKnifeImpasto{
		slabs:     common.ConstrainInt(slabs, 1200, 6000),
		canvasTex: common.Constrain(canvasTex, 0.3, 2.0),
		knifeCurl: common.Constrain(knifeCurl, 0.5, 2.5),
	}
}

// buildChiselSubRibbon constructs an angled flat-chisel / palette-knife sub-ribbon path
// along pts[0:maxIdx] with lateral offset latOff, half-width hw, and angled chisel bevel skew.
func buildChiselSubRibbon(pts []render.Point, latOff, hw, chiselSkew, dxOff, dyOff float64, maxIdx int) *canvas.Path {
	if maxIdx < 2 || maxIdx > len(pts) {
		maxIdx = len(pts)
	}
	if maxIdx < 2 || hw <= 0.1 {
		return nil
	}
	p := &canvas.Path{}
	var rightX, rightY [16]float64

	invN := 1.0 / float64(maxIdx-1)
	for i := 0; i < maxIdx; i++ {
		var tx, ty float64
		if i == 0 {
			tx = pts[1].X - pts[0].X
			ty = pts[1].Y - pts[0].Y
		} else if i == maxIdx-1 {
			tx = pts[maxIdx-1].X - pts[maxIdx-2].X
			ty = pts[maxIdx-1].Y - pts[maxIdx-2].Y
		} else {
			tx = pts[i+1].X - pts[i-1].X
			ty = pts[i+1].Y - pts[i-1].Y
		}
		l := math.Hypot(tx, ty)
		var nx, ny float64
		if l > 1e-9 {
			tx, ty = tx/l, ty/l
			nx, ny = -ty, tx
		} else {
			tx, ty = 1, 0
			nx, ny = 0, 1
		}

		t := float64(i) * invN
		env := 1.0
		if t < 0.10 {
			env = 0.78 + 0.22*(t/0.10)
		} else if t > 0.88 {
			env = 1.0 - 0.28*((t-0.88)/0.12)
		}
		w := hw * env

		skewL, skewR := 0.0, 0.0
		if i == 0 || i == maxIdx-1 {
			skewL = chiselSkew * w
			skewR = -chiselSkew * w
		}

		cx := pts[i].X + nx*latOff + dxOff
		cy := pts[i].Y + ny*latOff + dyOff

		lx := cx + nx*w + tx*skewL
		ly := cy + ny*w + ty*skewL
		rx := cx - nx*w + tx*skewR
		ry := cy - ny*w + ty*skewR

		if i == 0 {
			p.MoveTo(lx, ly)
		} else {
			p.LineTo(lx, ly)
		}
		rightX[i] = rx
		rightY[i] = ry
	}
	for i := maxIdx - 1; i >= 0; i-- {
		p.LineTo(rightX[i], rightY[i])
	}
	p.Close()
	return p
}

// extractSlidingWindow extracts a 9-point sub-trajectory from a 25-point streamline track
// at normalized conveyor position tau in [0, 1), interpolating sub-segment endpoints smoothly
// so the stroke glides continuously along the curved vortex track!
func extractSlidingWindow(track []render.Point, tau float64) []render.Point {
	const winPts = 9
	maxStart := float64(len(track) - winPts)
	pos := common.Clamp01(tau) * maxStart
	idx0 := int(math.Floor(pos))
	if idx0 > len(track)-winPts-1 {
		idx0 = len(track) - winPts - 1
	}
	if idx0 < 0 {
		idx0 = 0
	}
	frac := pos - float64(idx0)

	out := make([]render.Point, winPts)
	for k := 0; k < winPts; k++ {
		pA := track[idx0+k]
		pB := track[idx0+k+1]
		out[k] = pA.Lerp(pB, frac)
	}
	return out
}

// Generative renders the static PaletteKnifeImpasto composition.
func (pki *paletteKnifeImpasto) Generative(c *generativeart.Canva) {
	pki.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping PaletteKnifeImpasto animation.
func (pki *paletteKnifeImpasto) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	minDim := math.Min(fw, fh)
	scale := minDim / 600.0

	seed := c.Seed()
	if seed == 0 {
		seed = 20263401
	}
	rng := rand.New(rand.NewSource(seed))
	ne := common.NewNoiseEngine(seed)

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. CURATED IMPASTO OIL PALETTE (SUPPORTS -palette OVERRIDE)
	// =========================================================================
	deepVoid := color.RGBA{R: 8, G: 10, B: 22, A: 255}
	navyUnder := color.RGBA{R: 18, G: 28, B: 68, A: 255}
	burgundyUnder := color.RGBA{R: 88, G: 22, B: 56, A: 255}
	tealUnder := color.RGBA{R: 16, G: 68, B: 82, A: 255}

	oilGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Dunhuang,
		color.RGBA{R: 22, G: 68, B: 148, A: 255},  // 0.00: Ultramarine Cobalt
		color.RGBA{R: 20, G: 148, B: 166, A: 255}, // 0.16: Kingfisher Turquoise
		color.RGBA{R: 48, G: 178, B: 126, A: 255}, // 0.32: Viridian Emerald
		color.RGBA{R: 252, G: 208, B: 58, A: 255}, // 0.48: Cadmium Sunburst Gold
		color.RGBA{R: 244, G: 114, B: 46, A: 255}, // 0.64: Fiery Tangerine Ochre
		color.RGBA{R: 214, G: 40, B: 58, A: 255},  // 0.80: Vermilion Cinnabar Red
		color.RGBA{R: 142, G: 28, B: 96, A: 255},  // 0.92: Alizarin Rose-Plum
		color.RGBA{R: 22, G: 68, B: 148, A: 255},
	)
	whiteGold := color.RGBA{R: 255, G: 248, B: 218, A: 255}

	kCurl := pki.knifeCurl

	// 1. Rich Textured Oil Underpainting Ground
	for py := 0; py < h; py++ {
		uy := float64(py) / fh
		for px := 0; px < w; px++ {
			ux := float64(px) / fw
			nVal := 0.5 + 0.5*ne.Perlin2D(ux*2.2+1.3, uy*2.2-0.8)
			base := render.LerpOklab(deepVoid, navyUnder, nVal*0.85)
			base = render.LerpOklab(base, burgundyUnder, common.Smoothstep(0.55, 0.05, uy)*0.55)
			base = render.LerpOklab(base, tealUnder, common.Smoothstep(0.45, 0.95, uy)*0.48)
			rL, gL, bL, _ := render.ColorToLinearRGB(base)
			rc.SetPixelLinear(px, py, rL, gL, bL, 1.0)
		}
	}

	// =========================================================================
	// 2. SWIRLING MULTI-VORTEX & S-CASCADE OIL FLOW FIELD
	// =========================================================================
	// Notice the tangent angle is nearly pure tangential (1.50 rad ≈ 86 deg from radial)
	// so streamlines form tight, dramatic rotating whirlpools around all 3 vortices!
	vortices := [3]struct {
		cx, cy float64
		rad    float64
		spin   float64
	}{
		{0.30, 0.34, 0.35, +1.35},
		{0.70, 0.66, 0.37, -1.35},
		{0.72, 0.26, 0.27, +1.10},
	}

	evalKnifeAngle := func(px, py float64) float64 {
		ux, uy := px/fw, py/fh
		curl := ne.Curl2DAnalytical(ux*1.15+1.4, uy*1.15-0.9, 3)
		vx := 0.40*curl.X + 0.24*math.Cos((ux-uy)*math.Pi*1.5)
		vy := 0.40*curl.Y + 0.24*math.Sin((ux+uy)*math.Pi*1.5)

		for _, vt := range vortices {
			dx, dy := ux-vt.cx, uy-vt.cy
			r := math.Hypot(dx, dy)
			wV := math.Exp(-(r * r) / (vt.rad * vt.rad)) * kCurl
			th := math.Atan2(dy, dx)
			sAng := th + vt.spin*1.48 // Strong orbital rotation around each vortex eye!
			vx += math.Cos(sAng) * wV * 1.75
			vy += math.Sin(sAng) * wV * 1.75
		}
		return math.Atan2(vy, vx)
	}

	// Trace a long 25-node curved streamline track (length = 3.0x stroke length) so the
	// 9-node stroke window can slide unidirectionally forward along the curved vortex orbit!
	const trackNodes = 25
	traceLongTrack := func(x0, y0, stepPx, bend float64) []render.Point {
		pts := make([]render.Point, trackNodes)
		cx, cy := x0, y0
		pts[0] = render.Pt(cx, cy)
		for s := 1; s < trackNodes; s++ {
			t := float64(s) / float64(trackNodes-1)
			ang := evalKnifeAngle(cx, cy) + bend*(t-0.5)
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
		hue := math.Mod(0.42*ux+0.42*(1.0-uy)+0.25*nShade+10.0, 1.0)
		col := render.LerpOklab(oilGrad.SampleOklab(hue), deepVoid, 0.50)
		hw := (3.4 + 2.8*rng.Float64()) * scale

		// Unidirectional conveyor-belt window sliding along the vortex track!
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

	baseTracks := pki.slabs / 2
	if baseTracks < 900 {
		baseTracks = 1350
	}
	if baseTracks > 1600 {
		baseTracks = 1500
	}
	jobs := make([]knifeJob, 0, baseTracks*2)

	for i := 0; i < baseTracks; i++ {
		fIdx := float64(i) / float64(baseTracks)
		bx := (rng.Float64()*1.14 - 0.07) * fw
		by := (rng.Float64()*1.14 - 0.07) * fh
		ux, uy := common.Clamp01(bx/fw), common.Clamp01(by/fh)

		w1 := ne.FBM2D(ux*2.2+1.1, uy*2.2-0.9, 2, 2.0, 0.5)
		swirlWave := 0.5 + 0.5*math.Sin((ux*2.4-uy*1.8)*math.Pi*2.2+2.2*w1)
		inten := common.Clamp01(0.28 + 0.72*swirlWave)

		tier := 0
		if fIdx > 0.52 {
			tier = 1
		}
		if fIdx > 0.80 {
			tier = 2
		}

		sizeScale := 1.12 - 0.32*float64(tier)
		stepPx := (4.5 + 4.2*rng.Float64()) * sizeScale * scale
		hw := (3.6 + 3.4*rng.Float64()) * sizeScale * scale
		bend := (rng.Float64() - 0.5) * 0.22
		track := traceLongTrack(bx, by, stepPx, bend)

		tau0 := rng.Float64()
		skew := 0.32 + 0.25*(rng.Float64()-0.5)

		// Evaluate color from the track midpoint so color stays locked to the track!
		midPt := track[trackNodes/2]
		uxM, uyM := common.Clamp01(midPt.X/fw), common.Clamp01(midPt.Y/fh)
		hue := math.Mod(0.46*uxM+0.44*(1.0-uyM)+0.22*w1+(rng.Float64()-0.5)*0.08+10.0, 1.0)
		colBase := oilGrad.SampleOklab(hue)
		colMarble := oilGrad.SampleOklab(math.Mod(hue+0.12, 1.0))

		if tier == 0 {
			colBase = render.LerpOklab(colBase, navyUnder, 0.26)
		} else if tier == 2 {
			colBase = render.LerpOklab(colBase, whiteGold, 0.26*inten)
		}
		colBead := render.LerpOklab(colBase, whiteGold, 0.62)

		// Emit 2 phase-staggered conveyor twins (tauA = tau0 + phase, tauB = tau0 + phase + 0.5)
		// along the same curved vortex track! As tauA glides forward and fades at the end of
		// the track (tau -> 1), tauB is at full strength in the middle of the track (tau = 0.5),
		// creating 100% continuous, unidirectional vortex rotation with ZERO loop seam!
		for twin := 0; twin < 2; twin++ {
			tau := math.Mod(tau0+phase+float64(twin)*0.5, 1.0)
			// Smooth bell envelope: 0 at track ends (tau=0,1), 1 across the middle (tau in [0.18, 0.82])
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
				sortOrder:  float64(tier)*10.0 + inten*2.0 + 0.3*uyM + 0.05*tau,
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

		// 1) 3D Drop Shadow
		if pSh := buildChiselSubRibbon(jb.pts, 0, hw*1.04, jb.chiselSkew, 1.25*scale, 1.55*scale, 9); pSh != nil {
			rc.RasterizePath(pSh, deepVoid, 0.52*aScale)
		}

		// 2) Main Flat-Chisel Body
		if pMain := buildChiselSubRibbon(jb.pts, 0, hw*0.92, jb.chiselSkew, 0, 0, 8); pMain != nil {
			rc.RasterizePath(pMain, jb.colBase, 0.94*aScale)
		}

		// 3) 3 Staggered Marbled Sub-Ribbons across the flat blade width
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

		// 4) Raised 3D Paint-Squeeze Highlight Bead along the sunlit upper/leading edge
		if jb.tier >= 1 {
			if pBead := buildChiselSubRibbon(jb.pts, -0.78*hw, math.Max(0.55*scale, hw*0.18), jb.chiselSkew, -0.3*scale, -0.3*scale, 9); pBead != nil {
				rc.RasterizePath(pBead, jb.colBead, 0.78*aScale)
			}
		}
	}

	c.MergeRenderCanvas(rc)
}
