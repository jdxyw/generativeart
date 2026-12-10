package render

import (
	"image/color"
	"math"

	"github.com/jdxyw/generativeart/common"
)

// =============================================================================
// Part XII: 3D/2.5D Fractal Macro-Relief, Holomorphic SAC/TIA/DEM,
// Kleinian Botryoids, Advected Worley Crusts & Vogel Tilt-Shift Bokeh Engine
// =============================================================================

// HolomorphicFractalSample records multi-metric smooth escape and interior invariants
// for holomorphic dynamical systems z_{n+1} = f(z_n, c).
type HolomorphicFractalSample struct {
	Escaped      bool
	Iter         int
	SmoothIter   float64 // Renormalized C^1 continuous escape iteration nu
	LogDEM       float64 // -log(DEM) boundary filamentary density (higher = closer to fractal boundary)
	DEM          float64 // Analytical Euclidean distance estimate to the Julia/Mandelbrot boundary
	StripeAvg    float64 // Jorma Jokela C^1 Stripe Average Coloring (SAC) in [0, 1] — zero band seams
	TriIneqAvg   float64 // Kerry Mitchell C^1 Triangle Inequality Average (TIA) in [0, 1]
	CurvatureAvg float64 // Smooth orbital turn-angle curvature average in [0, 1]
	TrapDist     float64 // Minimum distance to geometric orbit trap (point + ring)
	TrapAngle    float64 // Orbital phase angle at closest trap approach in [-pi, pi]
	InteriorPot  float64 // Smooth interior orbital energy for non-escaping vortex basins in [0, 1]
}

// HolomorphicFractalConfig configures EvalHolomorphicJulia and EvalHolomorphicMandelbrot.
type HolomorphicFractalConfig struct {
	MaxIter     int
	StripeFreq  float64 // Angular frequency for Stripe Average Coloring (e.g. 3.0..8.0)
	StripePhase float64 // Periodic phase offset in radians (e.g. phi for seamless 360° loops)
	TrapCenterR float64 // Real coordinate of geometric orbit trap center
	TrapCenterI float64 // Imaginary coordinate of geometric orbit trap center
	TrapRadius  float64 // Ring radius of orbit trap (e.g. 0.35)
}

// DefaultHolomorphicFractalConfig returns balanced defaults for silky SAC/TIA relief fractals.
func DefaultHolomorphicFractalConfig() HolomorphicFractalConfig {
	return HolomorphicFractalConfig{
		MaxIter:     96,
		StripeFreq:  4.0,
		StripePhase: 0.0,
		TrapCenterR: 0.0,
		TrapCenterI: 0.0,
		TrapRadius:  0.42,
	}
}

func wrapTwoPi(rad float64) float64 {
	u := rad / (2.0 * math.Pi)
	u = u - math.Floor(u)
	return u * (2.0 * math.Pi)
}

