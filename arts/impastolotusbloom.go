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

type impastoLotusBloom struct {
	slabs      int
	petals     int
	spiralCurl float64
}

// NewImpastoLotusBloom returns an ImpastoLotusBloom generator that synthesizes
// a full-bleed 4-sub-layer flat-chisel & palette-knife oil impasto painting of a
// Spiraling Golden Lotus, Emerald Calyx & Peacock Halo
// (四层平头刮刀与分簇厚涂：螺旋盛放宝相金莲、翡翠花萼与孔雀流光漩涡):
// vector-antialiased 4-sub-layer chisel strokes (3D drop shadow, flat chisel body,
// 3 staggered marbled sub-ribbons, and a raised leading-edge paint bead) that
// sculpt a blooming 10-petal lotus mandala surrounded by 4 corner satellite vortices.
func NewImpastoLotusBloom(slabs, petals int, spiralCurl float64) *impastoLotusBloom {
	if slabs <= 0 {
		slabs = 2500
	}
	if petals <= 0 {
		petals = 10
	}
	if spiralCurl <= 0 {
		spiralCurl = 1.35
	}
	return &impastoLotusBloom{
		slabs:      common.ConstrainInt(slabs, 1200, 6000),
		petals:     common.ConstrainInt(petals, 6, 18),
		spiralCurl: common.Constrain(spiralCurl, 0.5, 2.5),
	}
}

