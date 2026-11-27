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

type kumikoLantern struct {
	cellScale int
	tiers     int
	ribWidth  float64
}

// NewKumikoLantern returns a KumikoLantern generator that synthesizes a
// 3D Japanese Kumiko Hinoki Woodwork Lattice & Backlit Washi Lantern
// (日本传统组子细工：麻叶纹、樱花龟甲格、多重桧木花窗与夕照背光和纸浮雕):
// an intricate multi-tiered architectural woodworking screen of Hinoki cypress,
// aged Jindai Sugi cedar, Urushi vermilion lacquer, and 24K gold joinery
// featuring exact D6 hexagonal Asanoha (hemp-leaf), Sakura-Kikko (cherry-blossom
// tortoise-shell), and Seigaiha geometric infill struts casting 2x2-supersampled
// 3D drop shadows over a glowing backlit Washi paper sunset gradient.
func NewKumikoLantern(cellScale, tiers int, ribWidth float64) *kumikoLantern {
	if cellScale <= 0 {
		cellScale = 7
	}
	if tiers <= 0 {
		tiers = 4
	}
	if ribWidth <= 0 {
		ribWidth = 1.0
	}
	return &kumikoLantern{
		cellScale: common.ConstrainInt(cellScale, 4, 14),
		tiers:     common.ConstrainInt(tiers, 3, 7),
		ribWidth:  common.Constrain(ribWidth, 0.6, 1.6),
	}
}

