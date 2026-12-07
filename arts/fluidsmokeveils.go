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

type fluidSmokeVeils struct {
	ribbons  int
	steps    int
	exposure float64
}

// NewFluidSmokeVeils returns a FluidSmokeVeils generator that synthesizes
// a 64-Bit Linear HDR Divergence-Free Curl-Flow Silk-Smoke Veil Sculpture
// (64位线性高动态无散旋度流丝绸烟幕焦散雕塑):
// advecting three sweeping, ultra-dense 3D silk-smoke veil sheets through a
// divergence-free streamfunction psi(x, y, phi) combining counter-rotating Gaussian
// vortex dipoles, periodic Perlin curl-noise, and an S-curve carrier stream via
// RK2 midpoint integration, then projecting the continuous 3D smoke-organza sheets
// with bilinear spine interpolation, 2D Martin Roberts R2 sub-cell sampling, and
// depth-of-field bilinear/tent splatting into a 64-bit float HDR buffer with
// two-scale separable HDR bloom and log-density ACES filmic tone mapping over
// a velvet obsidian darkroom void.
func NewFluidSmokeVeils(ribbons int, steps int, exposure float64) *fluidSmokeVeils {
	if ribbons <= 0 {
		ribbons = 260
	}
	if steps <= 0 {
		steps = 440
	}
	if exposure <= 0 {
		exposure = 1.0
	}
	return &fluidSmokeVeils{
		ribbons:  common.ConstrainInt(ribbons, 60, 600),
		steps:    common.ConstrainInt(steps, 120, 900),
		exposure: common.Constrain(exposure, 0.35, 3.0),
	}
}

