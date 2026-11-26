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

type constructivistLoom struct {
	tracks   int
	subBands int
	arcScale float64
}

// NewConstructivistLoom returns a ConstructivistLoom generator that synthesizes
// a Generative Constructivist Arc-and-Beam Flow Tapestry (构成主义圆弧轨道与对角长梁穿插浮雕):
// interlocking 45-degree diagonal silk-and-lacquer beams that bend into precision
// 90-degree and 180-degree circular fillet tracks around recessed quarter-circle and
// concentric drum plates, rendered with 2x2-supersampled shadow-box drop shadows,
// 3-band inlaid brocade stripes, and 24K gold bevel rims.
func NewConstructivistLoom(tracks, subBands int, arcScale float64) *constructivistLoom {
	if tracks <= 0 {
		tracks = 14
	}
	if subBands <= 0 {
		subBands = 5
	}
	if arcScale <= 0 {
		arcScale = 1.0
	}
	return &constructivistLoom{
		tracks:   common.ConstrainInt(tracks, 8, 24),
		subBands: common.ConstrainInt(subBands, 3, 9),
		arcScale: common.Constrain(arcScale, 0.6, 1.6),
	}
}

// Generative renders the static ConstructivistLoom composition.
func (cl *constructivistLoom) Generative(c *generativeart.Canva) {
	cl.GenerativeFrame(c, 0, 1, 0.0)
}