// EvalHolomorphicJulia evaluates z_{n+1} = z_n^2 + c + perturb * z_n / (z_n^2 + pole)
// (when perturb == 0, pure quadratic Julia z^2 + c) and computes band-free Stripe Average (SAC),
// Triangle Inequality Average (TIA), Curvature Average, Analytical DEM, and Orbit-Trap metrics.
func EvalHolomorphicJulia(zRe, zIm, cRe, cIm, perturbRe, perturbIm float64, cfg HolomorphicFractalConfig) HolomorphicFractalSample {
	maxIter := cfg.MaxIter
	if maxIter < 16 {
		maxIter = 64
	}
	stripeFreq := cfg.StripeFreq
	if stripeFreq <= 0 {
		stripeFreq = 4.0
	}
	stripePhase := wrapTwoPi(cfg.StripePhase)

	const bailoutR2 = 65536.0 // R = 256 -> asymptotic renormalization error < 1e-5
	const logBailout = 5.545177444479562 // ln(256)
	const invLn2 = 1.4426950408889634

	zr, zi := zRe, zIm
	dzr, dzi := 1.0, 0.0
	prevZr, prevZi := zr, zi

	cMag := math.Hypot(cRe, cIm)
	hasPerturb := (perturbRe*perturbRe + perturbIm*perturbIm) > 1e-16

	var sacSum, prevSacSum float64
	var tiaSum, prevTiaSum float64
	var curvSum, prevCurvSum float64
	var prevArg float64
	hasPrevArg := false

	minTrap := 1e9
	trapAng := 0.0
	var interiorAcc float64

	escaped := false
	escIter := maxIter
	var r2 float64

	for n := 1; n <= maxIter; n++ {
		prevR2 := zr*zr + zi*zi

		// Derivative update: dz_{n} = 2*z_{n-1}*dz_{n-1} (+ perturbation derivative if enabled)
		// Compute new z = z^2 + c (+ small rational perturbation if active)
		z2r := zr*zr - zi*zi
		z2i := 2.0 * zr * zi

		var pValR, pValI float64
		var dpR, dpI float64
		if hasPerturb {
			// Smooth rational Mobius-like perturbation p * z / (z^2 + 1.35)
			denR := z2r + 1.35
			denI := z2i
			denMag2 := denR*denR + denI*denI + 1e-9
			invDen := 1.0 / denMag2
			// num = p * z
			numR := perturbRe*zr - perturbIm*zi
			numI := perturbRe*zi + perturbIm*zr
			pValR = (numR*denR + numI*denI) * invDen
			pValI = (numI*denR - numR*denI) * invDen

			// Derivative of p * z / (z^2 + 1.35) = p * (1.35 - z^2) / (z^2 + 1.35)^2
			dNumR := 1.35 - z2r
			dNumI := -z2i
			den2R := denR*denR - denI*denI
			den2I := 2.0 * denR * denI
			invDen4 := invDen * invDen
			qR := (dNumR*den2R + dNumI*den2I) * invDen4
			qI := (dNumI*den2R - dNumR*den2I) * invDen4
			dpR = perturbRe*qR - perturbIm*qI
			dpI = perturbRe*qI + perturbIm*qR
		}

		// f'(z) = 2*z + dp
		fxR := 2.0*zr + dpR
		fxI := 2.0*zi + dpI
		ndzr := fxR*dzr - fxI*dzi
		ndzi := fxR*dzi + fxI*dzr
		dzr, dzi = ndzr, ndzi

		nzr := z2r + cRe + pValR
		nzi := z2i + cIm + pValI
		prevZr, prevZi = zr, zi
		zr, zi = nzr, nzi

		r2 = zr*zr + zi*zi
		rMag := math.Sqrt(r2)

		// Orbit trap (point + pearl ring)
		tr := zr - cfg.TrapCenterR
		ti := zi - cfg.TrapCenterI
		dPt := math.Hypot(tr, ti)
		dRing := math.Abs(dPt - cfg.TrapRadius)
		dComb := math.Min(dPt, dRing)
		if dComb < minTrap {
			minTrap = dComb
			trapAng = math.Atan2(ti, tr)
		}

		// Stripe Average addend
		arg := math.Atan2(zi, zr)
		stripeAdd := 0.5 + 0.5*math.Sin(stripeFreq*arg+stripePhase)
		prevSacSum = sacSum
		sacSum += stripeAdd

		// Triangle Inequality Average addend
		effCMag := cMag + math.Hypot(pValR, pValI)
		lowB := math.Abs(prevR2 - effCMag)
		highB := prevR2 + effCMag
		tiaAdd := 0.5
		if highB-lowB > 1e-11 {
			tiaAdd = common.Clamp01((rMag - lowB) / (highB - lowB))
		}
		prevTiaSum = tiaSum
		tiaSum += tiaAdd

		// Orbital turn-angle curvature addend
		stepDx := zr - prevZr
		stepDy := zi - prevZi
		stepArg := math.Atan2(stepDy, stepDx)
		curvAdd := 0.5
		if hasPrevArg {
			dAng := stepArg - prevArg
			for dAng > math.Pi {
				dAng -= 2.0 * math.Pi
			}
			for dAng < -math.Pi {
				dAng += 2.0 * math.Pi
			}
			curvAdd = math.Abs(dAng) / math.Pi
		}
		prevArg = stepArg
		hasPrevArg = true
		prevCurvSum = curvSum
		curvSum += curvAdd

		interiorAcc += math.Exp(-1.6 * rMag)

		if r2 > bailoutR2 {
			escaped = true
			escIter = n
			break
		}
	}

	var out HolomorphicFractalSample
	out.Escaped = escaped
	out.Iter = escIter
	out.TrapDist = minTrap
	out.TrapAngle = trapAng

	if !escaped {
		invN := 1.0 / float64(maxIter)
		out.SmoothIter = float64(maxIter)
		out.StripeAvg = sacSum * invN
		out.TriIneqAvg = tiaSum * invN
		out.CurvatureAvg = curvSum * invN
		out.InteriorPot = common.Clamp01(interiorAcc * invN * 2.2)
		out.DEM = 0.0
		out.LogDEM = 12.0
		return out
	}

	// Smooth renormalization & Jorma Jokela C^1 fractional interpolation (zero band seams!)
	logZn := 0.5 * math.Log(math.Max(r2, 1.000001))
	frac := common.Clamp01(1.0 + math.Log(logBailout/logZn)*invLn2)
	// Cubic Hermite smoothing of frac removes residual second-derivative kinks
	fracSmooth := frac * frac * (3.0 - 2.0*frac)

	out.SmoothIter = float64(escIter) - 1.0 + frac

	if escIter > 1 {
		avgCurrS := sacSum / float64(escIter)
		avgPrevS := prevSacSum / float64(escIter-1)
		out.StripeAvg = avgPrevS*(1.0-fracSmooth) + avgCurrS*fracSmooth

		avgCurrT := tiaSum / float64(escIter)
		avgPrevT := prevTiaSum / float64(escIter-1)
		out.TriIneqAvg = avgPrevT*(1.0-fracSmooth) + avgCurrT*fracSmooth

		avgCurrC := curvSum / float64(escIter)
		avgPrevC := prevCurvSum / float64(escIter-1)
		out.CurvatureAvg = avgPrevC*(1.0-fracSmooth) + avgCurrC*fracSmooth
	} else {
		out.StripeAvg = sacSum
		out.TriIneqAvg = tiaSum
		out.CurvatureAvg = curvSum
	}

	rMag := math.Sqrt(r2)
	dzMag := math.Hypot(dzr, dzi)
	dem := 0.5 * rMag * math.Log(math.Max(rMag, 1.0001)) / math.Max(dzMag, 1e-12)
	out.DEM = dem
	out.LogDEM = common.Constrain(-math.Log(math.Max(dem, 1e-8)), 0.0, 16.0)
	return out
}