// Generative renders the static FluidSmokeVeils composition.
func (fsv *fluidSmokeVeils) Generative(c *generativeart.Canva) {
	fsv.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping FluidSmokeVeils animation.
// Every time-dependent term is strictly periodic in phi = 2*pi*(phase - floor(phase)),
// and all surface sample coordinates are deterministic, guaranteeing 0 pixels difference
// between phase=0.0 and phase=1.0.
func (fsv *fluidSmokeVeils) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	minDim := math.Min(fw, fh)

	// Seamless 360° phase wrapping: phase=0.0 and phase=1.0 both map to p=0.0.
	p := phase - math.Floor(phase)
	phi := 2.0 * math.Pi * p

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. VIVID JEWEL-TONE ELECTRIC INDIGO / CYAN / MAGENTA-ROSE / CORAL / GOLD PALETTE
	// Exact uniform 6-stop spacing (0.00, 0.20, 0.40, 0.60, 0.80, 1.00) — zero mud!
	// =========================================================================
	palGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Nordic,
		color.RGBA{R: 34, G: 36, B: 232, A: 255},  // 0.00: Electric Royal Indigo-Sapphire (#2224E8)
		color.RGBA{R: 0, G: 224, B: 245, A: 255},  // 0.20: Vivid Bioluminescent Cyan-Turquoise (#00E0F5)
		color.RGBA{R: 242, G: 32, B: 136, A: 255}, // 0.40: Radiant Neon Magenta-Rose (#F22088)
		color.RGBA{R: 255, G: 68, B: 40, A: 255},  // 0.60: Fiery Vermilion-Coral Flame (#FF4428)
		color.RGBA{R: 255, G: 194, B: 22, A: 255}, // 0.80: Radiant Sunburst 24K Gold (#FFC216)
		color.RGBA{R: 34, G: 36, B: 232, A: 255},  // 1.00: Wrap (#2224E8)
	)

	petrolSapphire := palGrad.SampleOklab(0.00)
	seaGlassAqua := palGrad.SampleOklab(0.20)
	emeraldTeal := render.LerpOklab(petrolSapphire, seaGlassAqua, 0.56)
	crimsonRose := palGrad.SampleOklab(0.40)
	copperEmber := palGrad.SampleOklab(0.60)
	champagneGold := palGrad.SampleOklab(0.80)
	royalViolet := render.LerpOklab(petrolSapphire, crimsonRose, 0.45)
	ivoryGold := render.LerpOklab(champagneGold, color.RGBA{R: 255, G: 242, B: 170, A: 255}, 0.30)
	pearlCore := color.RGBA{R: 255, G: 253, B: 248, A: 255}

	// Precompute 1024-entry linear-RGB LUTs with adjacent jewel-hue transitions (zero muddy grey overlaps):
	// - sheet1LUT: Electric Royal Indigo -> Luminous Cobalt-Teal -> Vivid Bioluminescent Cyan
	// - sheet2LUT: Radiant Magenta-Rose -> Fiery Vermilion-Coral -> Sunburst 24K Gold
	// - sheet3LUT: Electric Royal Violet -> Radiant Magenta-Rose -> Vivid Cyan-Aqua iridescent bridge
	const lutSize = 1024
	var sheet1LUT [lutSize][3]float64
	var sheet2LUT [lutSize][3]float64
	var sheet3LUT [lutSize][3]float64

	for i := 0; i < lutSize; i++ {
		t := float64(i) / float64(lutSize-1)

		// Sheet 1: Electric Royal Indigo -> Luminous Cobalt-Teal -> Vivid Bioluminescent Cyan
		var c1 color.RGBA
		if t < 0.42 {
			u := common.Smoothstep(0.0, 0.42, t)
			c1 = render.LerpOklab(petrolSapphire, emeraldTeal, u)
		} else if t < 0.86 {
			u := common.Smoothstep(0.42, 0.86, t)
			c1 = render.LerpOklab(emeraldTeal, seaGlassAqua, u)
		} else {
			u := common.Smoothstep(0.86, 1.0, t)
			c1 = render.LerpOklab(seaGlassAqua, render.LerpOklab(pearlCore, seaGlassAqua, 0.68), u*0.36)
		}
		r1, g1, b1, _ := render.ColorToLinearRGB(c1)
		sheet1LUT[i] = [3]float64{r1, g1, b1}

		// Sheet 2: Radiant Magenta-Rose -> Fiery Vermilion-Coral -> Sunburst 24K Gold
		var c2 color.RGBA
		if t < 0.38 {
			u := common.Smoothstep(0.0, 0.38, t)
			c2 = render.LerpOklab(crimsonRose, copperEmber, u)
		} else if t < 0.84 {
			u := common.Smoothstep(0.38, 0.84, t)
			c2 = render.LerpOklab(copperEmber, champagneGold, u)
		} else {
			u := common.Smoothstep(0.84, 1.0, t)
			c2 = render.LerpOklab(champagneGold, ivoryGold, u*0.42)
		}
		r2, g2, b2, _ := render.ColorToLinearRGB(c2)
		sheet2LUT[i] = [3]float64{r2, g2, b2}

		// Sheet 3: Electric Royal Violet -> Radiant Magenta-Rose -> Vivid Cyan-Aqua iridescent silk
		var c3 color.RGBA
		if t < 0.45 {
			u := common.Smoothstep(0.0, 0.45, t)
			c3 = render.LerpOklab(petrolSapphire, royalViolet, u)
		} else if t < 0.78 {
			u := common.Smoothstep(0.45, 0.78, t)
			c3 = render.LerpOklab(royalViolet, crimsonRose, u)
		} else {
			u := common.Smoothstep(0.78, 1.0, t)
			c3 = render.LerpOklab(crimsonRose, seaGlassAqua, u*0.72)
		}
		r3, g3, b3, _ := render.ColorToLinearRGB(c3)
		sheet3LUT[i] = [3]float64{r3, g3, b3}
	}

	// =========================================================================
	// 2. DIVERGENCE-FREE STREAMFUNCTION PSI(x, y, phi)
	// Combines open S-curve carrier flow with counter-rotating Gaussian dipole
	// deflection and low-frequency periodic Perlin curl-noise so smoke sheets
	// sweep in grand, open calligraphic S-plumes with zero closed bullseye traps.
	// =========================================================================
	seed := c.Opts().Seed()
	if seed == 0 {
		seed = 20260618
	}
	ne := common.NewNoiseEngine(seed)

	sinPhi := math.Sin(phi)
	cosPhi := math.Cos(phi)
	// Balanced graceful fluid-silk breathing phase (alive & flowing without thrashing, 0-pixel loop)
	driftA := 0.82 * sinPhi
	driftB := 0.82 * (cosPhi - 1.0)

	// Periodic 2D noise orbit offsets (graceful liquid billowing, identical at phase=0 and phase=1)
	ox1, oy1 := 0.155*cosPhi, 0.155*sinPhi
	ox2, oy2 := -0.115*sinPhi, 0.115*cosPhi

	// Counter-rotating Gaussian vortex dipoles orbiting smoothly
	v1x := -0.32 + 0.052*cosPhi
	v1y := 0.24 + 0.045*sinPhi
	v1Strength := 0.15 * (1.0 + 0.09*sinPhi)
	v1InvR2 := 1.0 / (0.46 * 0.46)

	v2x := 0.32 + 0.045*sinPhi
	v2y := -0.24 + 0.052*cosPhi
	v2Strength := -0.15 * (1.0 + 0.09*sinPhi)
	v2InvR2 := 1.0 / (0.46 * 0.46)

	v3x := 0.028 * cosPhi
	v3y := -0.028 * sinPhi
	v3Strength := 0.09 * (1.0 + 0.10*cosPhi)
	v3InvR2 := 1.0 / (0.50 * 0.50)

	const gridN = 256
	const domMin = -1.35
	const domMax = 1.35
	const domSpan = domMax - domMin
	const invGridStep = float64(gridN-1) / domSpan
	const gridStep = domSpan / float64(gridN-1)

	psiGrid := make([]float64, gridN*gridN)
	velXGrid := make([]float64, gridN*gridN)
	velYGrid := make([]float64, gridN*gridN)
	vortGrid := make([]float64, gridN*gridN)

	workers := runtime.NumCPU()
	if workers < 1 {
		workers = 1
	}
	if workers > 16 {
		workers = 16
	}

	var gridWG sync.WaitGroup
	rowsPerWorkerGrid := (gridN + workers - 1) / workers
	for wIdx := 0; wIdx < workers; wIdx++ {
		gy0 := wIdx * rowsPerWorkerGrid
		gy1 := gy0 + rowsPerWorkerGrid
		if gy0 >= gridN {
			break
		}
		if gy1 > gridN {
			gy1 = gridN
		}
		gridWG.Add(1)
		go func(startY, endY int) {
			defer gridWG.Done()
			for gy := startY; gy < endY; gy++ {
				y := domMin + float64(gy)*gridStep
				rowOff := gy * gridN
				for gx := 0; gx < gridN; gx++ {
					x := domMin + float64(gx)*gridStep

					// 1) Broad Gaussian vortex dipoles
					dx1, dy1 := x-v1x, y-v1y
					psiVortex := v1Strength * math.Exp(-(dx1*dx1+dy1*dy1)*v1InvR2)

					dx2, dy2 := x-v2x, y-v2y
					psiVortex += v2Strength * math.Exp(-(dx2*dx2+dy2*dy2)*v2InvR2)

					dx3, dy3 := x-v3x, y-v3y
					psiVortex += v3Strength * math.Exp(-(dx3*dx3+dy3*dy3)*v3InvR2)

					// 2) Silky low-frequency Perlin curl-noise on periodic orbits
					n1 := ne.Perlin2D(0.88*x+ox1+2.3, 0.88*y+oy1+1.7)
					n2 := ne.Perlin2D(1.55*x+ox2+7.1, 1.55*y+oy2+5.3)
					psiNoise := 0.125*n1 + 0.038*n2

					// 3) Sweeping diagonal S-wave carrier streamfunction (slow meditative sway)
					uDiag := 0.74*x + 0.67*y
					vDiag := -0.67*x + 0.74*y
					psiCarrier := 0.44*vDiag +
						0.135*math.Sin(2.10*uDiag+driftA)*math.Cos(1.50*vDiag-driftB) +
						0.062*math.Cos(2.75*uDiag-1.25*vDiag-driftA)

					psiGrid[rowOff+gx] = psiVortex + psiNoise + psiCarrier
				}
			}
		}(gy0, gy1)
	}
	gridWG.Wait()

	// Central-difference divergence-free velocity v = (dpsi/dy, -dpsi/dx) and vorticity
	inv2Step := 0.5 / gridStep
	invStep2 := 1.0 / (gridStep * gridStep)
	for wIdx := 0; wIdx < workers; wIdx++ {
		gy0 := wIdx * rowsPerWorkerGrid
		gy1 := gy0 + rowsPerWorkerGrid
		if gy0 >= gridN {
			break
		}
		if gy1 > gridN {
			gy1 = gridN
		}
		gridWG.Add(1)
		go func(startY, endY int) {
			defer gridWG.Done()
			for gy := startY; gy < endY; gy++ {
				yM := gy - 1
				if yM < 0 {
					yM = 0
				}
				yP := gy + 1
				if yP >= gridN {
					yP = gridN - 1
				}
				rowOff := gy * gridN
				rowM := yM * gridN
				rowP := yP * gridN
				for gx := 0; gx < gridN; gx++ {
					xM := gx - 1
					if xM < 0 {
						xM = 0
					}
					xP := gx + 1
					if xP >= gridN {
						xP = gridN - 1
					}
					cVal := psiGrid[rowOff+gx]
					dPsiDx := (psiGrid[rowOff+xP] - psiGrid[rowOff+xM]) * inv2Step
					dPsiDy := (psiGrid[rowP+gx] - psiGrid[rowM+gx]) * inv2Step
					lap := (psiGrid[rowOff+xP] + psiGrid[rowOff+xM] + psiGrid[rowP+gx] + psiGrid[rowM+gx] - 4.0*cVal) * invStep2

					velXGrid[rowOff+gx] = dPsiDy
					velYGrid[rowOff+gx] = -dPsiDx
					vortGrid[rowOff+gx] = math.Abs(lap)
				}
			}
		}(gy0, gy1)
	}
	gridWG.Wait()

	sampleFlow := func(x, y float64) (float64, float64, float64) {
		gx := (x - domMin) * invGridStep
		gy := (y - domMin) * invGridStep
		ix := int(math.Floor(gx))
		iy := int(math.Floor(gy))
		if ix < 0 {
			ix = 0
			gx = 0
		} else if ix >= gridN-1 {
			ix = gridN - 2
			gx = float64(gridN - 1)
		}
		if iy < 0 {
			iy = 0
			gy = 0
		} else if iy >= gridN-1 {
			iy = gridN - 2
			gy = float64(gridN - 1)
		}
		fx := gx - float64(ix)
		fy := gy - float64(iy)
		w00 := (1.0 - fx) * (1.0 - fy)
		w10 := fx * (1.0 - fy)
		w01 := (1.0 - fx) * fy
		w11 := fx * fy

		i00 := iy*gridN + ix
		i10 := i00 + 1
		i01 := i00 + gridN
		i11 := i01 + 1

		vx := velXGrid[i00]*w00 + velXGrid[i10]*w10 + velXGrid[i01]*w01 + velXGrid[i11]*w11
		vy := velYGrid[i00]*w00 + velYGrid[i10]*w10 + velYGrid[i01]*w01 + velYGrid[i11]*w11
		vo := vortGrid[i00]*w00 + vortGrid[i10]*w10 + vortGrid[i01]*w01 + vortGrid[i11]*w11
		return vx, vy, vo
	}

	// =========================================================================
	// 3. ADVECT 3D SILK-SMOKE SPINE TRAJECTORIES & CONTINUOUS 2D SHEET MANIFOLDS
	// We advect three spatially separated, sweeping S-curve and vortex-loop spines
	// through the divergence-free streamfunction psi(x, y, phi) and unfurl continuous
	// 3D organza-smoke sheets (s, v) around them with sub-cell linear spine
	// interpolation and Martin Roberts R2 2D quasi-random sampling.
	// =========================================================================
	rotX := 0.32 + 0.088*sinPhi
	rotY := -0.26 + 0.105*cosPhi
	rotZ := 0.12 + 0.048*sinPhi
	cxRot, sxRot := math.Cos(rotX), math.Sin(rotX)
	cyRot, syRot := math.Cos(rotY), math.Sin(rotY)
	czRot, szRot := math.Cos(rotZ), math.Sin(rotZ)

	rotate3D := func(x, y, z float64) (float64, float64, float64) {
		x1 := x*cyRot + z*syRot
		z1 := -x*syRot + z*cyRot
		y2 := y*cxRot - z1*sxRot
		z2 := y*sxRot + z1*cxRot
		x3 := x1*czRot - y2*szRot
		y3 := x1*szRot + y2*czRot
		return x3, y3, z2
	}

	type spineNode struct {
		x, y, z    float64
		nx, ny, nz float64
		bx, by, bz float64
		vort       float64
		sNorm      float64
		timeEnv    float64
	}

	buildAdvectedSpine := func(
		x0, y0, z0, advSign, dtTotal float64,
		nNodes int,
		sheetPhase, archOffset, curlRadius float64,
	) []spineNode {
		nodes := make([]spineNode, nNodes)
		dt := dtTotal / float64(nNodes-1)
		x, y := x0, y0

		for i := 0; i < nNodes; i++ {
			s := float64(i) / float64(nNodes-1)
			sPi := 2.0 * math.Pi * s

			// Smooth divergence-free RK2 advection step through the curl field
			// plus a sweeping S-arch carrier so the three plumes weave around a
			// central darkroom breathing window without piling onto the center.
			vx0, vy0, vort0 := sampleFlow(x, y)
			tx0, ty0 := -vy0, vx0
			wave0 := 0.32*math.Sin(1.85*math.Pi*s+driftA*advSign+sheetPhase) +
				0.14*math.Cos(3.2*math.Pi*s-driftB+sheetPhase) +
				archOffset*math.Sin(math.Pi*s)
			vx0 = advSign*vx0 + wave0*tx0
			vy0 = advSign*vy0 + wave0*ty0

			// Gentle central repulsion + outer darkroom cushion so the spine traces
			// a grand sculptural S-loop in the golden ring r in [0.22, 0.72]
			r2 := x*x + y*y
			if r2 < 0.06 {
				push := 0.65 * (0.06 - r2)
				vx0 += (x*0.60 - y*0.80*advSign) * push
				vy0 += (y*0.60 + x*0.80*advSign) * push
			} else if r2 > curlRadius {
				pull := 1.25 * (r2 - curlRadius)
				vx0 += (-x*0.86 - y*0.48*advSign) * pull
				vy0 += (-y*0.86 + x*0.48*advSign) * pull
			}

			mx := x + 0.5*dt*vx0
			my := y + 0.5*dt*vy0
			vx1, vy1, vort1 := sampleFlow(mx, my)
			tx1, ty1 := -vy1, vx1
			vx1 = advSign*vx1 + wave0*tx1
			vy1 = advSign*vy1 + wave0*ty1
			mr2 := mx*mx + my*my
			if mr2 < 0.06 {
				push := 0.65 * (0.06 - mr2)
				vx1 += (mx*0.60 - my*0.80*advSign) * push
				vy1 += (my*0.60 + mx*0.80*advSign) * push
			} else if mr2 > curlRadius {
				pull := 1.25 * (mr2 - curlRadius)
				vx1 += (-mx*0.86 - my*0.48*advSign) * pull
				vy1 += (-my*0.86 + mx*0.48*advSign) * pull
			}

			vortMean := 0.5 * (vort0 + vort1)
			z := z0 + 0.52*math.Sin(sPi+driftA*advSign+sheetPhase) +
				0.26*math.Cos(1.5*sPi-driftB+sheetPhase) +
				0.09*common.Clamp01(vortMean*0.15)*math.Sin(2.0*sPi+driftA)

			// Smooth, tapered smoke fade at launch and tail
			fadeIn := common.Smoothstep(0.0, 0.12, s)
			fadeOut := 1.0 - common.Smoothstep(0.86, 1.0, s)
			sinPiS := math.Sin(math.Pi * s)
			timeEnv := fadeIn * fadeOut * (0.36 + 0.64*sinPiS*sinPiS)

			nodes[i] = spineNode{
				x:       x,
				y:       y,
				z:       z,
				vort:    common.Clamp01(vortMean * 0.14),
				sNorm:   s,
				timeEnv: timeEnv,
			}

			x += dt * vx1
			y += dt * vy1
		}

		// Smooth advected spine coordinates (x, y, z, vort) with 4-pass binomial filter
		// so grid-cell derivative transitions in sampleFlow never cause normal-frame seams.
		tmpX := make([]float64, nNodes)
		tmpY := make([]float64, nNodes)
		tmpZ := make([]float64, nNodes)
		tmpV := make([]float64, nNodes)
		for pass := 0; pass < 4; pass++ {
			for i := 0; i < nNodes; i++ {
				im := i - 1
				if im < 0 {
					im = 0
				}
				ip := i + 1
				if ip >= nNodes {
					ip = nNodes - 1
				}
				tmpX[i] = 0.25*nodes[im].x + 0.50*nodes[i].x + 0.25*nodes[ip].x
				tmpY[i] = 0.25*nodes[im].y + 0.50*nodes[i].y + 0.25*nodes[ip].y
				tmpZ[i] = 0.25*nodes[im].z + 0.50*nodes[i].z + 0.25*nodes[ip].z
				tmpV[i] = 0.25*nodes[im].vort + 0.50*nodes[i].vort + 0.25*nodes[ip].vort
			}
			for i := 0; i < nNodes; i++ {
				nodes[i].x = tmpX[i]
				nodes[i].y = tmpY[i]
				nodes[i].z = tmpZ[i]
				nodes[i].vort = tmpV[i]
			}
		}

		// Compute smooth 3D tangent, normal, and binormal along the advected spine
		for i := 0; i < nNodes; i++ {
			iPrev := i - 4
			if iPrev < 0 {
				iPrev = 0
			}
			iNext := i + 4
			if iNext >= nNodes {
				iNext = nNodes - 1
			}
			dx := nodes[iNext].x - nodes[iPrev].x
			dy := nodes[iNext].y - nodes[iPrev].y
			dz := nodes[iNext].z - nodes[iPrev].z
			tLen := math.Sqrt(dx*dx + dy*dy + dz*dz)
			if tLen < 1e-6 {
				dx, dy, dz = 1.0, 0.0, 0.0
			} else {
				dx /= tLen
				dy /= tLen
				dz /= tLen
			}
			nx, ny := -dy, dx
			nLen := math.Hypot(nx, ny)
			if nLen < 1e-6 {
				nx, ny = 0.0, 1.0
			} else {
				nx /= nLen
				ny /= nLen
			}
			bx := -dz * ny
			by := dz * nx
			bz := dx*ny - dy*nx
			bLen := math.Sqrt(bx*bx + by*by + bz*bz)
			if bLen > 1e-6 {
				bx /= bLen
				by /= bLen
				bz /= bLen
			}
			nodes[i].nx, nodes[i].ny, nodes[i].nz = nx, ny, 0.0
			nodes[i].bx, nodes[i].by, nodes[i].bz = bx, by, bz
		}

		// Smooth normal and binormal frames across 6 passes and re-normalize
		tmpBx := make([]float64, nNodes)
		tmpBy := make([]float64, nNodes)
		tmpBz := make([]float64, nNodes)
		for pass := 0; pass < 6; pass++ {
			for i := 0; i < nNodes; i++ {
				im := i - 1
				if im < 0 {
					im = 0
				}
				ip := i + 1
				if ip >= nNodes {
					ip = nNodes - 1
				}
				tmpX[i] = 0.25*nodes[im].nx + 0.50*nodes[i].nx + 0.25*nodes[ip].nx
				tmpY[i] = 0.25*nodes[im].ny + 0.50*nodes[i].ny + 0.25*nodes[ip].ny
				tmpBx[i] = 0.25*nodes[im].bx + 0.50*nodes[i].bx + 0.25*nodes[ip].bx
				tmpBy[i] = 0.25*nodes[im].by + 0.50*nodes[i].by + 0.25*nodes[ip].by
				tmpBz[i] = 0.25*nodes[im].bz + 0.50*nodes[i].bz + 0.25*nodes[ip].bz
			}
			for i := 0; i < nNodes; i++ {
				nLen := math.Hypot(tmpX[i], tmpY[i])
				if nLen > 1e-6 {
					nodes[i].nx = tmpX[i] / nLen
					nodes[i].ny = tmpY[i] / nLen
				}
				bLen := math.Sqrt(tmpBx[i]*tmpBx[i] + tmpBy[i]*tmpBy[i] + tmpBz[i]*tmpBz[i])
				if bLen > 1e-6 {
					nodes[i].bx = tmpBx[i] / bLen
					nodes[i].by = tmpBy[i] / bLen
					nodes[i].bz = tmpBz[i] / bLen
				}
			}
		}
		return nodes
	}

	areaScale := common.Constrain((fw*fh)/(600.0*600.0), 0.40, 2.5)
	scaleFactor := float64(fsv.ribbons*fsv.steps) / (260.0 * 440.0)
	totalSamples := int(5200000.0 * scaleFactor * math.Sqrt(areaScale))
	if totalSamples < 650000 {
		totalSamples = 650000
	}

	// Allocate sample budget across the 3 sweeping curl-flow silk-smoke veils:
	// - Veil 1 (47%): Primary Glacial-Teal / Jade-Emerald ascending S-arch veil
	// - Veil 2 (36%): Counter-flowing Molten Copper-Amber / Champagne-Gold descending S-arch veil
	// - Veil 3 (17%): High-arching Iridescent Sea-Glass / Gold vortex bridge
	samples1 := int(float64(totalSamples) * 0.47)
	samples2 := int(float64(totalSamples) * 0.36)
	samples3 := totalSamples - samples1 - samples2

	sSteps1 := common.MaxInt(int(math.Sqrt(float64(samples1)*6.0)), 2400)
	vSteps1 := common.MaxInt(samples1/sSteps1, 380)

	sSteps2 := common.MaxInt(int(math.Sqrt(float64(samples2)*6.0)), 2000)
	vSteps2 := common.MaxInt(samples2/sSteps2, 320)

	sSteps3 := common.MaxInt(int(math.Sqrt(float64(samples3)*6.0)), 1400)
	vSteps3 := common.MaxInt(samples3/sSteps3, 230)

	// Three spatially separated curl-advected spines swaying gracefully in balanced S-curves:
	// Spine 1 sweeps from lower-left (-0.64, -0.46) up and across the upper-left / upper-right arch
	spine1 := buildAdvectedSpine(-0.64+0.032*cosPhi, -0.46+0.032*sinPhi, 0.14+0.048*sinPhi, 1.0, 2.85, sSteps1, 0.0, 0.28, 0.44)
	// Spine 2 sweeps from upper-right (0.66, 0.48) down and across the lower-right / upper-left arch
	spine2 := buildAdvectedSpine(0.66+0.032*sinPhi, 0.48-0.032*cosPhi, -0.14-0.048*cosPhi, -1.0, 2.85, sSteps2, 2.10, 0.30, 0.45)
	// Spine 3 launches in upper-left (-0.42, 0.52) and curls diagonally to lower-right (0.46, -0.48)
	spine3 := buildAdvectedSpine(-0.42-0.032*sinPhi, 0.52+0.032*cosPhi, 0.055*cosPhi, 0.96, 2.55, sSteps3, 4.15, -0.22, 0.42)

	nPix := w * h
	workerBufs := make([][]float64, workers)
	for wIdx := 0; wIdx < workers; wIdx++ {
		workerBufs[wIdx] = make([]float64, nPix*4)
	}

	cx := fw * 0.515
	cy := fh * 0.490
	projScale := minDim * 0.345
	camDist := 4.30
	focalZ := 0.05 * cosPhi

	// splatSample deposits a 3D projected smoke-silk sample with sub-pixel 2x2 bilinear filtering
	// plus an 8-neighbor soft depth-of-field tent filter so adjacent samples fuse into
	// completely seamless, grain-free translucent smoke veils with razor-sharp caustic fold creases.
	splatSample := func(buf []float64, px, py, zCam, rVal, gVal, bVal, weight float64) {
		x0 := int(math.Floor(px))
		y0 := int(math.Floor(py))
		if x0 < 2 || x0 >= w-3 || y0 < 2 || y0 >= h-3 {
			return
		}
		fx := px - float64(x0)
		fy := py - float64(y0)

		w00 := (1.0 - fx) * (1.0 - fy)
		w10 := fx * (1.0 - fy)
		w01 := (1.0 - fx) * fy
		w11 := fx * fy

		defocus := math.Abs(zCam - focalZ)
		coreShare := 0.85 / (1.0 + 0.48*defocus*defocus)
		haloShare := (1.0 - coreShare) * 0.125

		cw := weight * coreShare
		idx00 := (y0*w + x0) * 4
		idx10 := idx00 + 4
		idx01 := idx00 + w*4
		idx11 := idx01 + 4

		c00 := cw * w00
		buf[idx00] += rVal * c00
		buf[idx00+1] += gVal * c00
		buf[idx00+2] += bVal * c00
		buf[idx00+3] += c00

		c10 := cw * w10
		buf[idx10] += rVal * c10
		buf[idx10+1] += gVal * c10
		buf[idx10+2] += bVal * c10
		buf[idx10+3] += c10

		c01 := cw * w01
		buf[idx01] += rVal * c01
		buf[idx01+1] += gVal * c01
		buf[idx01+2] += bVal * c01
		buf[idx01+3] += c01

		c11 := cw * w11
		buf[idx11] += rVal * c11
		buf[idx11+1] += gVal * c11
		buf[idx11+2] += bVal * c11
		buf[idx11+3] += c11

		hw := weight * haloShare
		rH, gH, bH := rVal*hw, gVal*hw, bVal*hw
		rowStride := w * 4
		n0 := idx00 - rowStride
		n1 := idx10 - rowStride
		n2 := idx00 - 4
		n3 := idx10 + 4
		n4 := idx01 - 4
		n5 := idx11 + 4
		n6 := idx01 + rowStride
		n7 := idx11 + rowStride

		buf[n0] += rH
		buf[n0+1] += gH
		buf[n0+2] += bH
		buf[n0+3] += hw

		buf[n1] += rH
		buf[n1+1] += gH
		buf[n1+2] += bH
		buf[n1+3] += hw

		buf[n2] += rH
		buf[n2+1] += gH
		buf[n2+2] += bH
		buf[n2+3] += hw

		buf[n3] += rH
		buf[n3+1] += gH
		buf[n3+2] += bH
		buf[n3+3] += hw

		buf[n4] += rH
		buf[n4+1] += gH
		buf[n4+2] += bH
		buf[n4+3] += hw

		buf[n5] += rH
		buf[n5+1] += gH
		buf[n5+2] += bH
		buf[n5+3] += hw

		buf[n6] += rH
		buf[n6+1] += gH
		buf[n6+2] += bH
		buf[n6+3] += hw

		buf[n7] += rH
		buf[n7+1] += gH
		buf[n7+2] += bH
		buf[n7+3] += hw
	}

	// Precompute v-axis cross-section LUT so the inner loop is fast and smooth
	type vCrossSection struct {
		vBase            float64
		sinVArg, cosVArg float64
		curlHookBase     float64
		billow           float64
		edgeHem          float64
	}
	buildVLut := func(vSteps int) []vCrossSection {
		lut := make([]vCrossSection, vSteps)
		invV := 2.0 / float64(vSteps)
		for iv := 0; iv < vSteps; iv++ {
			vb := -1.0 + (float64(iv)+0.5)*invV
			vArg := 0.68 * math.Pi * vb
			absV := math.Abs(vb)
			// Sheer, diaphanous gossamer interior (0.48 at center, rising toward folded edges)
			// plus razor-sharp luminous selvedge hems at |v| ~ 0.91
			sheerProfile := 0.48 + 0.34*vb*vb
			hemCaustic := 1.0 + 0.85*math.Exp(-48.0*(absV-0.91)*(absV-0.91)) + 0.24*math.Exp(-32.0*vb*vb)
			lut[iv] = vCrossSection{
				vBase:        vb,
				sinVArg:      math.Sin(vArg),
				cosVArg:      math.Cos(vArg),
				curlHookBase: 0.24 * vb * vb * math.Sin(1.55*math.Pi*vb),
				billow:       1.0 - 0.32*vb*vb,
				edgeHem:      sheerProfile * hemCaustic,
			}
		}
		return lut
	}

	vLut1 := buildVLut(vSteps1)
	vLut2 := buildVLut(vSteps2)
	vLut3 := buildVLut(vSteps3)

	// Render a continuous 3D curl-advected smoke-silk sheet around its spine
	// with sub-cell linear interpolation along the spine so there is ZERO discrete
	// stepping or screen-door mesh moiré!
	renderSmokeSheet := func(
		buf []float64,
		workerID int,
		spine []spineNode,
		sSteps, vSteps int,
		vLut []vCrossSection,
		lut *[lutSize][3]float64,
		normWeight, ribbonHalfWidth, foldFreq, twistRate, sheetPhase float64,
	) {
		nSegs := sSteps - 1
		sStart := (workerID * nSegs) / workers
		sEnd := ((workerID + 1) * nSegs) / workers
		invV := 2.0 / float64(vSteps)
		invS := 1.0 / float64(nSegs)

		for is := sStart; is < sEnd; is++ {
			nd0 := spine[is]
			nd1 := spine[is+1]
			if nd0.timeEnv <= 1e-4 && nd1.timeEnv <= 1e-4 {
				continue
			}

			r2U := float64(is) * 0.7548776662466927
			r2V := float64(is) * 0.5698402909980532

			// Endpoint values at nd0 and nd1 for exact C^1 continuous segment interpolation
			s0, s1 := nd0.sNorm, nd1.sNorm
			sPi0, sPi1 := 2.0*math.Pi*s0, 2.0*math.Pi*s1

			wEnv0 := ribbonHalfWidth * (0.40 + 0.74*math.Sin(math.Pi*s0)) * (1.0 + 0.22*math.Sin(2.0*sPi0+driftA+sheetPhase))
			wEnv1 := ribbonHalfWidth * (0.40 + 0.74*math.Sin(math.Pi*s1)) * (1.0 + 0.22*math.Sin(2.0*sPi1+driftA+sheetPhase))
			dWEnv := wEnv1 - wEnv0

			sMid := 0.5 * (s0 + s1)
			sPiMid := 2.0 * math.Pi * sMid
			sinFoldBase := math.Sin(foldFreq*sPiMid - driftA + sheetPhase)
			cosFoldBase := math.Cos(foldFreq*sPiMid - driftA + sheetPhase)
			sin2SBase := math.Sin(2.0*sPiMid + driftB)
			cos2SBase := math.Cos(2.0*sPiMid + driftB)

			torsion0 := twistRate*sPi0 + 0.85*math.Sin(sPi0-driftA+sheetPhase) + 0.42*nd0.vort + sheetPhase
			torsion1 := twistRate*sPi1 + 0.85*math.Sin(sPi1-driftA+sheetPhase) + 0.42*nd1.vort + sheetPhase

			cosT0, sinT0 := math.Cos(torsion0), math.Sin(torsion0)
			e1x0 := nd0.nx*cosT0 + nd0.bx*sinT0
			e1y0 := nd0.ny*cosT0 + nd0.by*sinT0
			e1z0 := nd0.nz*cosT0 + nd0.bz*sinT0
			e2x0 := -nd0.nx*sinT0 + nd0.bx*cosT0
			e2y0 := -nd0.ny*sinT0 + nd0.by*cosT0
			e2z0 := -nd0.nz*sinT0 + nd0.bz*cosT0

			cosT1, sinT1 := math.Cos(torsion1), math.Sin(torsion1)
			e1x1 := nd1.nx*cosT1 + nd1.bx*sinT1
			e1y1 := nd1.ny*cosT1 + nd1.by*sinT1
			e1z1 := nd1.nz*cosT1 + nd1.bz*sinT1
			e2x1 := -nd1.nx*sinT1 + nd1.bx*cosT1
			e2y1 := -nd1.ny*sinT1 + nd1.by*cosT1
			e2z1 := -nd1.nz*sinT1 + nd1.bz*cosT1

			dxSpine := nd1.x - nd0.x
			dySpine := nd1.y - nd0.y
			dzSpine := nd1.z - nd0.z
			dEnv := nd1.timeEnv - nd0.timeEnv

			de1x, de1y, de1z := e1x1-e1x0, e1y1-e1y0, e1z1-e1z0
			de2x, de2y, de2z := e2x1-e2x0, e2y1-e2y0, e2z1-e2z0

			for iv := 0; iv < vSteps; iv++ {
				vt := vLut[iv]
				fIv := float64(iv)

				// 2D R2 low-discrepancy sub-cell offset: fracS in [0, 1), jy in [-0.5, 0.5)
				fracS := r2U + fIv*0.5698402909980532
				fracS = fracS - math.Floor(fracS)
				jy := r2V + fIv*0.7548776662466927
				jy = jy - math.Floor(jy) - 0.5

				dv := jy * invV
				v := vt.vBase + dv
				sJit := s0 + fracS*invS
				ds := (fracS - 0.5) * 2.0 * math.Pi * invS
				widthEnv := wEnv0 + fracS*dWEnv

				// First-order small-angle interpolation for v and s
				dVArg := 0.68 * math.Pi * dv
				sinVArg := vt.sinVArg + dVArg*vt.cosVArg
				cosVArg := vt.cosVArg - dVArg*vt.sinVArg

				dFoldS := foldFreq * ds
				sinFoldS := sinFoldBase + dFoldS*cosFoldBase
				cosFoldS := cosFoldBase - dFoldS*sinFoldBase

				d2S := 2.0 * ds
				sin2S := sin2SBase + d2S*cos2SBase
				cos2S := cos2SBase - d2S*sin2SBase

				// Sub-cell linearly interpolated spine position & 3D cross-section frame
				spX := nd0.x + fracS*dxSpine
				spY := nd0.y + fracS*dySpine
				spZ := nd0.z + fracS*dzSpine
				timeEnv := nd0.timeEnv + fracS*dEnv

				e1x := e1x0 + fracS*de1x
				e1y := e1y0 + fracS*de1y
				e1z := e1z0 + fracS*de1z
				e2x := e2x0 + fracS*de2x
				e2y := e2y0 + fracS*de2y
				e2z := e2z0 + fracS*de2z

				// Smooth S-shaped cross-sectional organza fold wave (fully continuous in v and s)
				pleatWave := 0.30 * (sinFoldS*cosVArg + cosFoldS*sinVArg)
				curlHook := 0.24 * v * v * (sinVArg*cosVArg)
				u1 := widthEnv * (v + 0.20*sinVArg*cos2S)
				u2 := widthEnv * (0.62*sinVArg*sin2S + pleatWave + curlHook)

				x3 := spX + u1*e1x + u2*e2x
				y3 := spY + u1*e1y + u2*e2y
				z3 := spZ + u1*e1z + u2*e2z

				// Coupled 3D divergence-free silk-smoke billow perturbation
				x3 += 0.095 * vt.billow * math.Sin(2.3*x3-1.6*y3+phi+sheetPhase)
				y3 += 0.095 * vt.billow * math.Cos(2.1*y3+1.8*z3-phi+sheetPhase)
				z3 += 0.105 * math.Sin(2.5*sJit*math.Pi+2.1*v-phi)

				rx, ry, rz := rotate3D(x3, y3, z3)
				denom := camDist - rz
				if denom < 1.3 {
					denom = 1.3
				}
				persp := camDist / denom

				px := cx + rx*projScale*persp
				py := cy + ry*projScale*persp

				// Jewel-like color progression along each veil
				foldCurv := 0.5 + 0.5*(cosFoldS*cosVArg-sinFoldS*sinVArg)
				tCol := common.Clamp01(0.44*sJit + 0.34*foldCurv + 0.22*(0.5+0.5*v))
				lutIdx := int(tCol * float64(lutSize-1))
				rgb := lut[lutIdx]

				sheen := 0.86 + 0.14*foldCurv
				wSample := normWeight * timeEnv * vt.edgeHem * sheen

				splatSample(buf, px, py, rz, rgb[0], rgb[1], rgb[2], wSample)
			}
		}
	}

	normWeight1 := (250000.0 / float64(sSteps1*vSteps1)) * areaScale
	normWeight2 := (195000.0 / float64(sSteps2*vSteps2)) * areaScale
	normWeight3 := (115000.0 / float64(sSteps3*vSteps3)) * areaScale

	var advWG sync.WaitGroup
	for wIdx := 0; wIdx < workers; wIdx++ {
		advWG.Add(1)
		go func(workerID int) {
			defer advWG.Done()
			buf := workerBufs[workerID]

			// Sheet 1: Primary Glacial-Teal / Jade-Emerald / Sea-Glass Sweeping Veil
			renderSmokeSheet(buf, workerID, spine1, sSteps1, vSteps1, vLut1, &sheet1LUT, normWeight1, 0.54, 2.0, 1.30, 0.0)

			// Sheet 2: Counter-Flowing Molten Copper-Amber / Champagne-Gold Veil
			renderSmokeSheet(buf, workerID, spine2, sSteps2, vSteps2, vLut2, &sheet2LUT, normWeight2, 0.48, 2.0, -1.35, 2.10)

			// Sheet 3: Ethereal Sea-Glass Aquamarine & Champagne-Gold Bridging Veil
			renderSmokeSheet(buf, workerID, spine3, sSteps3, vSteps3, vLut3, &sheet3LUT, normWeight3, 0.38, 3.0, 1.20, 4.15)
		}(wIdx)
	}
	advWG.Wait()

	// =========================================================================
	// 4. PARALLEL BUFFER REDUCTION & RESOLUTION-INVARIANT DENSITY NORMALIZATION
	// =========================================================================
	masterBuf := workerBufs[0]
	if workers > 1 {
		var redWG sync.WaitGroup
		chunkPix := (nPix + workers - 1) / workers
		for wIdx := 0; wIdx < workers; wIdx++ {
			p0 := wIdx * chunkPix
			p1 := p0 + chunkPix
			if p0 >= nPix {
				break
			}
			if p1 > nPix {
				p1 = nPix
			}
			redWG.Add(1)
			go func(startIdx, endIdx int) {
				defer redWG.Done()
				start4 := startIdx * 4
				end4 := endIdx * 4
				for k := 1; k < workers; k++ {
					src := workerBufs[k]
					for i := start4; i < end4; i++ {
						masterBuf[i] += src[i]
					}
				}
			}(p0, p1)
		}
		redWG.Wait()
	}

	// Deterministic reference density from active smoke pixels so exposure is consistent
	// across 120x120 test renders and 600x600 full renders without blowing out caustic folds.
	var maxD, sumActive float64
	var countActive int
	for i := 3; i < nPix*4; i += 8 {
		d := masterBuf[i]
		if d > maxD {
			maxD = d
		}
		if d > 0.05 {
			sumActive += d
			countActive++
		}
	}
	refD := maxD * 0.30
	if countActive > 24 {
		meanActive := sumActive / float64(countActive)
		refD = common.Constrain(meanActive*4.20, maxD*0.18, maxD*0.45)
	}
	if refD < 1e-4 {
		refD = 1.0
	}

	// =========================================================================
	// 5. TWO-SCALE SEPARABLE 64-BIT HDR BLOOM (TIGHT CAUSTIC HALO + SMOKE AURA)
	// =========================================================================
	bloomTightR := make([]float64, nPix)
	bloomTightG := make([]float64, nPix)
	bloomTightB := make([]float64, nPix)
	bloomWideR := make([]float64, nPix)
	bloomWideG := make([]float64, nPix)
	bloomWideB := make([]float64, nPix)
	tmpR := make([]float64, nPix)
	tmpG := make([]float64, nPix)
	tmpB := make([]float64, nPix)

	invRefD := 1.0 / refD
	for i := 0; i < nPix; i++ {
		i4 := i * 4
		d := masterBuf[i4+3]
		if d > 0.02 {
			dRatio := d * invRefD
			dSoft := dRatio / (1.0 + 0.11*dRatio)
			glowW := math.Log1p(dSoft * 4.8)
			invD := 1.0 / d
			cR := (masterBuf[i4] * invD) * glowW
			cG := (masterBuf[i4+1] * invD) * glowW
			cB := (masterBuf[i4+2] * invD) * glowW
			bloomTightR[i] = cR
			bloomTightG[i] = cG
			bloomTightB[i] = cB
			bloomWideR[i] = cR
			bloomWideG[i] = cG
			bloomWideB[i] = cB
		}
	}

	var kWeights = [5]float64{0.28, 0.21, 0.11, 0.035, 0.005}
	rowsPerWorker := (h + workers - 1) / workers

	runSeparableBlur := func(bufR, bufG, bufB []float64, step int) {
		var blurWG sync.WaitGroup
		// Horizontal pass
		for wIdx := 0; wIdx < workers; wIdx++ {
			y0 := wIdx * rowsPerWorker
			y1 := y0 + rowsPerWorker
			if y0 >= h {
				break
			}
			if y1 > h {
				y1 = h
			}
			blurWG.Add(1)
			go func(startY, endY int) {
				defer blurWG.Done()
				for y := startY; y < endY; y++ {
					rowOff := y * w
					for x := 0; x < w; x++ {
						idx := rowOff + x
						accR := bufR[idx] * kWeights[0]
						accG := bufG[idx] * kWeights[0]
						accB := bufB[idx] * kWeights[0]
						for tap := 1; tap <= 4; tap++ {
							kw := kWeights[tap]
							dx := tap * step
							xL := x - dx
							if xL < 0 {
								xL = 0
							}
							xR := x + dx
							if xR >= w {
								xR = w - 1
							}
							iL := rowOff + xL
							iR := rowOff + xR
							accR += (bufR[iL] + bufR[iR]) * kw
							accG += (bufG[iL] + bufG[iR]) * kw
							accB += (bufB[iL] + bufB[iR]) * kw
						}
						tmpR[idx] = accR
						tmpG[idx] = accG
						tmpB[idx] = accB
					}
				}
			}(y0, y1)
		}
		blurWG.Wait()

		// Vertical pass
		for wIdx := 0; wIdx < workers; wIdx++ {
			y0 := wIdx * rowsPerWorker
			y1 := y0 + rowsPerWorker
			if y0 >= h {
				break
			}
			if y1 > h {
				y1 = h
			}
			blurWG.Add(1)
			go func(startY, endY int) {
				defer blurWG.Done()
				for y := startY; y < endY; y++ {
					rowOff := y * w
					for x := 0; x < w; x++ {
						idx := rowOff + x
						accR := tmpR[idx] * kWeights[0]
						accG := tmpG[idx] * kWeights[0]
						accB := tmpB[idx] * kWeights[0]
						for tap := 1; tap <= 4; tap++ {
							kw := kWeights[tap]
							dy := tap * step
							yU := y - dy
							if yU < 0 {
								yU = 0
							}
							yD := y + dy
							if yD >= h {
								yD = h - 1
							}
							iU := yU*w + x
							iD := yD*w + x
							accR += (tmpR[iU] + tmpR[iD]) * kw
							accG += (tmpG[iU] + tmpG[iD]) * kw
							accB += (tmpB[iU] + tmpB[iD]) * kw
						}
						bufR[idx] = accR
						bufG[idx] = accG
						bufB[idx] = accB
					}
				}
			}(y0, y1)
		}
		blurWG.Wait()
	}

	stepTight := common.MaxInt(int(math.Round(minDim/320.0)), 1)
	stepWide := common.MaxInt(int(math.Round(minDim/110.0)), 2)
	runSeparableBlur(bloomTightR, bloomTightG, bloomTightB, stepTight)
	runSeparableBlur(bloomWideR, bloomWideG, bloomWideB, stepWide)

	// =========================================================================
	// 6. LOG-DENSITY ACES FILMIC TONE MAPPING OVER VELVET OBSIDIAN DARKROOM VOID
	// =========================================================================
	// Pure Velvet Obsidian darkroom void (#03050B)
	bgR, bgG, bgB, _ := render.ColorToLinearRGB(color.RGBA{R: 3, G: 5, B: 11, A: 255})
	pearlR, pearlG, pearlB, _ := render.ColorToLinearRGB(pearlCore)
	petrolR, petrolG, petrolB, _ := render.ColorToLinearRGB(petrolSapphire)

	kLog := 15.0 * fsv.exposure
	logDenom := math.Log1p(kLog)
	if logDenom < 1e-9 {
		logDenom = 1.0
	}

	acesFilm := func(x float64) float64 {
		if x <= 0 {
			return 0
		}
		num := x * (2.51*x + 0.03)
		den := x*(2.43*x+0.59) + 0.14
		return common.Clamp01(num / den)
	}

	invHalfW := 2.0 / fw
	invHalfH := 2.0 / fh

	var toneWG sync.WaitGroup
	for wIdx := 0; wIdx < workers; wIdx++ {
		y0 := wIdx * rowsPerWorker
		y1 := y0 + rowsPerWorker
		if y0 >= h {
			break
		}
		if y1 > h {
			y1 = h
		}
		toneWG.Add(1)
		go func(startY, endY int) {
			defer toneWG.Done()
			for py := startY; py < endY; py++ {
				ny := (float64(py) + 0.5 - cy) * invHalfH
				rowOff := py * w
				for px := 0; px < w; px++ {
					nx := (float64(px) + 0.5 - cx) * invHalfW
					radSq := nx*nx + ny*ny

					// Velvet obsidian darkroom ground with subtle vignette and deep petrol-sapphire whisper
					vig := 1.0 - 0.34*common.Smoothstep(0.32, 1.65, radSq)
					ambGlow := 0.010 * math.Exp(-1.9*radSq)
					rOut := bgR*vig + petrolR*ambGlow
					gOut := bgG*vig + petrolG*ambGlow
					bOut := bgB*vig + petrolB*ambGlow

					idx := rowOff + px
					i4 := idx * 4
					d := masterBuf[i4+3]

					// Combine tight caustic halo + wide atmospheric smoke aura
					bR := (0.16*bloomTightR[idx] + 0.075*bloomWideR[idx]) * fsv.exposure
					bG := (0.16*bloomTightG[idx] + 0.075*bloomWideG[idx]) * fsv.exposure
					bB := (0.16*bloomTightB[idx] + 0.075*bloomWideB[idx]) * fsv.exposure

					if d > 1e-6 {
						invD := 1.0 / d
						cR := masterBuf[i4] * invD
						cG := masterBuf[i4+1] * invD
						cB := masterBuf[i4+2] * invD

						dRatio := (d * invRefD) * fsv.exposure
						// Smooth shoulder compression keeps sheer smoke interiors transparent while caustics sing
						dSoft := dRatio / (1.0 + 0.11*dRatio)
						logInt := math.Log1p(kLog*dSoft) / logDenom

						// Diaphanous sheer smoke interior preserving vivid jewel hue (no milky white washout)
						// + razor-sharp incandescent caustic fold ridges strictly where logInt > 0.72
						veilIntensity := math.Pow(common.Clamp01(logInt), 0.96) * 1.42
						causticSurge := math.Pow(math.Max(logInt-0.72, 0.0)/0.28, 2.35) * 1.28

						hdrR := cR*veilIntensity + bR
						hdrG := cG*veilIntensity + bG
						hdrB := cB*veilIntensity + bB

						// Retain rich saturated jewel tint even on razor-thin caustic crests
						if causticSurge > 0 {
							coreMix := common.Clamp01(causticSurge * 0.36)
							tintR := 0.24*pearlR + 0.76*cR
							tintG := 0.24*pearlG + 0.76*cG
							tintB := 0.24*pearlB + 0.76*cB
							hdrR = hdrR*(1.0+0.34*causticSurge) + tintR*coreMix*0.95
							hdrG = hdrG*(1.0+0.34*causticSurge) + tintG*coreMix*0.95
							hdrB = hdrB*(1.0+0.34*causticSurge) + tintB*coreMix*0.95
						}

						rOut += hdrR
						gOut += hdrG
						bOut += hdrB
					} else {
						rOut += bR
						gOut += bG
						bOut += bB
					}

					rTone := acesFilm(rOut)
					gTone := acesFilm(gOut)
					bTone := acesFilm(bOut)

					// Filmic vibrance lift preserving deep blacks & crisp highlights while keeping jewel hues radiant
					luma := 0.2126*rTone + 0.7152*gTone + 0.0722*bTone
					maxC := math.Max(rTone, math.Max(gTone, bTone))
					minC := math.Min(rTone, math.Min(gTone, bTone))
					sat := 0.0
					if maxC > 1e-6 {
						sat = (maxC - minC) / maxC
					}
					vibBoost := 1.0 + 0.42*(1.0-0.48*sat)*common.Smoothstep(0.02, 0.24, luma)*(1.0-0.38*common.Smoothstep(0.78, 0.99, luma))
					rFinal := common.Clamp01(luma + (rTone-luma)*vibBoost)
					gFinal := common.Clamp01(luma + (gTone-luma)*vibBoost)
					bFinal := common.Clamp01(luma + (bTone-luma)*vibBoost)

					rc.SetPixelLinear(
						px,
						py,
						rFinal,
						gFinal,
						bFinal,
						1.0,
					)
				}
			}
		}(y0, y1)
	}
	toneWG.Wait()

	c.MergeRenderCanvas(rc)
}