// sdfStadiumTrack computes the signed distance to a rounded stadium / U-bend track
// connecting (x0, y0) to (x1, y1) with bend radius rad, plus the normalized cross-track
// coordinate v in [-1, +1] and along-track arc coordinate s.
func evalRoundedBendTrack(ux, uy, cx, cy, armAngle, bendSweep, armLen, rad, halfThick float64) (inside bool, v, s, distEdge float64) {
	// Transform (ux, uy) into local bend frame centered at (cx, cy) rotated by armAngle
	dx, dy := ux-cx, uy-cy
	cosA, sinA := math.Cos(armAngle), math.Sin(armAngle)
	lx := dx*cosA + dy*sinA
	ly := -dx*sinA + dy*cosA

	// U-bend / J-track geometry:
	// For lx <= 0: two parallel straight arms at ly = +rad and ly = -rad extending to lx = -armLen
	// For lx > 0: a 180-degree circular turn of radius rad centered at (0, 0)!
	var dCenterline, signedCross float64
	if lx > 0 {
		r := math.Hypot(lx, ly)
		signedCross = r - rad
		dCenterline = math.Abs(signedCross)
		th := math.Atan2(ly, lx) // [-pi/2, +pi/2]
		s = armLen + (th+0.5*math.Pi)*rad
	} else {
		if lx < -armLen {
			return false, 0, 0, 0
		}
		if ly >= 0 {
			signedCross = ly - rad
			s = -lx
		} else {
			signedCross = -rad - ly
			s = armLen + math.Pi*rad + (-lx)
		}
		dCenterline = math.Abs(signedCross)
	}
	_ = bendSweep
	if dCenterline > halfThick {
		return false, 0, 0, 0
	}
	v = signedCross / halfThick
	distEdge = halfThick - dCenterline
	return true, v, s, distEdge
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping ConstructivistLoom animation.
func (cl *constructivistLoom) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	phi := 2.0 * math.Pi * phase

	seed := c.Seed()
	if seed == 0 {
		seed = 20263501
	}
	ne := common.NewNoiseEngine(seed)

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. MODERNIST CONSTRUCTIVIST BAUHAUS & LACQUER PALETTE
	// =========================================================================
	loomGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Dunhuang,
		color.RGBA{R: 218, G: 48, B: 38, A: 255},  // 0.00: Constructivist Cinnabar-Vermilion
		color.RGBA{R: 246, G: 188, B: 46, A: 255}, // 0.18: Weimar Mustard-Amber Gold
		color.RGBA{R: 244, G: 234, B: 210, A: 255}, // 0.34: Warm Archival Parchment Ivory
		color.RGBA{R: 32, G: 152, B: 148, A: 255}, // 0.52: Dessau Industrial Teal
		color.RGBA{R: 22, G: 74, B: 146, A: 255},  // 0.70: Kandinsky Ultramarine Cobalt
		color.RGBA{R: 28, G: 32, B: 44, A: 255},   // 0.86: Architectural Gunmetal Slate
		color.RGBA{R: 218, G: 48, B: 38, A: 255},
	)

	goldRim := color.RGBA{R: 252, G: 224, B: 138, A: 255}
	obsidianBg := color.RGBA{R: 12, G: 16, B: 26, A: 255}
	slateBg := color.RGBA{R: 22, G: 30, B: 48, A: 255}
	ivory := loomGrad.SampleOklab(0.34)
	vermilion := loomGrad.SampleOklab(0.02)
	amberGold := loomGrad.SampleOklab(0.18)
	dessauTeal := loomGrad.SampleOklab(0.52)
	cobalt := loomGrad.SampleOklab(0.70)

	sb := render.NewSupersampledShadowBoxGBuffer(w, h)
	gw, gh := sb.GW, sb.GH

	// =========================================================================
	// 2. DEFINE INTERLOCKING U-BEND STADIUM TRACKS & CONCENTRIC DRUM PLATES
	// =========================================================================
	// 8 Monumental Constructivist U-Bend & J-Bend Multi-Lane Ribbon Tracks
	// that sweep in at ±45° and ±135°, wrap around circular drum hubs, and weave
	// over and under each other in 3D shadow-box depth!
	type trackSpec struct {
		cx, cy    float64
		ang       float64
		rad       float64
		halfThick float64
		zBase     float64
		dir       float64
		hueBase   float64
		id        int
	}

	aScale := cl.arcScale
	tracks := [8]trackSpec{
		{0.34, 0.36, -0.785, 0.19 * aScale, 0.068, 7.0, +1.0, 0.02, 20},  // Upper-Left +45° Vermilion/Gold U-Bend
		{0.66, 0.64, +2.356, 0.19 * aScale, 0.068, 9.5, -1.0, 0.52, 30},  // Lower-Right -135° Teal/Cobalt U-Bend
		{0.66, 0.34, +0.785, 0.17 * aScale, 0.062, 12.0, +1.0, 0.18, 40}, // Upper-Right -45° Gold/Ivory U-Bend
		{0.34, 0.66, -2.356, 0.17 * aScale, 0.062, 14.5, -1.0, 0.70, 50}, // Lower-Left +135° Cobalt/Vermilion U-Bend
		{0.50, 0.50, -0.785, 0.26 * aScale, 0.054, 17.0, +1.0, 0.34, 60}, // Central Grand Diagonal Loop A
		{0.50, 0.50, +2.356, 0.26 * aScale, 0.054, 19.5, -1.0, 0.08, 70}, // Central Grand Diagonal Loop B
		{0.26, 0.50, 0.000, 0.13 * aScale, 0.048, 22.0, +1.0, 0.56, 80},  // Left Horizontal Cantilever Loop
		{0.74, 0.50, math.Pi, 0.13 * aScale, 0.048, 24.5, -1.0, 0.22, 90}, // Right Horizontal Cantilever Loop
	}

	nSubBands := float64(cl.subBands)
	if nSubBands < 3 {
		nSubBands = 5
	}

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
				for gx := 0; gx < gw; gx++ {
					ux := (float64(gx) * 0.5) / fw
					grain := ne.Perlin2D(float64(gx)*0.35, float64(gy)*0.35) * 0.020

					// 1) Constructivist Modular Diagonal Grid & Recessed Corner Sector Plates (z = 0.5 .. 4.5)
					dxC, dyC := ux-0.50, uy-0.50
					dDiag := (dxC + dyC) * 0.7071
					bgCol := render.LerpOklab(obsidianBg, slateBg, common.Smoothstep(-0.45, 0.45, dDiag))

					// Modular 45-degree constructivist drafting grid lines
					u45 := (dxC + dyC) * 0.7071 * 16.0
					v45 := (dxC - dyC) * 0.7071 * 16.0
					gridDist := math.Min(math.Abs(u45-math.Round(u45)), math.Abs(v45-math.Round(v45))) * fw / 16.0
					if gridDist < 0.75 {
						bgCol = render.LerpOklab(bgCol, ivory, 0.16)
					}
					sb.DepositPaperCutLayer(gx, gy, 1, 0.5, 50.0, bgCol, goldRim, 0, 0, 0, grain)

					// 4 Recessed Drum Hubs at the 4 Track Centers: (0.34,0.36), (0.66,0.64), (0.66,0.34), (0.34,0.66)
					hubs := [4]struct {
						cx, cy float64
						colA   color.RGBA
						colB   color.RGBA
					}{
						{0.34, 0.36, amberGold, vermilion},
						{0.66, 0.64, dessauTeal, cobalt},
						{0.66, 0.34, ivory, amberGold},
						{0.34, 0.66, cobalt, dessauTeal},
					}
					for hIdx, hb := range hubs {
						rH := math.Hypot(ux-hb.cx, uy-hb.cy)
						if rH <= 0.125 {
							ringIdx := int(math.Floor((rH / 0.125) * 3.0))
							if ringIdx > 2 {
								ringIdx = 2
							}
							rOuter := float64(3-ringIdx) * (0.125 / 3.0)
							dPx := (rOuter - rH) * fw
							hCol := hb.colA
							if ringIdx == 1 {
								hCol = hb.colB
							} else if ringIdx == 2 {
								hCol = ivory
							}
							sb.DepositPaperCutLayer(gx, gy, 5+hIdx*3+ringIdx, 2.5+float64(ringIdx)*1.2, dPx, hCol, goldRim, 0.80, 0.10, 1.35, grain)
						}
					}

					// 2) Evaluate the 8 Interlocking Multi-Lane U-Bend Constructivist Ribbon Tracks!
					for tIdx := range tracks {
						tr := &tracks[tIdx]
						// Gentle harmonic breathing of the track bend center over the 360-degree GIF loop (0 at phi=0!)
						shift := 0.018 * (math.Sin(phi*tr.dir+float64(tIdx)*0.9) - math.Sin(float64(tIdx)*0.9))
						cxT := tr.cx + shift*math.Cos(tr.ang)
						cyT := tr.cy + shift*math.Sin(tr.ang)

						inside, v, sArc, _ := evalRoundedBendTrack(ux, uy, cxT, cyT, tr.ang, math.Pi, 0.55, tr.rad, tr.halfThick)
						if !inside {
							continue
						}

						// Subdivide each wide Constructivist track (v in [-1, +1]) into nSubBands parallel inlaid lanes!
						uBand := (v + 1.0) * 0.5 * nSubBands // [0 .. nSubBands]
						kSub := common.ConstrainInt(int(math.Floor(uBand)), 0, int(nSubBands)-1)
						fSub := uBand - float64(kSub) // [0, 1) within sub-lane kSub

						subWidthPx := (2.0 * tr.halfThick / nSubBands) * fw
						distSubEdgePx := math.Min(fSub, 1.0-fSub) * subWidthPx

						// Travelling Constructivist color blocks & metric ticks along the arc coordinate sArc!
						sMoving := sArc*8.5 - tr.dir*(phi/(2.0*math.Pi))*2.0
						segBlock := int(math.Floor(sMoving + 100.0))

						hue := math.Mod(tr.hueBase+float64(kSub)*0.16+float64(segBlock%3)*0.12, 1.0)
						laneCol := loomGrad.SampleOklab(hue)
						if kSub == int(nSubBands)/2 && segBlock%2 == 0 {
							laneCol = ivory // Crisp Bauhaus ivory center stripe!
						}

						// Longitudinal silk/lacquer striation along fSub + metric cross-joints at integer sMoving!
						fArc := sMoving - math.Floor(sMoving)
						jointDistPx := math.Min(fArc, 1.0-fArc) * (fw / 8.5)
						effEdgePx := math.Min(distSubEdgePx, jointDistPx)

						// Middle lane rises slightly higher in 3D relief than outer lanes
						laneLift := 0.8 * (1.0 - math.Abs(v))
						zSurf := tr.zBase + laneLift

						sb.DepositPaperCutLayer(
							gx, gy,
							tr.id*100+kSub*10+(segBlock%8),
							zSurf, effEdgePx,
							laneCol, goldRim,
							0.78, 0.11, 1.30, grain,
						)
					}
				}
			}
		}(gy0, gy1)
	}
	wg.Wait()

	sb.ResolveShadowBoxToCanvas(rc, -0.62, -0.78, 14, 0.62, 0.52, 0.50, 0.50, 0.10)
	c.MergeRenderCanvas(rc)
}
