package arts

import (
	"image/color"
	"math"
	"math/rand"
	"runtime"
	"sync"

	"github.com/jdxyw/generativeart"
	"github.com/jdxyw/generativeart/common"
	"github.com/jdxyw/generativeart/render"
)

type constructivistOrigami struct {
	subdivDepth int
	louvers     int
	tiltAngle   float64
}

// NewConstructivistOrigami returns a ConstructivistOrigami generator that synthesizes
// a Generative Constructivist Tilted Golden-Ratio Modular Relief
// (构成主义黄金分割斜切模数网格与内嵌几何浮雕): a -18° tilted golden-ratio subdivision
// of 24 architectural bays where each bay houses a 3D recessed Constructivist kinetic
// module (quarter-circle stepped turbines, brise-soleil diagonal louver fins, eccentric
// bullseyes, or stepped chevron staircases), rendered with 2x2-supersampled shadow-box
// drop shadows and 24K gold bevel rims.
func NewConstructivistOrigami(subdivDepth, louvers int, tiltAngle float64) *constructivistOrigami {
	if subdivDepth <= 0 {
		subdivDepth = 5
	}
	if louvers <= 0 {
		louvers = 6
	}
	if tiltAngle <= 0 {
		tiltAngle = 1.0
	}
	return &constructivistOrigami{
		subdivDepth: common.ConstrainInt(subdivDepth, 3, 7),
		louvers:     common.ConstrainInt(louvers, 4, 12),
		tiltAngle:   common.Constrain(tiltAngle, 0.4, 1.8),
	}
}

// Generative renders the static ConstructivistOrigami composition.
func (co *constructivistOrigami) Generative(c *generativeart.Canva) {
	co.GenerativeFrame(c, 0, 1, 0.0)
}

