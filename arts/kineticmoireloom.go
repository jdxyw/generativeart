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

type kineticMoireLoom struct {
	louvers   int
	shapes    int
	phaseShift float64
}

// NewKineticMoireLoom returns a KineticMoireLoom generator that synthesizes
// a Carlos Cruz-Diez, Jesús Rafael Soto & Victor Vasarely inspired Op-Kinetic
// Chromatic Louver & Phase-Interference Abstract Relief
// (欧普与动力抽象艺术：三维棱镜百叶色散、波浪相位干涉与悬停几何体):
// 54 continuous sinusoidal-warped 3D dual-bevel prismatic louver fins span the
// canvas. As the fins traverse a central concentric 3-ring Vasarely Vega sphere
// and two flanking counter-tilted Constructivist diamond/chevron wings, each fin
// undergoes a lateral phase jump, a 3D elevation step, a crisp beveled boundary
// termination, and a complementary Oklab bevel-color inversion.
func NewKineticMoireLoom(louvers, shapes int, phaseShift float64) *kineticMoireLoom {
	if louvers <= 0 {
		louvers = 54
	}
	if shapes <= 0 {
		shapes = 5
	}
	if phaseShift <= 0 {
		phaseShift = 1.0
	}
	return &kineticMoireLoom{
		louvers:    common.ConstrainInt(louvers, 28, 96),
		shapes:     common.ConstrainInt(shapes, 3, 9),
		phaseShift: common.Constrain(phaseShift, 0.5, 1.8),
	}
}

