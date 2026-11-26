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

type constructivistEclipse struct {
	discs      int
	faultLines int
	shearAmp   float64
}

// NewConstructivistEclipse returns a ConstructivistEclipse generator that synthesizes
// a Generative Constructivist Tectonic-Sliced Eclipse & Secant Plane Relief
// (构成主义断层错位偏心圆与斜切几何浮雕): 7 eccentric multi-ring discs sliced by
// 5 diagonal tectonic fault planes that shear and displace the disc halves tangentially
// across the cut lines, with rotating parallel micro-ribs, 24K gold bevel rims,
// and deep 2x2-supersampled shadow-box cast shadows.
func NewConstructivistEclipse(discs, faultLines int, shearAmp float64) *constructivistEclipse {
	if discs <= 0 {
		discs = 7
	}
	if faultLines <= 0 {
		faultLines = 5
	}
	if shearAmp <= 0 {
		shearAmp = 1.0
	}
	return &constructivistEclipse{
		discs:      common.ConstrainInt(discs, 4, 12),
		faultLines: common.ConstrainInt(faultLines, 3, 8),
		shearAmp:   common.Constrain(shearAmp, 0.4, 1.8),
	}
}

// Generative renders the static ConstructivistEclipse composition.
func (ce *constructivistEclipse) Generative(c *generativeart.Canva) {
	ce.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping ConstructivistEclipse animation.
func (ce *constructivistEclipse) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	phi := 2.0 * math.Pi * phase

	seed := c.Seed()
	if seed == 0 {
		seed = 20263502
	}
	ne := common.NewNoiseEngine(seed)

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. CONSTRUCTIVIST ECLIPSE PALETTE (VERMILION, GOLD, IVORY, TEAL, COBALT, OBSIDIAN)
	// =========================================================================
	ecGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Dunhuang,
		color.RGBA{R: 222, G: 46, B: 38, A: 255},  // 0.00: Solar Eclipse Vermilion
		color.RGBA{R: 248, G: 192, B: 48, A: 255}, // 0.18: Corona Amber-Gold
		color.RGBA{R: 246, G: 238, B: 216, A: 255}, // 0.34: Suprematist Alabaster Ivory
		color.RGBA{R: 34, G: 158, B: 154, A: 255}, // 0.52: Kingfisher Oxidized Teal
		color.RGBA{R: 22, G: 72, B: 148, A: 255},  // 0.70: Nocturne Cobalt Blue
		color.RGBA{R: 24, G: 26, B: 38, A: 255},   // 0.86: Obsidian Charcoal
		color.RGBA{R: 222, G: 46, B: 38, A: 255},
	)

	goldRim := color.RGBA{R: 252, G: 224, B: 138, A: 255}
	ivory := ecGrad.SampleOklab(0.34)

	// 5 Diagonal Tectonic Secant Fault Lines across the canvas:
	// Each fault line m splits the plane into two half-planes and shears coordinates
	// tangentially along the fault line by ±shearOffset!
	faults := [5]struct {
		ang      float64
		nx, ny   float64
		tx, ty   float64
		offset   float64
		shearAmt float64
		phaseOff float64
	}{
		{-0.58, -math.Sin(-0.58), math.Cos(-0.58), math.Cos(-0.58), math.Sin(-0.58), 0.02, 0.042, 0.0},
		{+0.72, -math.Sin(0.72), math.Cos(0.72), math.Cos(0.72), math.Sin(0.72), -0.06, -0.036, 1.1},
		{-0.22, -math.Sin(-0.22), math.Cos(-0.22), math.Cos(-0.22), math.Sin(-0.22), 0.18, 0.032, 2.3},
		{+1.18, -math.Sin(1.18), math.Cos(1.18), math.Cos(1.18), math.Sin(1.18), -0.14, 0.030, 0.7},
		{-0.95, -math.Sin(-0.95), math.Cos(-0.95), math.Cos(-0.95), math.Sin(-0.95), 0.12, -0.028, 1.9},
	}

	// 7 Eccentric Multi-Ring Constructivist Discs (which get sliced & sheared by the fault lines!)
	discs := [7]struct {
		cx, cy  float64
		maxR    float64
		rings   int
		zBase   float64
		hueBase float64
		eccX    float64
	}{
		{0.50, 0.50, 0.42, 5, 6.0, 0.02, 0.022},  // 0: Monumental Central Eclipse Disc
		{0.28, 0.32, 0.24, 4, 11.0, 0.52, -0.018}, // 1: Upper-Left Teal/Cobalt Satellite Disc
		{0.74, 0.68, 0.25, 4, 13.5, 0.18, 0.018},  // 2: Lower-Right Gold/Vermilion Satellite Disc
		{0.70, 0.26, 0.19, 3, 16.0, 0.70, -0.014}, // 3: Upper-Right Cobalt/Ivory Disc
		{0.26, 0.72, 0.20, 3, 18.5, 0.34, 0.015},  // 4: Lower-Left Ivory/Red Disc
		{0.46, 0.46, 0.18, 4, 21.0, 0.84, -0.016}, // 5: Foreground Offset Inner Eclipse Core
		{0.56, 0.56, 0.11, 3, 24.0, 0.12, 0.010},  // 6: Apex Solar Cabochon Disc
	}

	sAmp := ce.shearAmp
	sb := render.NewSupersampledShadowBoxGBuffer(w, h)
	gw, gh := sb.GW, sb.GH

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

					// 1) Evaluate Tectonic Fault Half-Plane Parity & Cumulative Tangential Shear!
					dxC, dyC := ux-0.50, uy-0.50
					faultBits := 0
					parity := 0
					minFaultDistPx := 1e9
					var shearX, shearY float64

					for m, fl := range faults {
						signedD := dxC*fl.nx + dyC*fl.ny - fl.offset
						dPx := math.Abs(signedD) * fw
						if dPx < minFaultDistPx {
							minFaultDistPx = dPx
						}
						// Animated reciprocating tectonic shear along each fault plane (non-zero at phi=0 for crisp offset!)
						animShear := fl.shearAmt * sAmp * math.Cos(phi+fl.phaseOff)
						if signedD >= 0 {
							faultBits |= 1 << m
							parity ^= 1
							shearX += 0.5 * animShear * fl.tx
							shearY += 0.5 * animShear * fl.ty
						} else {
							shearX -= 0.5 * animShear * fl.tx
							shearY -= 0.5 * animShear * fl.ty
						}
					}

					// Sheared coordinates (uxS, uyS) create the iconic Constructivist split-and-slid disc geometry!
					uxS := ux + shearX
					uyS := uy + shearY

					// 2) Background Tectonic Facet Plate (z = 1.0 + fault elevation step!)
					bgHue := math.Mod(float64(faultBits)*0.19+0.58, 1.0)
					bgCol := render.LerpOklab(ecGrad.SampleOklab(bgHue), color.RGBA{R: 12, G: 16, B: 28, A: 255}, 0.55)
					if parity == 1 {
						bgCol = render.LerpOklab(bgCol, ivory, 0.14)
					}
					// Rotate internal micro-rib angle by 45 degrees whenever parity flips across a fault line!
					ribAngle := 0.45 + float64(parity)*0.785
					uRib := (uxS*math.Cos(ribAngle) + uyS*math.Sin(ribAngle)) * fw
					ribWave := math.Sin(uRib * 0.65)
					if ribWave > 0 {
						bgCol = render.LerpOklab(bgCol, ivory, ribWave*0.07)
					}
					zBg := 1.5 + float64(faultBits%5)*0.65
					sb.DepositPaperCutLayer(gx, gy, 10+faultBits, zBg, minFaultDistPx, bgCol, goldRim, 0, 0, 1.35, grain)

					// 3) Evaluate the 7 Fault-Sheared Eccentric Multi-Ring Eclipse Discs!
					for dIdx, dc := range discs {
						// Each concentric ring k inside disc dIdx has a slight eccentric offset (eccX * k)
						// like an astronomical eclipse / astrolabe!
						for k := 0; k < dc.rings; k++ {
							fk := float64(k) / float64(dc.rings)
							rRingMax := dc.maxR * (1.0 - 0.78*fk)
							ringCX := dc.cx + float64(k)*dc.eccX*math.Cos(phi+float64(dIdx))
							ringCY := dc.cy + float64(k)*dc.eccX*math.Sin(phi+float64(dIdx))

							r := math.Hypot(uxS-ringCX, uyS-ringCY)
							if r > rRingMax {
								continue
							}

							dCirclePx := (rRingMax - r) * fw
							effEdgePx := math.Min(dCirclePx, minFaultDistPx)

							// Color alternates harmoniously across ring index k AND across fault parity!
							hue := math.Mod(dc.hueBase+float64(k)*0.21+float64(parity)*0.16, 1.0)
							dCol := ecGrad.SampleOklab(hue)
							if (k+parity)%4 == 2 {
								dCol = ivory
							}

							// Directional constructivist hatching inside the sliced disc sector
							if ribWave > 0 {
								dCol = render.LerpOklab(dCol, ivory, ribWave*0.09)
							} else {
								dCol = render.LerpOklab(dCol, color.RGBA{R: 10, G: 12, B: 24, A: 255}, -ribWave*0.08)
							}

							// Elevation steps up with ring k AND steps by +1.1 across fault parity so every
							// fault line casts a crisp 3D shadow across the sliced disc!
							zSurf := dc.zBase + float64(k)*1.4 + float64(parity)*1.1 + float64(faultBits%3)*0.35

							sb.DepositPaperCutLayer(
								gx, gy,
								100+dIdx*50+k*8+(faultBits%8),
								zSurf, effEdgePx,
								dCol, goldRim,
								0, 0, 1.40, grain,
							)
						}
					}
				}
			}
		}(gy0, gy1)
	}
	wg.Wait()

	sb.ResolveShadowBoxToCanvas(rc, -0.62, -0.78, 14, 0.62, 0.52, 0.48, 0.48, 0.10)
	c.MergeRenderCanvas(rc)
}