type modBay struct {
	u0, v0, u1, v1 float64
	moduleType     int // 0 = Quarter-Circle Turbine, 1 = Diagonal Louver Fins, 2 = Eccentric Bullseye + Bar, 3 = Stepped Chevrons
	cornerIdx      int
	hueBase        float64
	dir            float64
	id             int
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping ConstructivistOrigami animation.
func (co *constructivistOrigami) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	phi := 2.0 * math.Pi * phase

	seed := c.Seed()
	if seed == 0 {
		seed = 20263503
	}
	rng := rand.New(rand.NewSource(seed))
	ne := common.NewNoiseEngine(seed)

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. CONSTRUCTIVIST ARCHITECTURAL PALETTE (VERMILION, GOLD, IVORY, TEAL, COBALT, SLATE)
	// =========================================================================
	modGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Dunhuang,
		color.RGBA{R: 218, G: 46, B: 38, A: 255},  // 0.00: Constructivist Vermilion Red
		color.RGBA{R: 246, G: 188, B: 46, A: 255}, // 0.18: Weimar Chrome-Amber Gold
		color.RGBA{R: 244, G: 234, B: 210, A: 255}, // 0.34: Warm Vellum Ivory
		color.RGBA{R: 34, G: 154, B: 148, A: 255}, // 0.52: Dessau Verdigris Teal
		color.RGBA{R: 22, G: 76, B: 148, A: 255},  // 0.70: Blueprint Cobalt Sapphire
		color.RGBA{R: 24, G: 28, B: 40, A: 255},   // 0.86: Architectural Gunmetal Obsidian
		color.RGBA{R: 218, G: 46, B: 38, A: 255},
	)
	goldRim := color.RGBA{R: 252, G: 224, B: 138, A: 255}
	ivory := modGrad.SampleOklab(0.34)
	obsidian := modGrad.SampleOklab(0.86)

	// =========================================================================
	// 2. RECURSIVE GOLDEN-RATIO SUBDIVISION IN TILTED (-18°) CONSTRUCTIVIST FRAME
	// =========================================================================
	var bays []modBay
	var subdivide func(u0, v0, u1, v1 float64, depth int)
	subdivide = func(u0, v0, u1, v1 float64, depth int) {
		du, dv := u1-u0, v1-v0
		if depth <= 0 || (du < 0.24 && dv < 0.24) {
			id := len(bays) + 1
			bays = append(bays, modBay{
				u0: u0, v0: v0, u1: u1, v1: v1,
				moduleType: (id + rng.Intn(4)) % 4,
				cornerIdx:  rng.Intn(4),
				hueBase:    math.Mod(float64(id)*common.GoldenRatioConjugate+0.08*rng.Float64(), 1.0),
				dir:        1.0 - 2.0*float64(id%2),
				id:         id,
			})
			return
		}
		// Split along the longer dimension near the Golden Ratio (0.382 or 0.618)
		splitRatio := 0.382
		if rng.Float64() < 0.5 {
			splitRatio = 0.618
		}
		if du >= dv {
			uMid := u0 + du*splitRatio
			subdivide(u0, v0, uMid, v1, depth-1)
			subdivide(uMid, v0, u1, v1, depth-1)
		} else {
			vMid := v0 + dv*splitRatio
			subdivide(u0, v0, u1, vMid, depth-1)
			subdivide(u0, vMid, u1, v1, depth-1)
		}
	}
	// Cover [-0.75, +0.75]^2 in rotated coordinates so the entire [0,1]^2 canvas is 100% covered!
	subdivide(-0.76, -0.76, +0.76, +0.76, co.subdivDepth)

	// Rotate canvas by -18 degrees (-0.314 rad) for classic dynamic Constructivist diagonal tension
	rotAng := -0.314 * co.tiltAngle
	cosR, sinR := math.Cos(rotAng), math.Sin(rotAng)

	sb := render.NewSupersampledShadowBoxGBuffer(w, h)
	gw, gh := sb.GW, sb.GH
	nLouvers := float64(co.louvers)

	workers := runtime.NumCPU()
	if workers < 1 {
		workers = 1
	}

	var wg sync.WaitGroup
	for wk := 0; wk < workers; wk++ {
		gy0 := (wk * gh) / workers
		gy1 := ((wk + 1) * gh) / workers
		wg.Add(1)
		go func(r0, r1 int) {
			defer wg.Done()
			for gy := r0; gy < r1; gy++ {
				uy := (float64(gy) * 0.5) / fh
				dy := uy - 0.50
				for gx := 0; gx < gw; gx++ {
					ux := (float64(gx) * 0.5) / fw
					dx := ux - 0.50
					grain := ne.Perlin2D(float64(gx)*0.35, float64(gy)*0.35) * 0.020

					// Rotated modular grid coordinates (uRot, vRot)
					uRot := dx*cosR + dy*sinR
					vRot := -dx*sinR + dy*cosR

					// Find enclosing golden-ratio bay
					var bay *modBay
					for i := range bays {
						b := &bays[i]
						if uRot >= b.u0 && uRot <= b.u1 && vRot >= b.v0 && vRot <= b.v1 {
							bay = b
							break
						}
					}
					if bay == nil {
						bay = &bays[0]
					}

					bw := math.Max(1e-4, bay.u1-bay.u0)
					bh := math.Max(1e-4, bay.v1-bay.v0)
					// Normalized coordinates (bu, bv) in [0, 1]^2 inside this bay
					bu := (uRot - bay.u0) / bw
					bv := (vRot - bay.v0) / bh

					// Exact pixel distance to the outer frame wall of this bay
					dFrameNorm := math.Min(math.Min(uRot-bay.u0, bay.u1-uRot), math.Min(vRot-bay.v0, bay.v1-vRot))
					dFramePx := dFrameNorm * fw

					// 1) Raised 3D Architectural Frame Divider Wall around every bay (dFramePx < 4.2px)
					frameWallPx := 3.8
					if dFramePx < frameWallPx {
						wallCol := ivory
						if bay.id%3 == 0 {
							wallCol = obsidian
						}
						sb.DepositPaperCutLayer(gx, gy, 900, 22.0, dFramePx, wallCol, goldRim, 0, 0, 1.35, grain)
						continue
					}

					// Inside the recessed bay interior: evaluate the bay's 3D Constructivist Kinetic Module!
					inwardFramePx := dFramePx - frameWallPx
					baseCol := modGrad.SampleOklab(bay.hueBase)
					secCol := modGrad.SampleOklab(math.Mod(bay.hueBase+0.22, 1.0))
					terCol := modGrad.SampleOklab(math.Mod(bay.hueBase+0.48, 1.0))

					// Base floor of the recessed bay (z = 4.0)
					sb.DepositPaperCutLayer(gx, gy, bay.id*100, 4.0, inwardFramePx, render.LerpOklab(baseCol, obsidian, 0.55), goldRim, 0.70, 0.08, 0, grain)

					switch bay.moduleType {
					case 0:
						// MODULE A: 4-Tier Stepped Quarter-Circle Constructivist Turbine expanding from a corner!
						cxCorner, cyCorner := 0.0, 0.0
						if bay.cornerIdx == 1 {
							cxCorner = 1.0
						} else if bay.cornerIdx == 2 {
							cyCorner = 1.0
						} else if bay.cornerIdx == 3 {
							cxCorner, cyCorner = 1.0, 1.0
						}
						rNorm := math.Hypot((bu-cxCorner)*bw, (bv-cyCorner)*bh) / math.Max(bw, bh)
						// Animated radial breathing of the turbine steps over the 2*pi loop!
						rShift := 0.06 * (math.Sin(phi*bay.dir+float64(bay.id)) - math.Sin(float64(bay.id)))
						qStep := (rNorm + rShift) * 4.2
						kStep := int(math.Floor(qStep))
						if kStep >= 0 && kStep < 4 {
							fStep := qStep - float64(kStep)
							dStepPx := (1.0 - fStep) * (math.Max(bw, bh) / 4.2) * fw
							effPx := math.Min(dStepPx, inwardFramePx)
							tCol := baseCol
							if kStep == 1 {
								tCol = secCol
							} else if kStep == 2 {
								tCol = ivory
							} else if kStep == 3 {
								tCol = terCol
							}
							sb.DepositPaperCutLayer(gx, gy, bay.id*100+10+kStep, 16.0-float64(kStep)*2.6, effPx, tCol, goldRim, 0.80, 0.10, 1.30, grain)
						}

					case 1:
						// MODULE B: 3D Angled Brise-Soleil Diagonal Louver Fins + Glowing Backing Disc!
						rDisc := math.Hypot((bu-0.5)*bw, (bv-0.5)*bh) / (0.38 * math.Min(bw, bh))
						if rDisc <= 1.0 {
							dDiscPx := (1.0 - rDisc) * 0.38 * math.Min(bw, bh) * fw
							sb.DepositPaperCutLayer(gx, gy, bay.id*100+20, 8.5, math.Min(dDiscPx, inwardFramePx), secCol, goldRim, 0.75, 0.09, 1.30, grain)
						}
						// Parallel diagonal louver fins sliding smoothly over the 2*pi loop!
						diagCoord := (bu + bv)*0.5*nLouvers - bay.dir*(phi/(2.0*math.Pi))
						kFin := int(math.Floor(diagCoord + 20.0))
						fFin := diagCoord + 20.0 - float64(kFin)
						if fFin < 0.48 {
							dFinPx := math.Min(fFin, 0.48-fFin) * (math.Min(bw, bh) / nLouvers) * fw * 1.4
							finCol := baseCol
							if kFin%2 == 1 {
								finCol = ivory
							}
							sb.DepositPaperCutLayer(gx, gy, bay.id*100+30+(kFin%8), 15.5, math.Min(dFinPx, inwardFramePx), finCol, goldRim, 0.85, 0.10, 1.25, grain)
						}

					case 2:
						// MODULE C: Recessed 3-Tier Eccentric Constructivist Bullseye + Cantilevered Cross-Beam!
						minDimBay := math.Min(bw, bh)
						orbX := 0.5 + 0.08*math.Cos(phi*bay.dir+float64(bay.id))
						orbY := 0.5 + 0.08*math.Sin(phi*bay.dir+float64(bay.id))
						rBull := math.Hypot((bu-orbX)*bw, (bv-orbY)*bh) / (0.42 * minDimBay)
						if rBull <= 1.0 {
							ringIdx := common.ConstrainInt(int(math.Floor(rBull*3.0)), 0, 2)
							rOuter := float64(ringIdx+1) / 3.0
							dRingPx := (rOuter - rBull) * 0.42 * minDimBay * fw
							bCol := baseCol
							if ringIdx == 1 {
								bCol = ivory
							} else if ringIdx == 0 {
								bCol = secCol
							}
							sb.DepositPaperCutLayer(gx, gy, bay.id*100+40+ringIdx, 9.0+float64(2-ringIdx)*2.5, math.Min(dRingPx, inwardFramePx), bCol, goldRim, 0.80, 0.10, 1.35, grain)
						}
						// Cantilevered diagonal bar piercing across the bullseye at z = 17.5!
						dBar := math.Abs((bu-0.5)*0.7071 - (bv-0.5)*0.7071)
						if dBar <= 0.11 {
							dBarPx := (0.11 - dBar) * minDimBay * fw
							sb.DepositPaperCutLayer(gx, gy, bay.id*100+50, 17.5, math.Min(dBarPx, inwardFramePx), terCol, goldRim, 0.80, 0.09, 1.30, grain)
						}

					default:
						// MODULE D: 4-Tier Stepped Constructivist Chevron Staircase!
						chevCoord := (math.Abs(bu-0.5)*1.2 + bv*0.8)*3.8 - bay.dir*0.18*(math.Sin(phi)-0.0)
						kChev := common.ConstrainInt(int(math.Floor(chevCoord)), 0, 4)
						fChev := chevCoord - float64(kChev)
						dChevPx := math.Min(fChev, 1.0-fChev) * (math.Min(bw, bh) / 3.8) * fw
						cCol := baseCol
						if kChev%2 == 1 {
							cCol = secCol
						}
						if kChev == 2 {
							cCol = ivory
						}
						sb.DepositPaperCutLayer(gx, gy, bay.id*100+60+kChev, 8.0+float64(kChev)*2.4, math.Min(dChevPx, inwardFramePx), cCol, goldRim, 0.80, 0.10, 1.30, grain)
					}
				}
			}
		}(gy0, gy1)
	}
	wg.Wait()

	sb.ResolveShadowBoxToCanvas(rc, -0.62, -0.78, 14, 0.62, 0.52, 0.50, 0.50, 0.10)
	c.MergeRenderCanvas(rc)
}