// EvalHolomorphicMandelbrot evaluates z_{n+1} = z_n^2 + c from z_0 = zSeed with running c-derivative
// dz_{n+1} = 2*z_n*dz_n + 1, returning the same band-free SAC, TIA, DEM, and Orbit-Trap metrics.
func EvalHolomorphicMandelbrot(cRe, cIm, zSeedRe, zSeedIm float64, cfg HolomorphicFractalConfig) HolomorphicFractalSample {
	maxIter := cfg.MaxIter
	if maxIter < 16 {
		maxIter = 64
	}
	stripeFreq := cfg.StripeFreq
	if stripeFreq <= 0 {
		stripeFreq = 4.0
	}
	stripePhase := wrapTwoPi(cfg.StripePhase)

	const bailoutR2 = 65536.0
	const logBailout = 5.545177444479562
	const invLn2 = 1.4426950408889634

	zr, zi := zSeedRe, zSeedIm
	dzr, dzi := 0.0, 0.0
	cMag := math.Hypot(cRe, cIm)

	var sacSum, prevSacSum float64
	var tiaSum, prevTiaSum float64
	var curvSum, prevCurvSum float64
	var prevArg float64
	hasPrevArg := false

	minTrap := 1e9
	trapAng := 0.0
	var interiorAcc float64

	escaped := false
	escIter := maxIter
	var r2 float64

	for n := 1; n <= maxIter; n++ {
		prevZr, prevZi := zr, zi
		prevR2 := zr*zr + zi*zi

		// Running derivative wrt c: dz = 2*z*dz + 1
		ndzr := 2.0*(zr*dzr-zi*dzi) + 1.0
		ndzi := 2.0 * (zr*dzi + zi*dzr)
		dzr, dzi = ndzr, ndzi

		nzr := zr*zr - zi*zi + cRe
		nzi := 2.0*zr*zi + cIm
		zr, zi = nzr, nzi

		r2 = zr*zr + zi*zi
		rMag := math.Sqrt(r2)

		tr := zr - cfg.TrapCenterR
		ti := zi - cfg.TrapCenterI
		dPt := math.Hypot(tr, ti)
		dRing := math.Abs(dPt - cfg.TrapRadius)
		dComb := math.Min(dPt, dRing)
		if dComb < minTrap {
			minTrap = dComb
			trapAng = math.Atan2(ti, tr)
		}

		arg := math.Atan2(zi, zr)
		prevSacSum = sacSum
		sacSum += 0.5 + 0.5*math.Sin(stripeFreq*arg+stripePhase)

		lowB := math.Abs(prevR2 - cMag)
		highB := prevR2 + cMag
		tiaAdd := 0.5
		if highB-lowB > 1e-11 {
			tiaAdd = common.Clamp01((rMag - lowB) / (highB - lowB))
		}
		prevTiaSum = tiaSum
		tiaSum += tiaAdd

		stepArg := math.Atan2(zi-prevZi, zr-prevZr)
		curvAdd := 0.5
		if hasPrevArg {
			dAng := stepArg - prevArg
			for dAng > math.Pi {
				dAng -= 2.0 * math.Pi
			}
			for dAng < -math.Pi {
				dAng += 2.0 * math.Pi
			}
			curvAdd = math.Abs(dAng) / math.Pi
		}
		prevArg = stepArg
		hasPrevArg = true
		prevCurvSum = curvSum
		curvSum += curvAdd

		interiorAcc += math.Exp(-1.5 * rMag)

		if r2 > bailoutR2 {
			escaped = true
			escIter = n
			break
		}
	}

	var out HolomorphicFractalSample
	out.Escaped = escaped
	out.Iter = escIter
	out.TrapDist = minTrap
	out.TrapAngle = trapAng

	if !escaped {
		invN := 1.0 / float64(maxIter)
		out.SmoothIter = float64(maxIter)
		out.StripeAvg = sacSum * invN
		out.TriIneqAvg = tiaSum * invN
		out.CurvatureAvg = curvSum * invN
		out.InteriorPot = common.Clamp01(interiorAcc * invN * 2.2)
		out.DEM = 0.0
		out.LogDEM = 12.0
		return out
	}

	logZn := 0.5 * math.Log(math.Max(r2, 1.000001))
	frac := common.Clamp01(1.0 + math.Log(logBailout/logZn)*invLn2)
	fracSmooth := frac * frac * (3.0 - 2.0*frac)

	out.SmoothIter = float64(escIter) - 1.0 + frac
	if escIter > 1 {
		out.StripeAvg = (prevSacSum/float64(escIter-1))*(1.0-fracSmooth) + (sacSum/float64(escIter))*fracSmooth
		out.TriIneqAvg = (prevTiaSum/float64(escIter-1))*(1.0-fracSmooth) + (tiaSum/float64(escIter))*fracSmooth
		out.CurvatureAvg = (prevCurvSum/float64(escIter-1))*(1.0-fracSmooth) + (curvSum/float64(escIter))*fracSmooth
	} else {
		out.StripeAvg = sacSum
		out.TriIneqAvg = tiaSum
		out.CurvatureAvg = curvSum
	}

	rMag := math.Sqrt(r2)
	dzMag := math.Hypot(dzr, dzi)
	dem := 0.5 * rMag * math.Log(math.Max(rMag, 1.0001)) / math.Max(dzMag, 1e-12)
	out.DEM = dem
	out.LogDEM = common.Constrain(-math.Log(math.Max(dem, 1e-8)), 0.0, 16.0)
	return out
}

// =============================================================================
// 2. Kleinian / Mandelbox Sphere-Inversion Botryoidal & Stratified Terraces
// =============================================================================

// KleinianBotryoidSample captures 3D conformal box-fold + sphere-inversion invariants
// for generating botryoidal mineral chalcedony clusters, coral reefs & Apollonian pearls.
type KleinianBotryoidSample struct {
	DE           float64 // Distance estimate to the folded Kleinian/Mandelbox surface
	SphereTrap   float64 // Minimum spherical shell orbit-trap distance (forms rounded botryoidal domes)
	BubbleDome   float64 // Smooth hemispherical pearl/botryoid height in [0, 1]
	FoldEnergy   float64 // Normalized conformal inversion accumulation in [0, 1]
	OrbitPhase   float64 // Angular coloring phase in [0, 1]
}

// EvalKleinianBotryoid3D evaluates an iterative 3D box-fold + spherical-inversion fractal
// around p, producing multi-scale rounded botryoidal mineral clusters and broccoli-like fractal reefs.
func EvalKleinianBotryoid3D(p, shift Vec3, scale, minRad2, fixedRad2, foldLimit float64, iters int) KleinianBotryoidSample {
	if iters < 3 {
		iters = 8
	}
	if minRad2 <= 1e-4 {
		minRad2 = 0.28
	}
	if fixedRad2 <= minRad2 {
		fixedRad2 = 1.05
	}
	if foldLimit <= 0.1 {
		foldLimit = 1.0
	}

	q := p
	dr := 1.0
	minSphere := 1e9
	foldAcc := 0.0
	invRatio := fixedRad2 / minRad2

	for i := 0; i < iters; i++ {
		// Smooth C^1-softened box fold so botryoidal domes stay rounded rather than sharp cubes
		if q.X > foldLimit {
			q.X = 2.0*foldLimit - q.X
		} else if q.X < -foldLimit {
			q.X = -2.0*foldLimit - q.X
		}
		if q.Y > foldLimit {
			q.Y = 2.0*foldLimit - q.Y
		} else if q.Y < -foldLimit {
			q.Y = -2.0*foldLimit - q.Y
		}
		if q.Z > foldLimit {
			q.Z = 2.0*foldLimit - q.Z
		} else if q.Z < -foldLimit {
			q.Z = -2.0*foldLimit - q.Z
		}

		r2 := q.X*q.X + q.Y*q.Y + q.Z*q.Z
		r := math.Sqrt(r2)
		dShell := math.Abs(r-0.72*foldLimit) / math.Max(dr, 1.0)
		if dShell < minSphere {
			minSphere = dShell
		}

		if r2 < minRad2 {
			q = q.Scale(invRatio)
			dr *= invRatio
			foldAcc += 1.0
		} else if r2 < fixedRad2 {
			factor := fixedRad2 / r2
			q = q.Scale(factor)
			dr *= factor
			foldAcc += (fixedRad2 - r2) / (fixedRad2 - minRad2)
		}

		q = q.Scale(scale).Add(shift)
		dr = dr*math.Abs(scale) + 1.0
	}

	qLen := q.Len()
	de := qLen / math.Max(dr, 1e-6)
	domeU := common.Clamp01(1.0 - minSphere*7.5)
	bubbleDome := math.Sqrt(math.Max(0.0, 1.0-(1.0-domeU)*(1.0-domeU))) * domeU
	phase := 0.5 + 0.5*math.Sin(math.Atan2(q.Y, q.X)*2.0+q.Z*1.5)

	return KleinianBotryoidSample{
		DE:         de,
		SphereTrap: minSphere,
		BubbleDome: bubbleDome,
		FoldEnergy: common.Clamp01(foldAcc / float64(iters)),
		OrbitPhase: phase,
	}
}