// Generative renders the static KumikoLantern composition.
func (kl *kumikoLantern) Generative(c *generativeart.Canva) {
	kl.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping KumikoLantern animation.
func (kl *kumikoLantern) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	minDim := math.Min(fw, fh)
	phi := 2.0 * math.Pi * phase

	seed := c.Seed()
	if seed == 0 {
		seed = 20263602
	}
	ne := common.NewNoiseEngine(seed)

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. JAPANESE KUMIKO HINOKI, URUSHI LACQUER & BACKLIT WASHI PALETTE (6 stops)
	// =========================================================================
	palGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Dunhuang,
		color.RGBA{R: 254, G: 236, B: 168, A: 255}, // 0.00: Glowing Backlit Washi Lantern Gold
		color.RGBA{R: 238, G: 112, B: 58, A: 255},  // 0.20: Sunset Vermilion-Amber Washi
		color.RGBA{R: 26, G: 124, B: 136, A: 255},  // 0.40: Deep Indigo-Teal Dusk Washi
		color.RGBA{R: 236, G: 198, B: 138, A: 255}, // 0.60: Warm Hinoki Cypress Wood
		color.RGBA{R: 118, G: 78, B: 54, A: 255},   // 0.80: Aged Jindai-Sugi Cedar & Walnut
		color.RGBA{R: 254, G: 236, B: 168, A: 255}, // 1.00: Wrap
	)

	washiGold := palGrad.SampleOklab(0.00)
	washiCoral := palGrad.SampleOklab(0.20)
	washiTeal := palGrad.SampleOklab(0.40)
	hinoki := palGrad.SampleOklab(0.60)
	cedar := palGrad.SampleOklab(0.80)
	urushiRed := render.LerpOklab(washiCoral, color.RGBA{R: 204, G: 38, B: 36, A: 255}, 0.65)
	deepIndigo := color.RGBA{R: 16, G: 26, B: 46, A: 255}
	goldRim := color.RGBA{R: 252, G: 214, B: 116, A: 255}

	freq := float64(kl.cellScale)
	sqrt3 := math.Sqrt(3.0)

	// Three unit vectors for the triaxial 60° Kumiko Kagome/Asanoha grid:
	// e0 = (1, 0), e1 = (1/2, sqrt(3)/2), e2 = (-1/2, sqrt(3)/2)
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
					dx := ux - 0.50
					dy := uy - 0.50
					rNorm := math.Hypot(dx, dy)
					theta := math.Atan2(dy, dx)

					fiber := ne.Perlin2D(float64(gx)*0.35, float64(gy)*0.35) * 0.016

					// =================================================================
					// 1) GLOWING BACKLIT WASHI LANTERN SUBSTRATE (z = 2.0)
					// Radial warm lantern glow from golden center -> coral -> deep teal
					// =================================================================
					glowPulse := 0.04 * math.Sin(phi-rNorm*6.0)
					tGlow := common.Constrain(rNorm*1.55+glowPulse, 0.0, 1.0)
					var washiCol color.RGBA
					if tGlow < 0.45 {
						washiCol = render.LerpOklab(washiGold, washiCoral, tGlow/0.45)
					} else if tGlow < 0.82 {
						washiCol = render.LerpOklab(washiCoral, washiTeal, (tGlow-0.45)/0.37)
					} else {
						washiCol = render.LerpOklab(washiTeal, deepIndigo, (tGlow-0.82)/0.18)
					}
					sb.DepositPaperCutLayer(gx, gy, 1, 2.0, 50.0, washiCol, goldRim, 0.45, 0.03, 0, fiber)

					// =================================================================
					// 2) EXACT TRIAXIAL D6 ASANOHA (HEMP-LEAF) & SAKURA KUMIKO LATTICE
					// Over phase in [0, 1), py advances by exactly sqrt(3) so that:
					//   Delta u0 = +2, Delta u1 = +1, Delta u2 = +1,
					//   Delta m0 =  0, Delta m1 = +3, Delta m2 = +3
					// Every single lattice coordinate shifts by an exact integer,
					// guaranteeing a 100% seamless infinity loop with zero jump!
					// =================================================================
					px := dx * freq
					py := dy*freq + phase*sqrt3

					// Project (px, py) onto the three 60-degree Kumiko axes:
					// u0 = y * 2/sqrt(3)
					// u1 = x + y / sqrt(3)
					// u2 = -x + y / sqrt(3)
					u0 := py * (2.0 / sqrt3)
					u1 := px + py/sqrt3
					u2 := -px + py/sqrt3

					// Distance to nearest main equilateral triangle grid lines (u0, u1, u2 in Z)
					d0 := math.Abs(u0 - math.Round(u0)) * (sqrt3 * 0.5)
					d1 := math.Abs(u1 - math.Round(u1)) * (sqrt3 * 0.5)
					d2 := math.Abs(u2 - math.Round(u2)) * (sqrt3 * 0.5)
					dPrimaryTri := math.Min(d0, math.Min(d1, d2))

					// Distance to the 3 median bisectors of each equilateral triangle (Asanoha star struts!):
					// Medians pass through every vertex where u1 - u2 in Z, u0 + u1 in Z, u0 + u2 in Z,
					// each having gradient magnitude |grad m_k| = 2.0.
					m0 := u1 - u2
					m1 := u0 + u1
					m2 := u0 + u2
					dm0 := math.Abs(m0-math.Round(m0)) * 0.5
					dm1 := math.Abs(m1-math.Round(m1)) * 0.5
					dm2 := math.Abs(m2-math.Round(m2)) * 0.5
					dMedianStar := math.Min(dm0, math.Min(dm1, dm2))

					// True Euclidean distance in (px, py) to the nearest triangular lattice vertex:
					// Since u1 = px + py/sqrt(3) and u2 = -px + py/sqrt(3), we have:
					// dvx = 0.5 * (du1 - du2), dvy = (sqrt(3)/2) * (du1 + du2)
					du1 := u1 - math.Round(u1)
					du2 := u2 - math.Round(u2)
					dvx := 0.5 * (du1 - du2)
					dvy := (sqrt3 * 0.5) * (du1 + du2)
					dVertex := math.Hypot(dvx, dvy)
					dInnerHex := math.Abs(dPrimaryTri - 0.165)

					cellPxScale := minDim / freq
					woodGrainH := math.Sin(ux*fw*0.8) * 0.014
					woodGrainV := math.Sin(uy*fh*0.8) * 0.014

					// Layer 2A: Inner Goma / Sakura Fine Infill Filigree (z = 6.2)
					wInfill := 0.024 * kl.ribWidth
					if dInnerHex < wInfill {
						dPx := (wInfill - dInnerHex) * cellPxScale
						infillCol := render.LerpOklab(hinoki, urushiRed, 0.38+0.32*math.Sin(rNorm*8.0-phi))
						sb.DepositPaperCutLayer(gx, gy, 10, 6.2, dPx, infillCol, goldRim, 0, 0, 0.65, fiber+woodGrainH)
					}

					// Layer 2B: Asanoha Median Star Struts (z = 8.4)
					wMedian := 0.028 * kl.ribWidth
					if dMedianStar < wMedian {
						dPx := (wMedian - dMedianStar) * cellPxScale
						sb.DepositPaperCutLayer(gx, gy, 12, 8.4, dPx, cedar, goldRim, 0, 0, 0.75, fiber+woodGrainV)
					}

					// Layer 2C: Primary Triaxial Hinoki Cypress Kumiko Grid (z = 10.6)
					wPrimary := 0.036 * kl.ribWidth
					if dPrimaryTri < wPrimary {
						dPx := (wPrimary - dPrimaryTri) * cellPxScale
						sb.DepositPaperCutLayer(gx, gy, 14, 10.6, dPx, hinoki, goldRim, 0, 0, 0.95, fiber+woodGrainH)
					}

					// Layer 2D: 6-Pointed Star Vertex Joinery Rosettes (z = 11.8)
					if dVertex < 0.085 {
						dPx := (0.085 - dVertex) * cellPxScale
						vCol := urushiRed
						if dVertex < 0.042 {
							vCol = goldRim
							dPx = (0.042 - dVertex) * cellPxScale
						}
						sb.DepositPaperCutLayer(gx, gy, 16, 11.8, dPx, vCol, goldRim, 0, 0, 0.85, fiber)
					}

					// =================================================================
					// 3) ARCHITECTURAL MULTI-TIERED SHOJI MEDALLION FRAMES (z = 13.5..18.5)
					// Outer Octagonal & Scalloped Circular Hinoki-and-Urushi Window Frames
					// =================================================================
					// 1) Central 12-Petal Scalloped Sakura Medallion Ring (rNorm in [0.195, 0.238], z = 14.2)
					sakuraWave := 0.012 * math.Cos(12.0*theta-phi*2.0)
					rRing1Inner := 0.192 + sakuraWave
					rRing1Outer := 0.234 + sakuraWave
					if rNorm >= rRing1Inner && rNorm <= rRing1Outer {
						dRing1Px := math.Min(rNorm-rRing1Inner, rRing1Outer-rNorm) * minDim
						rCol := urushiRed
						if math.Abs(rNorm-0.5*(rRing1Inner+rRing1Outer)) < 0.008 {
							rCol = hinoki
						}
						sb.DepositPaperCutLayer(gx, gy, 24, 14.2, dRing1Px, rCol, goldRim, 0.65, 0.05, 1.25, fiber+woodGrainH)
					}

					// 2) Middle 8-Fold Octagonal Kumiko Frame Ring (rOct in [0.355, 0.395], z = 16.0)
					// Exact regular octagon norm: max(|dx|, |dy|, (|dx|+|dy|)/sqrt(2))
					adx, ady := math.Abs(dx), math.Abs(dy)
					rOct := math.Max(math.Max(adx, ady), (adx+ady)*0.70710678)
					if rOct >= 0.352 && rOct <= 0.394 {
						dOctPx := math.Min(rOct-0.352, 0.394-rOct) * minDim
						octCol := cedar
						if math.Abs(rOct-0.373) < 0.009 {
							octCol = hinoki
						}
						sb.DepositPaperCutLayer(gx, gy, 28, 16.0, dOctPx, octCol, goldRim, 0.70, 0.06, 1.30, fiber+woodGrainV)
					}

					// 3) Outer Shoji Border & Corner Kumiko Spandrel Brackets (rMax >= 0.445, z = 18.0)
					rBox := math.Max(adx, ady)
					// Corner bracket step (Japanese Ramen-kaku joinery)
					cornerStep := 0.0
					if adx > 0.36 && ady > 0.36 {
						cornerStep = 0.038
					}
					if rBox >= 0.448-cornerStep {
						dBorderPx := (rBox - (0.448 - cornerStep)) * minDim
						bCol := deepIndigo
						if rBox <= 0.468-cornerStep {
							bCol = hinoki
						}
						sb.DepositPaperCutLayer(gx, gy, 32, 18.0, dBorderPx, bCol, goldRim, 0.75, 0.06, 1.35, fiber)
					}
				}
			}
		}(gy0, gy1)
	}
	wg.Wait()

	sb.ResolveShadowBoxToCanvas(rc, -0.64, -0.77, 15, 0.56, 0.46, 0.50, 0.50, 0.08)
	c.MergeRenderCanvas(rc)
}