// Generative renders the static ImpastoLotusBloom composition.
func (ilb *impastoLotusBloom) Generative(c *generativeart.Canva) {
	ilb.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping ImpastoLotusBloom animation.
func (ilb *impastoLotusBloom) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	minDim := math.Min(fw, fh)
	scale := minDim / 600.0

	seed := c.Seed()
	if seed == 0 {
		seed = 20263604
	}
	rng := rand.New(rand.NewSource(seed))
	ne := common.NewNoiseEngine(seed)

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. CURATED LOTUS & PEACOCK IMPASTO OIL PALETTE (SUPPORTS -palette OVERRIDE)
	// =========================================================================
	deepVoid := color.RGBA{R: 7, G: 10, B: 22, A: 255}
	navyUnder := color.RGBA{R: 16, G: 30, B: 66, A: 255}
	crimsonUnder := color.RGBA{R: 92, G: 18, B: 48, A: 255}
	emeraldUnder := color.RGBA{R: 12, G: 68, B: 64, A: 255}

	oilGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Dunhuang,
		color.RGBA{R: 254, G: 214, B: 62, A: 255},  // 0.00: Imperial Sunburst Gold
		color.RGBA{R: 246, G: 118, B: 48, A: 255},  // 0.16: Fiery Coral Tangerine
		color.RGBA{R: 218, G: 38, B: 66, A: 255},   // 0.32: Lotus Ruby Carmine
		color.RGBA{R: 156, G: 36, B: 114, A: 255},  // 0.48: Royal Amethyst Magenta
		color.RGBA{R: 24, G: 78, B: 158, A: 255},   // 0.64: Ultramarine Sapphire
		color.RGBA{R: 18, G: 156, B: 168, A: 255},  // 0.80: Kingfisher Peacock Teal
		color.RGBA{R: 52, G: 184, B: 122, A: 255},  // 0.92: Viridian Jade Calyx
		color.RGBA{R: 254, G: 214, B: 62, A: 255},  // 1.00: Wrap
	)
	whiteGold := color.RGBA{R: 255, G: 249, B: 220, A: 255}

	nPetals := float64(ilb.petals)
	sCurl := ilb.spiralCurl

	// 1. Rich Textured Oil Underpainting Ground
	for py := 0; py < h; py++ {
		uy := float64(py) / fh
		for px := 0; px < w; px++ {
			ux := float64(px) / fw
			rC := math.Hypot(ux-0.50, uy-0.50)
			nVal := 0.5 + 0.5*ne.Perlin2D(ux*2.4+0.9, uy*2.4-1.1)
			base := render.LerpOklab(deepVoid, navyUnder, nVal*0.82)
			base = render.LerpOklab(base, crimsonUnder, common.Smoothstep(0.36, 0.04, rC)*0.65)
			base = render.LerpOklab(base, emeraldUnder, common.Smoothstep(0.22, 0.48, rC)*common.Smoothstep(0.72, 0.42, rC)*0.58)
			rL, gL, bL, _ := render.ColorToLinearRGB(base)
			rc.SetPixelLinear(px, py, rL, gL, bL, 1.0)
		}
	}

	// =========================================================================
	// 2. C-INFINITY 5-PETAL LOTUS VORTEX RING & GOLDEN STAMEN CORE FLOW FIELD
	// Central clockwise golden core (spin = +1.46) surrounded by 5 counter-rotating
	// petal vortices (spin = -1.45) at radius 0.32 -> smooth, sweeping lotus petals
	// with zero discontinuities and zero high-frequency zig-zags!
	// =========================================================================
	type lotusVortex struct {
		cx, cy float64
		rad    float64
		spin   float64
		weight float64
	}
	vortices := make([]lotusVortex, 0, 6)
	// Central Golden Stamen Vortex (spin = +1.98 rad = 113.5° inward logarithmic spiral!)
	vortices = append(vortices, lotusVortex{0.50, 0.50, 0.28, +1.98, 2.05})
	// 5 Surrounding Lotus Corolla Petal Vortices (spin = -1.96 rad inward counter-spiral!)
	nLobes := 5
	for k := 0; k < nLobes; k++ {
		ang := float64(k)*2.0*math.Pi/float64(nLobes) - math.Pi*0.5
		vx := 0.50 + 0.33*math.Cos(ang)
		vy := 0.50 + 0.33*math.Sin(ang)
		vortices = append(vortices, lotusVortex{vx, vy, 0.26, -1.96, 1.72})
	}

	evalLotusKnifeAngle := func(px, py float64) float64 {
		ux, uy := px/fw, py/fh
		dx, dy := ux-0.50, uy-0.50
		r := math.Hypot(dx, dy)
		th := math.Atan2(dy, dx)

		// Gentle background outer halo swirl
		vx := math.Cos(th-1.42) * 0.45
		vy := math.Sin(th-1.42) * 0.45

		for _, vt := range vortices {
			vdx, vdy := ux-vt.cx, uy-vt.cy
			vr := math.Hypot(vdx, vdy)
			wV := math.Exp(-(vr * vr) / (vt.rad * vt.rad)) * sCurl * vt.weight
			vth := math.Atan2(vdy, vdx)
			sAng := vth + vt.spin
			vx += math.Cos(sAng) * wV
			vy += math.Sin(sAng) * wV
		}

		curl := ne.Curl2DAnalytical(ux*1.15+0.7, uy*1.15-0.6, 2)
		vx += 0.22 * curl.X * common.Smoothstep(0.08, 0.25, r)
		vy += 0.22 * curl.Y * common.Smoothstep(0.08, 0.25, r)
		return math.Atan2(vy, vx)
	}

	const trackNodes = 25
	traceLongTrack := func(x0, y0, stepPx, bend float64) []render.Point {
		pts := make([]render.Point, trackNodes)
		cx, cy := x0, y0
		pts[0] = render.Pt(cx, cy)
		for s := 1; s < trackNodes; s++ {
			t := float64(s) / float64(trackNodes-1)
			ang := evalLotusKnifeAngle(cx, cy) + bend*(t-0.5)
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
		rC := math.Hypot(ux-0.50, uy-0.50)
		thC := math.Atan2(uy-0.50, ux-0.50)

		stepPx := (4.6 + 3.6*rng.Float64()) * scale
		bend := (rng.Float64() - 0.5) * 0.18
		track := traceLongTrack(x0, y0, stepPx, bend)
		tau0 := rng.Float64()

		petalWave := 0.08 * math.Cos(nPetals*thC)
		hue := math.Mod(rC*1.35+petalWave+10.0, 1.0)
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

	baseTracks := ilb.slabs / 2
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
		// Concentrate 12% of strokes near the central golden stamen & 5 petal cores so no dark holes appear
		if i%8 == 0 {
			vPick := vortices[(i/8)%len(vortices)]
			radPick := (0.015 + 0.16*rng.Float64()) * minDim
			angPick := rng.Float64() * 2.0 * math.Pi
			bx = vPick.cx*fw + math.Cos(angPick)*radPick
			by = vPick.cy*fh + math.Sin(angPick)*radPick
		}

		tier := 0
		if fIdx > 0.50 {
			tier = 1
		}
		if fIdx > 0.78 {
			tier = 2
		}

		sizeScale := 1.10 - 0.30*float64(tier)
		stepPx := (4.3 + 4.0*rng.Float64()) * sizeScale * scale
		hw := (3.5 + 3.3*rng.Float64()) * sizeScale * scale
		bend := (rng.Float64() - 0.5) * 0.22
		track := traceLongTrack(bx, by, stepPx, bend)

		tau0 := rng.Float64()
		skew := 0.32 + 0.25*(rng.Float64()-0.5)

		midPt := track[trackNodes/2]
		uxM, uyM := common.Clamp01(midPt.X/fw), common.Clamp01(midPt.Y/fh)
		rM := math.Hypot(uxM-0.50, uyM-0.50)
		thM := math.Atan2(uyM-0.50, uxM-0.50)
		w1 := ne.FBM2D(uxM*2.4+1.1, uyM*2.4-0.9, 2, 2.0, 0.5)

		// Radial + petal-harmonic color progression:
		// Center (rM~0) = Sunburst Gold/Tangerine -> Mid Petals = Ruby/Magenta -> Calyx/Outer = Peacock/Emerald/Cobalt
		petalHarmonic := 0.075 * math.Cos(nPetals*thM+rM*6.0)
		hue := math.Mod(rM*1.42+petalHarmonic+0.12*w1+(rng.Float64()-0.5)*0.06+10.0, 1.0)
		colBase := oilGrad.SampleOklab(hue)
		colMarble := oilGrad.SampleOklab(math.Mod(hue+0.11, 1.0))

		inten := common.Clamp01(0.35 + 0.65*math.Cos(nPetals*thM)*0.5 + 0.35*(1.0-rM))
		if tier == 0 {
			colBase = render.LerpOklab(colBase, navyUnder, 0.25)
		} else if tier == 2 {
			colBase = render.LerpOklab(colBase, whiteGold, 0.28*inten)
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
				sortOrder:  float64(tier)*10.0 + (1.0-rM)*2.5 + 0.05*tau,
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