// TerracedStrataHeight transforms a continuous elevation h into beveled geological / malachite
// mineral terraces with frequency strataFreq and riser steepness sharpness in [0, 1],
// returning (terracedHeight, fractionalStratumPhase, riserLipMask).
func TerracedStrataHeight(h, strataFreq, sharpness float64) (terracedH, fracPhase, riserMask float64) {
	if strataFreq <= 0.1 {
		strataFreq = 8.0
	}
	sharp := common.Constrain(sharpness, 0.05, 0.96)
	scaled := h * strataFreq
	fl := math.Floor(scaled)
	fr := scaled - fl

	// Smooth beveled riser transition centered at fr = 0.5 so normals catch lush specular highlights
	halfTransition := 0.5 * (1.0 - sharp*0.86)
	stepVal := common.Smoothstep(0.5-halfTransition, 0.5+halfTransition, fr)
	terracedH = (fl + stepVal) / strataFreq
	fracPhase = fr
	// Riser lip peaks along the steep cliff transition
	riserMask = math.Exp(-math.Pow((fr-0.5)/math.Max(halfTransition*1.15, 0.04), 2.0))
	return terracedH, fracPhase, riserMask
}

// =============================================================================
// 3. Deterministic Worley Cellular Crusts & Divergence-Free Curl Advection
// =============================================================================

// WorleyCellSample holds 2D cellular distances and cell identity for Rayleigh-Benard
// acrylic pour lacing, oxidized mineral bubble pits, and packed pearl basins.
type WorleyCellSample struct {
	F1       float64 // Nearest cell feature distance
	F2       float64 // Second-nearest cell feature distance
	EdgeDist float64 // Membrane/wall distance F2 - F1 (0 on Voronoi ridge)
	CellHash float64 // Deterministic per-cell random value in [0, 1)
	LocalDX  float64 // Vector from nearest feature center to query point (X)
	LocalDY  float64 // Vector from nearest feature center to query point (Y)
}

func worleyHash2D(ix, iy int, seed uint64) uint64 {
	h := seed ^ (uint64(uint32(ix)) * 0x9e3779b97f4a7c15) ^ (uint64(uint32(iy)) * 0xbf58476d1ce4e5b9)
	h = (h ^ (h >> 30)) * 0xbf58476d1ce4e5b9
	h = (h ^ (h >> 27)) * 0x94d049bb133111eb
	return h ^ (h >> 31)
}

// EvalWorleyCellular2D evaluates a 2D jittered Worley cellular diagram with cell feature
// distances F1, F2, membrane wall width F2 - F1, and local offset from cell center.
func EvalWorleyCellular2D(x, y, jitter float64, seed uint64) WorleyCellSample {
	jit := common.Constrain(jitter, 0.0, 1.0)
	ix := int(math.Floor(x))
	iy := int(math.Floor(y))

	f1 := 1e9
	f2 := 1e9
	var bestHash float64
	var bestDX, bestDY float64

	const inv53 = 1.0 / float64(uint64(1)<<53)

	for dy := -1; dy <= 1; dy++ {
		cy := iy + dy
		for dx := -1; dx <= 1; dx++ {
			cx := ix + dx
			h1 := worleyHash2D(cx, cy, seed)
			h2 := worleyHash2D(cx, cy, seed^0x517cc1b727220a95)
			h3 := worleyHash2D(cx, cy, seed^0x94d049bb133111eb)

			rx := float64(h1>>11) * inv53
			ry := float64(h2>>11) * inv53

			px := float64(cx) + 0.5 + jit*(rx-0.5)
			py := float64(cy) + 0.5 + jit*(ry-0.5)

			vx := x - px
			vy := y - py
			d := math.Hypot(vx, vy)

			if d < f1 {
				f2 = f1
				f1 = d
				bestHash = float64(h3>>11) * inv53
				bestDX = vx
				bestDY = vy
			} else if d < f2 {
				f2 = d
			}
		}
	}

	return WorleyCellSample{
		F1:       f1,
		F2:       f2,
		EdgeDist: f2 - f1,
		CellHash: bestHash,
		LocalDX:  bestDX,
		LocalDY:  bestDY,
	}
}

// AdvectCurlFieldRK2 performs multi-step divergence-free backward Lagrangian advection
// through a 3-octave periodic Perlin curl-noise streamfunction (strictly periodic in phi),
// returning advected coordinates (ax, ay), accumulated shear stretch, and stream potential.
func AdvectCurlFieldRK2(ne *common.NoiseEngine, x, y, baseFreq, stepDt, phi float64, steps int) (ax, ay, stretch, psiVal float64) {
	if steps < 1 {
		return x, y, 0.0, 0.0
	}
	phi = wrapTwoPi(phi)
	ox := 0.22 * math.Cos(phi)
	oy := 0.22 * math.Sin(phi)
	ox2 := -0.16 * math.Sin(phi)
	oy2 := 0.16 * math.Cos(phi)

	evalPsiAndVel := func(px, py float64) (psi, vx, vy float64) {
		const eps = 1e-3
		evalPsi := func(qx, qy float64) float64 {
			u1, v1 := qx*baseFreq+ox, qy*baseFreq+oy
			u2, v2 := qx*baseFreq*2.05+ox2+3.7, qy*baseFreq*2.05+oy2-2.3
			u3, v3 := qx*baseFreq*4.15-ox+7.1, qy*baseFreq*4.15+oy+5.9
			return 0.62*ne.Perlin2D(u1, v1) + 0.26*ne.Perlin2D(u2, v2) + 0.12*ne.Perlin2D(u3, v3)
		}
		p0 := evalPsi(px, py)
		dPsiDx := (evalPsi(px+eps, py) - evalPsi(px-eps, py)) / (2.0 * eps)
		dPsiDy := (evalPsi(px, py+eps) - evalPsi(px, py-eps)) / (2.0 * eps)
		return p0, dPsiDy, -dPsiDx
	}

	ax, ay = x, y
	for s := 0; s < steps; s++ {
		psi0, vx0, vy0 := evalPsiAndVel(ax, ay)
		psiVal = psi0
		mx := ax - 0.5*stepDt*vx0
		my := ay - 0.5*stepDt*vy0
		_, vx1, vy1 := evalPsiAndVel(mx, my)
		ax -= stepDt * vx1
		ay -= stepDt * vy1
		stretch += math.Hypot(vx1, vy1) * math.Abs(stepDt)
	}
	return ax, ay, stretch, psiVal
}

// =============================================================================
// 4. Physical 2.5D/3D Macro-Photographic Relief Shader & Vogel Tilt-Shift Bokeh
// =============================================================================