// Generative renders the static KineticMoireLoom composition.
func (kml *kineticMoireLoom) Generative(c *generativeart.Canva) {
	kml.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping KineticMoireLoom animation.
func (kml *kineticMoireLoom) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	minDim := math.Min(fw, fh)
	p := phase - math.Floor(phase)
	phi := 2.0 * math.Pi * p

	seed := c.Seed()
	if seed == 0 {
		seed = 20263703
	}
	ne := common.NewNoiseEngine(seed)

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. CRUZ-DIEZ / VASARELY PHYSICHROMIE PRISMATIC PALETTE (6 stops)
	// =========================================================================
	palGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Dunhuang,
		color.RGBA{R: 16, G: 22, B: 44, A: 255},   // 0.00: Deep Obsidian-Indigo Channel
		color.RGBA{R: 22, G: 166, B: 172, A: 255}, // 0.20: Electric Cyan-Turquoise Bevel
		color.RGBA{R: 32, G: 78, B: 174, A: 255},  // 0.40: Ultramarine Cobalt Bevel
		color.RGBA{R: 238, G: 62, B: 46, A: 255},  // 0.60: Kinetic Vermilion Flame Bevel
		color.RGBA{R: 254, G: 208, B: 56, A: 255}, // 0.80: Solar Cadmium Gold Bevel
		color.RGBA{R: 16, G: 22, B: 44, A: 255},   // 1.00: Wrap
	)

	channelDark := palGrad.SampleOklab(0.00)
	cyanBevel := palGrad.SampleOklab(0.20)
	cobaltBevel := palGrad.SampleOklab(0.40)
	vermilionBevel := palGrad.SampleOklab(0.60)
	goldBevel := palGrad.SampleOklab(0.80)
	pearlIvory := color.RGBA{R: 250, G: 244, B: 230, A: 255}
	goldRim := color.RGBA{R: 252, G: 216, B: 118, A: 255}

	nLouvers := float64(kml.louvers)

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
					dx, dy := ux-0.50, uy-0.50
					grain := ne.Perlin2D(float64(gx)*0.40, float64(gy)*0.40) * 0.010

					// =================================================================
					// 1) EVALUATE ICONIC VASARELY / CRUZ-DIEZ GEOMETRIC VOLUMES
					// Track exact distance to all active volume boundaries (dVolEdgePx)
					// so every louver fin has a crisp beveled termination at borders!
					// =================================================================
					parity := 0
					zBoost := 0.0
					phaseJump := 0.0

					// Volume A: Central Concentric 3-Ring Vasarely Vega Sphere at (0.50, 0.50, R=0.31)
					rCenter := math.Hypot(dx, dy)
					const (
						rRing1 = 0.105
						rRing2 = 0.208
						rRing3 = 0.310
						rMoat  = 0.345
					)
					dVegaEdge := math.Min(math.Abs(rCenter-rRing1), math.Min(math.Abs(rCenter-rRing2), math.Abs(rCenter-rRing3)))
					dVolEdgeNorm := dVegaEdge

					if rCenter <= rRing3 {
						uR := rCenter / rRing3
						lensBulge := math.Sqrt(math.Max(0.0, 1.0-uR*uR))
						radialWave := 0.58 * kml.phaseShift * lensBulge * math.Cos(phi-rCenter*14.0)
						if rCenter <= rRing1 {
							parity = 1
							zBoost = 3.6 + 2.2*lensBulge
							phaseJump = 0.48*kml.phaseShift + radialWave
						} else if rCenter <= rRing2 {
							parity = 2
							zBoost = 2.2 + 1.8*lensBulge
							phaseJump = -0.46*kml.phaseShift + radialWave
						} else {
							parity = 1
							zBoost = 3.1 + 1.6*lensBulge
							phaseJump = 0.48*kml.phaseShift + radialWave
						}
					}

					// Volume B: Upper-Left Counter-Tilted Constructivist Diamond/Chevron Wing
					wx1, wy1 := ux-0.23, uy-0.23
					rx1 := wx1*0.8660254 - wy1*0.5000000
					ry1 := wx1*0.5000000 + wy1*0.8660254
					dDia1 := math.Abs(rx1)*0.86 + math.Abs(ry1)*1.14
					sdWing1Frame := math.Max(math.Max(dDia1-0.255, 0.095-dDia1), rMoat-rCenter)
					sdWing1Core := math.Max(dDia1-0.062, rMoat-rCenter)
					dVolEdgeNorm = math.Min(dVolEdgeNorm, math.Min(math.Abs(sdWing1Frame), math.Abs(sdWing1Core)))
					if sdWing1Frame <= 0.0 {
						parity = 1
						zBoost = 3.0
						phaseJump = 0.46*kml.phaseShift + 0.18*math.Sin(phi+(rx1-ry1)*10.0)
					} else if sdWing1Core <= 0.0 {
						parity = 2
						zBoost = 3.8
						phaseJump = -0.46*kml.phaseShift + 0.18*math.Cos(phi+(rx1+ry1)*10.0)
					}

					// Volume C: Lower-Right Counter-Tilted Constructivist Diamond/Chevron Wing
					wx2, wy2 := ux-0.77, uy-0.77
					rx2 := wx2*0.8660254 + wy2*0.5000000
					ry2 := -wx2*0.5000000 + wy2*0.8660254
					dDia2 := math.Abs(rx2)*0.86 + math.Abs(ry2)*1.14
					sdWing2Frame := math.Max(math.Max(dDia2-0.255, 0.095-dDia2), rMoat-rCenter)
					sdWing2Core := math.Max(dDia2-0.062, rMoat-rCenter)
					dVolEdgeNorm = math.Min(dVolEdgeNorm, math.Min(math.Abs(sdWing2Frame), math.Abs(sdWing2Core)))
					if sdWing2Frame <= 0.0 {
						parity = 1
						zBoost = 3.0
						phaseJump = -0.46*kml.phaseShift - 0.18*math.Sin(phi-(rx2-ry2)*10.0)
					} else if sdWing2Core <= 0.0 {
						parity = 2
						zBoost = 3.8
						phaseJump = 0.46*kml.phaseShift - 0.18*math.Cos(phi-(rx2+ry2)*10.0)
					}

					dVolEdgePx := dVolEdgeNorm * minDim

					// =================================================================
					// 2) BASE RECESSED BACKLIT CHANNEL SUBSTRATE (z = 2.0)
					// =================================================================
					subCol := channelDark
					if parity == 1 {
						subCol = render.LerpOklab(channelDark, vermilionBevel, 0.28)
					} else if parity == 2 {
						subCol = render.LerpOklab(channelDark, cobaltBevel, 0.32)
					}
					sb.DepositPaperCutLayer(gx, gy, 1, 2.0, 50.0, subCol, goldRim, 0, 0, 0, grain)

					// =================================================================
					// 3) 54 CONTINUOUS 3D DUAL-BEVEL PRISMATIC LOUVER FINS
					// Over phase in [0, 1), uLouver advances by +2.0 louvers and wraps
					// cleanly so phase = 0.0 and phase = 1.0 are 100% identical!
					// =================================================================
					baseCurve := 0.024 * math.Sin(uy*math.Pi*2.0+ux*math.Pi)
					uLouver := (ux+baseCurve)*nLouvers + p*2.0 + phaseJump
					lIdx := int(math.Floor(uLouver))
					lFrac := uLouver - float64(lIdx) // in [0, 1) across one louver pitch
					lParity := lIdx & 1              // strictly period-2 invariant

					// Each louver fin occupies lFrac in [0.14, 0.86] (72% fin, 28% shadow channel):
					// - Left Bevel Face:  lFrac in [0.14, 0.50]
					// - Central Gold Rim: lFrac near 0.50
					// - Right Bevel Face: lFrac in [0.50, 0.86]
					if lFrac >= 0.14 && lFrac <= 0.86 {
						pitchPx := minDim / nLouvers
						dFinEdgePx := math.Min(lFrac-0.14, 0.86-lFrac) * pitchPx
						dFinEdgePx = math.Min(dFinEdgePx, dVolEdgePx)

						isLeftFace := lFrac < 0.50
						var finCol color.RGBA
						// Cruz-Diez Physichromie optical color mixing across parity states:
						switch parity {
						case 0:
							if isLeftFace {
								if lParity == 0 {
									finCol = cyanBevel
								} else {
									finCol = render.LerpOklab(cyanBevel, pearlIvory, 0.55)
								}
							} else {
								if lParity == 0 {
									finCol = cobaltBevel
								} else {
									finCol = goldBevel
								}
							}
						case 1:
							if isLeftFace {
								if lParity == 0 {
									finCol = goldBevel
								} else {
									finCol = pearlIvory
								}
							} else {
								if lParity == 0 {
									finCol = vermilionBevel
								} else {
									finCol = render.LerpOklab(vermilionBevel, cobaltBevel, 0.42)
								}
							}
						default:
							if isLeftFace {
								if lParity == 0 {
									finCol = pearlIvory
								} else {
									finCol = vermilionBevel
								}
							} else {
								if lParity == 0 {
									finCol = cyanBevel
								} else {
									finCol = goldBevel
								}
							}
						}

						// Ridge profile: highest along the central spine lFrac = 0.50
						ridgeApex := 1.0 - math.Abs(lFrac-0.50)/0.36
						zFin := 6.5 + zBoost + ridgeApex*2.4
						rimW := 0.55
						if parity != 0 {
							rimW = 0.85
						}
						sb.DepositPaperCutLayer(gx, gy, 10+lParity+parity*4, zFin, dFinEdgePx, finCol, goldRim, 0, 0, rimW, grain)
					}
				}
			}
		}(gy0, gy1)
	}
	wg.Wait()

	sb.ResolveShadowBoxToCanvas(rc, -0.66, -0.75, 14, 0.55, 0.45, 0.50, 0.50, 0.08)
	c.MergeRenderCanvas(rc)
}