// MacroLightingConfig configures the physical studio macro lighting, HBAO, soft shadows,
// subsurface scattering (SSS), pearlescent iridescence, and Vogel disk tilt-shift bokeh.
type MacroLightingConfig struct {
	HeightScale    float64    // Elevation-to-pixel slope multiplier (e.g. 28.0..95.0)
	KeyDir         Vec3       // Normalized direction TO the key light (e.g. V3(-0.52, -0.48, 0.706))
	KeyColor       color.RGBA // Warm studio key light color
	KeyIntensity   float64    // Key directional radiance multiplier (e.g. 1.35)
	SkyColor       color.RGBA // Cool overhead sky hemisphere fill color
	SkyIntensity   float64    // Sky ambient fill multiplier (e.g. 0.48)
	RimColor       color.RGBA // Opposite grazing rim / bounce fill color
	RimIntensity   float64    // Rim fill intensity (e.g. 0.28)
	AORadiusPx     float64    // Maximum HBAO horizon search radius in output pixels (e.g. 22.0)
	AOStrength     float64    // Crevice ambient occlusion strength in [0, 1.5] (e.g. 0.92)
	ShadowDistPx   float64    // Soft ray-stepped directional shadow reach in output pixels (e.g. 38.0)
	ShadowStrength float64    // Direct sun shadow strength in [0, 1] (e.g. 0.68)
	ShadowSoftness float64    // Penumbra softness cone factor (e.g. 0.32)
	SSSColor       color.RGBA // Translucent jade / coral / nacre subsurface scattering tint
	SSSStrength    float64    // Global subsurface scattering multiplier (e.g. 0.55)
	FocusZ         float64    // In-focus elevation plane Z in [0, 1]
	TiltX          float64    // Optional Scheimpflug tilt-shift focus gradient along X
	TiltY          float64    // Optional Scheimpflug tilt-shift focus gradient along Y
	DoFStrength    float64    // Depth-of-field defocus sensitivity (0 disables bokeh)
	MaxCoCPx       float64    // Maximum circle-of-confusion blur radius in pixels (e.g. 6.5)
	Exposure       float64    // Pre-ACES linear exposure multiplier (e.g. 1.08)
	Vibrance       float64    // Post-ACES jewel vibrance preservation in [0, 0.6] (e.g. 0.22)
}

// DefaultMacroLightingConfig returns balanced macro-lens studio defaults.
func DefaultMacroLightingConfig() MacroLightingConfig {
	return MacroLightingConfig{
		HeightScale:    48.0,
		KeyDir:         V3(-0.52, -0.46, 0.719).Normalize(),
		KeyColor:       color.RGBA{R: 255, G: 244, B: 224, A: 255},
		KeyIntensity:   1.38,
		SkyColor:       color.RGBA{R: 184, G: 212, B: 246, A: 255},
		SkyIntensity:   0.46,
		RimColor:       color.RGBA{R: 248, G: 196, B: 148, A: 255},
		RimIntensity:   0.26,
		AORadiusPx:     22.0,
		AOStrength:     0.92,
		ShadowDistPx:   38.0,
		ShadowStrength: 0.65,
		ShadowSoftness: 0.32,
		SSSColor:       color.RGBA{R: 255, G: 226, B: 186, A: 255},
		SSSStrength:    0.48,
		FocusZ:         0.52,
		TiltX:          0.0,
		TiltY:          0.16,
		DoFStrength:    1.15,
		MaxCoCPx:       5.5,
		Exposure:       1.06,
		Vibrance:       0.20,
	}
}

// MacroReliefBuffer stores supersampled 2.5D/3D heightfield & physical material channels
// for high-precision macro-photographic fractal rendering.
type MacroReliefBuffer struct {
	OutW         int
	OutH         int
	Supersample  int
	SW           int
	SH           int
	Z            []float64
	AlbR         []float64
	AlbG         []float64
	AlbB         []float64
	Roughness    []float64
	SSS          []float64
	Pearlescence []float64
}

// NewMacroReliefBuffer allocates a MacroReliefBuffer for an outW x outH output canvas
// with supersample factor ss (1 or 2). Using ss = 2 renders geometry/normals/AO at 2x resolution!
func NewMacroReliefBuffer(outW, outH, supersample int) *MacroReliefBuffer {
	if supersample < 1 {
		supersample = 1
	}
	if supersample > 2 {
		supersample = 2
	}
	sw := outW * supersample
	sh := outH * supersample
	n := sw * sh
	b := &MacroReliefBuffer{
		OutW:         outW,
		OutH:         outH,
		Supersample:  supersample,
		SW:           sw,
		SH:           sh,
		Z:            make([]float64, n),
		AlbR:         make([]float64, n),
		AlbG:         make([]float64, n),
		AlbB:         make([]float64, n),
		Roughness:    make([]float64, n),
		SSS:          make([]float64, n),
		Pearlescence: make([]float64, n),
	}
	for i := 0; i < n; i++ {
		b.Roughness[i] = 0.45
	}
	return b
}

// SetSample writes height, sRGB color, roughness [0.05..1], SSS [0..1], and pearlescence [0..1]
// at supersampled grid coordinate (sx, sy) with zero heap allocations.
func (b *MacroReliefBuffer) SetSample(sx, sy int, z float64, albedo color.RGBA, roughness, sss, pearlescence float64) {
	if sx < 0 || sx >= b.SW || sy < 0 || sy >= b.SH {
		return
	}
	idx := sy*b.SW + sx
	b.Z[idx] = z
	b.AlbR[idx] = SRGB8ToLinear(albedo.R)
	b.AlbG[idx] = SRGB8ToLinear(albedo.G)
	b.AlbB[idx] = SRGB8ToLinear(albedo.B)
	b.Roughness[idx] = common.Constrain(roughness, 0.05, 1.0)
	b.SSS[idx] = common.Clamp01(sss)
	b.Pearlescence[idx] = common.Clamp01(pearlescence)
}

// SetSampleLinear writes height, linear RGB albedo, roughness, SSS, and pearlescence at (sx, sy).
func (b *MacroReliefBuffer) SetSampleLinear(sx, sy int, z, rLin, gLin, bLin, roughness, sss, pearlescence float64) {
	if sx < 0 || sx >= b.SW || sy < 0 || sy >= b.SH {
		return
	}
	idx := sy*b.SW + sx
	b.Z[idx] = z
	b.AlbR[idx] = common.Clamp01(rLin)
	b.AlbG[idx] = common.Clamp01(gLin)
	b.AlbB[idx] = common.Clamp01(bLin)
	b.Roughness[idx] = common.Constrain(roughness, 0.05, 1.0)
	b.SSS[idx] = common.Clamp01(sss)
	b.Pearlescence[idx] = common.Clamp01(pearlescence)
}

// bilinearZ samples the supersampled heightfield Z smoothly at floating-point subgrid coords.
func (b *MacroReliefBuffer) bilinearZ(fx, fy float64) float64 {
	if fx <= 0 {
		fx = 0
	} else if fx >= float64(b.SW-1) {
		fx = float64(b.SW - 1) - 1e-6
	}
	if fy <= 0 {
		fy = 0
	} else if fy >= float64(b.SH-1) {
		fy = float64(b.SH - 1) - 1e-6
	}
	x0 := int(fx)
	y0 := int(fy)
	x1 := x0 + 1
	if x1 >= b.SW {
		x1 = b.SW - 1
	}
	y1 := y0 + 1
	if y1 >= b.SH {
		y1 = b.SH - 1
	}
	tx := fx - float64(x0)
	ty := fy - float64(y0)
	row0 := y0 * b.SW
	row1 := y1 * b.SW
	z00 := b.Z[row0+x0]
	z10 := b.Z[row0+x1]
	z01 := b.Z[row1+x0]
	z11 := b.Z[row1+x1]
	return (z00*(1.0-tx)+z10*tx)*(1.0-ty) + (z01*(1.0-tx)+z11*tx)*ty
}

// ShadeToCanvas executes physical Scharr normal reconstruction, 8-direction HBAO with chromatic
// inter-reflection, soft ray-stepped penumbra shadows, GGX + SSS + pearlescent shading,
// 2x2 supersample resolve, 24-tap Vogel golden-angle tilt-shift bokeh, and ACES tone mapping.
func (b *MacroReliefBuffer) ShadeToCanvas(rc *Canvas, cfg MacroLightingConfig) {
	if b == nil || rc == nil || b.OutW <= 0 || b.OutH <= 0 {
		return
	}

	sw, sh := b.SW, b.SH
	ss := float64(b.Supersample)
	// Scale height slope & ray radii to supersampled pixel units (normalized to 600px reference)
	dimScale := (math.Min(float64(b.OutW), float64(b.OutH)) / 600.0) * ss
	if dimScale < 0.2 {
		dimScale = 0.2
	}
	hScalePx := cfg.HeightScale * dimScale

	keyDir := cfg.KeyDir.Normalize()
	if keyDir.Z < 0.08 {
		keyDir.Z = 0.08
		keyDir = keyDir.Normalize()
	}
	rimDir := V3(-keyDir.X, -keyDir.Y, 0.42).Normalize()
	halfVec := keyDir.Add(V3(0, 0, 1)).Normalize()

	keyR, keyG, keyB := SRGB8ToLinear(cfg.KeyColor.R)*cfg.KeyIntensity, SRGB8ToLinear(cfg.KeyColor.G)*cfg.KeyIntensity, SRGB8ToLinear(cfg.KeyColor.B)*cfg.KeyIntensity
	skyR, skyG, skyB := SRGB8ToLinear(cfg.SkyColor.R)*cfg.SkyIntensity, SRGB8ToLinear(cfg.SkyColor.G)*cfg.SkyIntensity, SRGB8ToLinear(cfg.SkyColor.B)*cfg.SkyIntensity
	rimR, rimG, rimB := SRGB8ToLinear(cfg.RimColor.R)*cfg.RimIntensity, SRGB8ToLinear(cfg.RimColor.G)*cfg.RimIntensity, SRGB8ToLinear(cfg.RimColor.B)*cfg.RimIntensity
	sssTintR, sssTintG, sssTintB := SRGB8ToLinear(cfg.SSSColor.R), SRGB8ToLinear(cfg.SSSColor.G), SRGB8ToLinear(cfg.SSSColor.B)

	// Precompute 8 HBAO azimuth directions and 6 log-spaced radii
	var aoDirs [8][2]float64
	for d := 0; d < 8; d++ {
		ang := (float64(d) + 0.37) * (math.Pi / 4.0)
		aoDirs[d] = [2]float64{math.Cos(ang), math.Sin(ang)}
	}
	maxAORad := math.Max(cfg.AORadiusPx*dimScale, 3.0)
	var aoRadii [6]float64
	for k := 0; k < 6; k++ {
		t := float64(k+1) / 6.0
		aoRadii[k] = 1.25*ss + (maxAORad-1.25*ss)*(t*t)
	}

	maxShadowDist := cfg.ShadowDistPx * dimScale
	shadowSoft := math.Max(cfg.ShadowSoftness, 0.06)

	// Subpixel shaded HDR buffer
	subN := sw * sh
	subR := make([]float64, subN)
	subG := make([]float64, subN)
	subB := make([]float64, subN)

	clampX := func(x int) int {
		if x < 0 {
			return 0
		}
		if x >= sw {
			return sw - 1
		}
		return x
	}
	clampY := func(y int) int {
		if y < 0 {
			return 0
		}
		if y >= sh {
			return sh - 1
		}
		return y
	}

	// Pass 1: Physical supersampled shading (Scharr normals + HBAO + soft shadows + GGX + SSS + Pearl)
	parallelRows(sw, sh, func(y0, y1 int) {
		for sy := y0; sy < y1; sy++ {
			ym1 := clampY(sy - 1)
			yp1 := clampY(sy + 1)
			rM1 := ym1 * sw
			r0 := sy * sw
			rP1 := yp1 * sw

			for sx := 0; sx < sw; sx++ {
				xm1 := clampX(sx - 1)
				xp1 := clampX(sx + 1)
				idx := r0 + sx

				z00, z10, z20 := b.Z[rM1+xm1], b.Z[rM1+sx], b.Z[rM1+xp1]
				z01, z11, z21 := b.Z[r0+xm1], b.Z[idx], b.Z[r0+xp1]
				z02, z12, z22 := b.Z[rP1+xm1], b.Z[rP1+sx], b.Z[rP1+xp1]

				// Isotropic 3x3 Scharr gradient (eliminates axial grid artifacts on spiral ridges!)
				dzdx := ((3.0*z20 + 10.0*z21 + 3.0*z22) - (3.0*z00 + 10.0*z01 + 3.0*z02)) * (hScalePx / 32.0)
				dzdy := ((3.0*z02 + 10.0*z12 + 3.0*z22) - (3.0*z00 + 10.0*z10 + 3.0*z20)) * (hScalePx / 32.0)

				nx := -dzdx
				ny := -dzdy
				nz := 1.0
				invLen := 1.0 / math.Sqrt(nx*nx+ny*ny+nz*nz)
				nx *= invLen
				ny *= invLen
				nz *= invLen

				// Local mean curvature: > 0 on convex ridges/beads, < 0 in tight micro-grooves
				lap := (4.0*z11 - (z01 + z21 + z10 + z12)) * hScalePx
				ridgeConvex := common.Clamp01(lap * 0.85)
				microCavity := common.Clamp01(-lap * 0.65)

				// 8-Direction Horizon-Based Ambient Occlusion (HBAO)
				aoVis := 1.0
				if cfg.AOStrength > 0.001 {
					var occSum float64
					fx0, fy0 := float64(sx), float64(sy)
					for d := 0; d < 8; d++ {
						dx, dy := aoDirs[d][0], aoDirs[d][1]
						maxTan := 0.0
						for k := 0; k < 6; k++ {
							rad := aoRadii[k]
							zs := b.bilinearZ(fx0+dx*rad, fy0+dy*rad)
							dh := (zs - z11) * hScalePx
							if dh > 0 {
								tanH := dh / rad
								if tanH > maxTan {
									maxTan = tanH
								}
							}
						}
						// sin^2(horizon) = tan^2 / (1 + tan^2)
						occSum += (maxTan * maxTan) / (1.0 + maxTan*maxTan)
					}
					hbao := occSum * (1.0 / 8.0)
					aoVis = common.Clamp01(1.0 - cfg.AOStrength*(0.82*hbao+0.24*microCavity))
				}

				// Soft Ray-Stepped Penumbra Key Light Shadow
				shadowVis := 1.0
				ndotlRaw := nx*keyDir.X + ny*keyDir.Y + nz*keyDir.Z
				if cfg.ShadowStrength > 0.001 && maxShadowDist > 1.5 && ndotlRaw > -0.15 {
					horizLen := math.Hypot(keyDir.X, keyDir.Y)
					if horizLen > 1e-4 {
						dirX := keyDir.X / horizLen
						dirY := keyDir.Y / horizLen
						tanSun := keyDir.Z / horizLen
						fx0, fy0 := float64(sx), float64(sy)
						maxBlock := 0.0
						const shadowSteps = 16
						for s := 1; s <= shadowSteps; s++ {
							u := float64(s) / float64(shadowSteps)
							dist := 1.2*ss + (maxShadowDist-1.2*ss)*(u*u)
							zs := b.bilinearZ(fx0+dirX*dist, fy0+dirY*dist)
							dh := (zs - z11) * hScalePx
							rayH := dist * tanSun
							if dh > rayH {
								coneRatio := (dh - rayH) / (dist*shadowSoft + 0.35)
								if coneRatio > maxBlock {
									maxBlock = coneRatio
								}
							}
						}
						penumbra := common.Smoothstep(0.0, 1.0, maxBlock)
						shadowVis = 1.0 - cfg.ShadowStrength*penumbra
					}
				}

				albR, albG, albB := b.AlbR[idx], b.AlbG[idx], b.AlbB[idx]
				rough := b.Roughness[idx]
				sssW := b.SSS[idx] * cfg.SSSStrength
				pearl := b.Pearlescence[idx]

				// 1. Key directional soft wrap-diffuse
				wrap := 0.18 + 0.22*sssW
				diffKey := math.Max(0.0, (ndotlRaw+wrap)/(1.0+wrap)) * shadowVis

				// 2. Sky hemisphere ambient + chromatic inter-reflection bounce in deep AO crevices!
				skyFactor := (0.5 + 0.5*nz) * aoVis
				// Chromatic bounce prevents crevices from looking chalky grey: deep crevices glow with rich self-saturated pigment
				bounceW := aoVis * (1.0 - aoVis) * 0.85
				bounceR := albR * albR * bounceW
				bounceG := albG * albG * bounceW
				bounceB := albB * albB * bounceW

				// 3. Opposite grazing rim fill
				ndotRim := math.Max(0.0, nx*rimDir.X+ny*rimDir.Y+nz*rimDir.Z)
				rimDiff := ndotRim * (0.35 + 0.65*aoVis)

				r := albR*(keyR*diffKey+skyR*skyFactor+rimR*rimDiff) + bounceR*0.45
				g := albG*(keyG*diffKey+skyG*skyFactor+rimG*rimDiff) + bounceG*0.45
				bl := albB*(keyB*diffKey+skyB*skyFactor+rimB*rimDiff) + bounceB*0.45

				// 4. Translucent Subsurface Scattering (jade / chalcedony / nacre / coral ridges)
				if sssW > 0.005 {
					backLight := math.Max(0.0, -ndotlRaw*0.6+0.55)
					sssTerm := sssW * (0.55*ridgeConvex + 0.45*backLight*(0.4+0.6*shadowVis)) * (0.35 + 0.65*aoVis)
					r += (0.65*albR + 0.35*sssTintR) * sssTerm * 0.72
					g += (0.65*albG + 0.35*sssTintG) * sssTerm * 0.72
					bl += (0.65*albB + 0.35*sssTintB) * sssTerm * 0.72
				}

				// 5. Trowbridge-Reitz GGX Microfacet Specular + Pearlescent Fresnel Sheen
				ndoth := math.Max(0.0, nx*halfVec.X+ny*halfVec.Y+nz*halfVec.Z)
				alpha := rough * rough
				alpha2 := math.Max(alpha*alpha, 0.0008)
				denom := ndoth*ndoth*(alpha2-1.0) + 1.0
				dGGX := alpha2 / (math.Pi * denom * denom)
				// Grazing Fresnel (view = (0,0,1), so N.V = nz)
				oneMinusNV := 1.0 - common.Clamp01(nz)
				f0 := 0.038 + 0.095*pearl
				fresnel := f0 + (1.0-f0)*math.Pow(oneMinusNV, 5.0)
				specVis := shadowVis * (0.25 + 0.75*aoVis)
				specMag := math.Min(dGGX*fresnel*0.32, 2.8) * specVis

				r += (0.78*keyR + 0.22*albR) * specMag
				g += (0.78*keyG + 0.22*albG) * specMag
				bl += (0.78*keyB + 0.22*albB) * specMag

				// Subtle thin-film opalescent iridescence on grazing pearlescent slopes
				if pearl > 0.01 {
					iridPhase := 6.2831853 * (1.35*oneMinusNV + 0.22*(nx-ny))
					irR := 0.5 + 0.5*math.Cos(iridPhase)
					irG := 0.5 + 0.5*math.Cos(iridPhase-2.094)
					irB := 0.5 + 0.5*math.Cos(iridPhase+2.094)
					irW := pearl * math.Pow(oneMinusNV, 1.8) * (0.35 + 0.65*aoVis) * 0.28
					r += irR * irW
					g += irG * irW
					bl += irB * irW
				}

				subR[idx] = r
				subG[idx] = g
				subB[idx] = bl
			}
		}
	})

	// Pass 2: Downsample supersampled HDR & Depth to output resolution (OutW x OutH)
	outW, outH := b.OutW, b.OutH
	outN := outW * outH
	hdrR := make([]float64, outN)
	hdrG := make([]float64, outN)
	hdrB := make([]float64, outN)
	outZ := make([]float64, outN)

	if b.Supersample == 2 {
		parallelRows(outW, outH, func(y0, y1 int) {
			for py := y0; py < y1; py++ {
				sy0 := py * 2
				sy1 := sy0 + 1
				r0 := sy0 * sw
				r1 := sy1 * sw
				outRow := py * outW
				for px := 0; px < outW; px++ {
					sx0 := px * 2
					sx1 := sx0 + 1
					i00, i10 := r0+sx0, r0+sx1
					i01, i11 := r1+sx0, r1+sx1
					oIdx := outRow + px
					hdrR[oIdx] = 0.25 * (subR[i00] + subR[i10] + subR[i01] + subR[i11])
					hdrG[oIdx] = 0.25 * (subG[i00] + subG[i10] + subG[i01] + subG[i11])
					hdrB[oIdx] = 0.25 * (subB[i00] + subB[i10] + subB[i01] + subB[i11])
					outZ[oIdx] = 0.25 * (b.Z[i00] + b.Z[i10] + b.Z[i01] + b.Z[i11])
				}
			}
		})
	} else {
		copy(hdrR, subR)
		copy(hdrG, subG)
		copy(hdrB, subB)
		copy(outZ, b.Z)
	}

	// Pass 3: Optional 24-Tap Vogel Golden-Angle Disk Tilt-Shift Macro Bokeh + ACES Tone Mapping
	maxCoC := cfg.MaxCoCPx * (math.Min(float64(outW), float64(outH)) / 600.0)
	useDoF := cfg.DoFStrength > 0.01 && maxCoC > 0.35

	var cocBuf []float64
	var vogelOffsets [24][2]float64
	if useDoF {
		cocBuf = make([]float64, outN)
		fw, fh := float64(outW), float64(outH)
		for py := 0; py < outH; py++ {
			uy := (float64(py) + 0.5) / fh
			row := py * outW
			for px := 0; px < outW; px++ {
				ux := (float64(px) + 0.5) / fw
				focusPlane := cfg.FocusZ + cfg.TiltX*(ux-0.5) + cfg.TiltY*(uy-0.5)
				defocus := math.Abs(outZ[row+px] - focusPlane)
				// Smooth dead-zone around the focal plane so hero focal details stay tack-sharp!
				effDefocus := math.Max(0.0, defocus-0.055)
				cocBuf[row+px] = maxCoC * common.Clamp01(cfg.DoFStrength*effDefocus*1.85)
			}
		}
		const goldenAngle = 2.39996322972865332
		for k := 0; k < 24; k++ {
			r := math.Sqrt((float64(k) + 0.5) / 24.0)
			ang := float64(k) * goldenAngle
			vogelOffsets[k] = [2]float64{r * math.Cos(ang), r * math.Sin(ang)}
		}
	}

	exposure := cfg.Exposure
	if exposure <= 0 {
		exposure = 1.0
	}
	vib := common.Constrain(cfg.Vibrance, 0.0, 0.65)

	acesFilm := func(x float64) float64 {
		if x <= 0 {
			return 0
		}
		num := x * (2.51*x + 0.03)
		den := x*(2.43*x+0.59) + 0.14
		return common.Clamp01(num / den)
	}

	toneR := make([]float64, outN)
	toneG := make([]float64, outN)
	toneB := make([]float64, outN)

	parallelRows(outW, outH, func(y0, y1 int) {
		for py := y0; py < y1; py++ {
			row := py * outW
			for px := 0; px < outW; px++ {
				idx := row + px
				r := hdrR[idx]
				g := hdrG[idx]
				bl := hdrB[idx]

				if useDoF {
					centerCoC := cocBuf[idx]
					if centerCoC > 0.28 {
						centerZ := outZ[idx]
						accR, accG, accB, wSum := r, g, bl, 1.0
						fpx, fpy := float64(px), float64(py)
						for k := 0; k < 24; k++ {
							sx := int(math.Round(fpx + vogelOffsets[k][0]*centerCoC))
							sy := int(math.Round(fpy + vogelOffsets[k][1]*centerCoC))
							if sx < 0 {
								sx = 0
							} else if sx >= outW {
								sx = outW - 1
							}
							if sy < 0 {
								sy = 0
							} else if sy >= outH {
								sy = outH - 1
							}
							sIdx := sy*outW + sx
							sampleCoC := cocBuf[sIdx]
							sampleZ := outZ[sIdx]

							// Prevent sharp closer foreground from bleeding halo onto blurred background
							wTap := 1.0
							if sampleZ > centerZ+0.04 && sampleCoC < centerCoC*0.5 {
								wTap = 0.18 + 0.82*(sampleCoC/math.Max(centerCoC, 1e-4))
							}
							// Highlight bokeh boost (bright out-of-focus speculars bloom into creamy bokeh discs)
							lumTap := 0.2126*hdrR[sIdx] + 0.7152*hdrG[sIdx] + 0.0722*hdrB[sIdx]
							wTap *= 1.0 + 0.35*math.Max(0.0, lumTap-0.65)

							accR += hdrR[sIdx] * wTap
							accG += hdrG[sIdx] * wTap
							accB += hdrB[sIdx] * wTap
							wSum += wTap
						}
						invW := 1.0 / wSum
						r = accR * invW
						g = accG * invW
						bl = accB * invW
					}
				}

				rT := acesFilm(r * exposure)
				gT := acesFilm(g * exposure)
				bT := acesFilm(bl * exposure)

				if vib > 0.001 {
					luma := 0.2126*rT + 0.7152*gT + 0.0722*bT
					maxC := math.Max(rT, math.Max(gT, bT))
					minC := math.Min(rT, math.Min(gT, bT))
					sat := 0.0
					if maxC > 1e-6 {
						sat = (maxC - minC) / maxC
					}
					boost := 1.0 + vib*(1.0-0.55*sat)*common.Smoothstep(0.02, 0.25, luma)*(1.0-0.45*common.Smoothstep(0.75, 0.98, luma))
					rT = common.Clamp01(luma + (rT-luma)*boost)
					gT = common.Clamp01(luma + (gT-luma)*boost)
					bT = common.Clamp01(luma + (bT-luma)*boost)
				}

				toneR[idx] = rT
				toneG[idx] = gT
				toneB[idx] = bT
			}
		}
	})

	applyFocusAwareCAS(rc, toneR, toneG, toneB, cocBuf, outW, outH, 0.55)
}
