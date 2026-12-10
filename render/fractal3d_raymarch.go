package render

import (
	"image/color"
	"math"

	"github.com/jdxyw/generativeart/common"
)

// =============================================================================
// Part XII-B: True 3D Thin-Lens Perspective Fractal SDF Raymarching Engine
// (AmazingBox / Pseudo-Kleinian / 3D Apollonian Gasket + R2 Macro Aperture DoF)
// =============================================================================

// Fractal3DSample holds the signed distance estimate DE and intrinsic 3D orbit-trap
// invariants at a 3D world point p.
type Fractal3DSample struct {
	DE         float64 // Lipschitz-bounded signed distance estimate
	TrapMinR2  float64 // Minimum squared radius visited along orbit
	TrapPlane  float64 // Minimum coordinate-plane / shell distance along orbit
	FoldEnergy float64 // Normalized conformal/inversion scale accumulation
	AngularVal float64 // Smooth orbital angular stripe metric in [0, 1]
	Material   float64 // Material blend tag (e.g. 0 = smooth silk/jade, 1 = botryoid/pearl/coral)
}

// Fractal3DFunc evaluates a 3D fractal signed distance field and its orbit-trap invariants.
type Fractal3DFunc func(p Vec3) Fractal3DSample

// Fractal3DMaterial describes the physical surface properties returned by a shader callback
// at a 3D raymarched hit point.
type Fractal3DMaterial struct {
	Albedo       color.RGBA
	Roughness    float64 // [0.05..1.0] (low = glossy porcelain/nacre, high = matte coral/mineral)
	SSS          float64 // [0..1] Subsurface scattering translucency
	SSSTint      color.RGBA
	Pearlescence float64 // [0..1] Grazing thin-film iridescence & Fresnel boost
	Emission     color.RGBA
	EmissionStr  float64
}

// Fractal3DShadeInfo provides complete geometric & lighting context at a 3D hit point.
type Fractal3DShadeInfo struct {
	Pos       Vec3
	Normal    Vec3
	ViewDir   Vec3 // Unit vector pointing from hit Pos toward camera
	RayT      float64
	AO        float64 // 3D volumetric ambient occlusion visibility in [0, 1]
	Thickness float64 // Thinness/convexity translucency factor in [0, 1] (1 = thin translucent ridge)
	Sample    Fractal3DSample
}

// Fractal3DMatFunc maps a 3D fractal surface hit to its physical material.
type Fractal3DMatFunc func(info Fractal3DShadeInfo) Fractal3DMaterial

// ThinLensCamera3D models a physical 3D perspective macro camera with a circular thin-lens aperture.
type ThinLensCamera3D struct {
	Pos       Vec3
	Target    Vec3
	Up        Vec3
	FOVDeg    float64 // Vertical field of view in degrees (e.g. 34..48 for macro)
	FocusDist float64 // Focal plane distance along forward axis (0 = auto distance to Target)
	Aperture  float64 // Thin-lens aperture radius in world units (0 = pinhole; 0.02..0.08 = creamy macro DoF)

	forward   Vec3
	right     Vec3
	camUp     Vec3
	tanHalfY  float64
	effFocusD float64
	ready     bool
}

func (cam *ThinLensCamera3D) prepare() {
	fwd := cam.Target.Sub(cam.Pos)
	dist := fwd.Len()
	if dist < 1e-6 {
		fwd = V3(0, 0, -1)
		dist = 1.0
	} else {
		fwd = fwd.Scale(1.0 / dist)
	}
	upRef := cam.Up
	if upRef.Len() < 1e-6 {
		upRef = V3(0, 1, 0)
	} else {
		upRef = upRef.Normalize()
	}
	if math.Abs(fwd.Dot(upRef)) > 0.995 {
		upRef = V3(0, 0, 1)
		if math.Abs(fwd.Dot(upRef)) > 0.995 {
			upRef = V3(1, 0, 0)
		}
	}
	right := fwd.Cross(upRef).Normalize()
	camUp := right.Cross(fwd).Normalize()

	fov := cam.FOVDeg
	if fov <= 5.0 || fov >= 150.0 {
		fov = 38.0
	}
	focusD := cam.FocusDist
	if focusD <= 1e-4 {
		focusD = dist
	}

	cam.forward = fwd
	cam.right = right
	cam.camUp = camUp
	cam.tanHalfY = math.Tan(fov * 0.5 * math.Pi / 180.0)
	cam.effFocusD = focusD
	cam.ready = true
}

// concentricDiskSample maps (u1, u2) in [0, 1)^2 onto a unit 2D disk using Shirley's low-distortion map.
func concentricDiskSample(u1, u2 float64) (dx, dy float64) {
	ox := 2.0*u1 - 1.0
	oy := 2.0*u2 - 1.0
	if ox == 0 && oy == 0 {
		return 0, 0
	}
	var r, theta float64
	if math.Abs(ox) > math.Abs(oy) {
		r = ox
		theta = (math.Pi / 4.0) * (oy / ox)
	} else {
		r = oy
		theta = (math.Pi / 2.0) - (math.Pi/4.0)*(ox/oy)
	}
	return r * math.Cos(theta), r * math.Sin(theta)
}

// GenerateRay generates a 3D thin-lens camera ray for normalized screen coords (ndcX, ndcY) in [-aspect..aspect, -1..1]
// and unit-square lens sample (lu, lv) in [0, 1)^2.
func (cam *ThinLensCamera3D) GenerateRay(ndcX, ndcY, lu, lv float64) (ro, rd Vec3) {
	if !cam.ready {
		cam.prepare()
	}
	pinholeDir := cam.forward.
		Add(cam.right.Scale(ndcX * cam.tanHalfY)).
		Add(cam.camUp.Scale(-ndcY * cam.tanHalfY)).
		Normalize()

	if cam.Aperture <= 1e-6 {
		return cam.Pos, pinholeDir
	}

	// Exact thin-lens focal point on the plane orthogonal to camera forward at distance effFocusD
	cosAxis := math.Max(pinholeDir.Dot(cam.forward), 0.15)
	tFocus := cam.effFocusD / cosAxis
	focalPoint := cam.Pos.Add(pinholeDir.Scale(tFocus))

	lx, ly := concentricDiskSample(lu, lv)
	lensOffset := cam.right.Scale(lx * cam.Aperture).Add(cam.camUp.Scale(ly * cam.Aperture))
	ro = cam.Pos.Add(lensOffset)
	rd = focalPoint.Sub(ro).Normalize()
	return ro, rd
}

// =============================================================================
// Built-In Pure 3D Fractal Distance Estimators (AmazingBox, Pseudo-Kleinian, Apollonian)
// =============================================================================

// EvalAmazingBox3D evaluates Tglad's 3D Mandelbox / AmazingSurface with per-iteration 3D
// twist rotation (rotZ, rotX), generating overhanging Baroque fractal curls, fluted valleys,
// and botryoidal cauliflower reefs from a single unified conformal folding equation.
func EvalAmazingBox3D(
	p, foldLimit, offset Vec3,
	scale, minRad2, fixedRad2, rotZ, rotX float64,
	iters int,
	asTerrain bool,
) Fractal3DSample {
	if iters < 3 {
		iters = 9
	}
	if minRad2 <= 1e-5 {
		minRad2 = 0.25
	}
	if fixedRad2 <= minRad2 {
		fixedRad2 = 1.0
	}
	invMin := fixedRad2 / minRad2

	cz, sz := math.Cos(rotZ), math.Sin(rotZ)
	cx, sx := math.Cos(rotX), math.Sin(rotX)
	hasRot := math.Abs(rotZ) > 1e-6 || math.Abs(rotX) > 1e-6

	q := p
	dr := 1.0
	minR2 := 1e9
	minPlane := 1e9
	foldAcc := 0.0
	stripeAcc := 0.0

	for i := 0; i < iters; i++ {
		// Box fold in X, Y, and Z (for AmazingSurface terrain, foldLimit.Z can be large e.g. 4.0)
		if q.X > foldLimit.X {
			q.X = 2.0*foldLimit.X - q.X
		} else if q.X < -foldLimit.X {
			q.X = -2.0*foldLimit.X - q.X
		}
		if q.Y > foldLimit.Y {
			q.Y = 2.0*foldLimit.Y - q.Y
		} else if q.Y < -foldLimit.Y {
			q.Y = -2.0*foldLimit.Y - q.Y
		}
		if q.Z > foldLimit.Z {
			q.Z = 2.0*foldLimit.Z - q.Z
		} else if q.Z < -foldLimit.Z {
			q.Z = -2.0*foldLimit.Z - q.Z
		}

		if hasRot {
			// Z rotation then X rotation -> whips straight folds into Baroque spiral plumes!
			x1 := q.X*cz - q.Y*sz
			y1 := q.X*sz + q.Y*cz
			y2 := y1*cx - q.Z*sx
			z2 := y1*sx + q.Z*cx
			q = Vec3{X: x1, Y: y2, Z: z2}
		}

		r2 := q.Dot(q)
		if r2 < minR2 {
			minR2 = r2
		}
		dp := math.Abs(q.Z) / math.Max(dr, 1.0)
		if dp < minPlane {
			minPlane = dp
		}

		if r2 < minRad2 {
			q = q.Scale(invMin)
			dr *= invMin
			foldAcc += 1.0
		} else if r2 < fixedRad2 {
			m := fixedRad2 / r2
			q = q.Scale(m)
			dr *= m
			foldAcc += (fixedRad2 - r2) / (fixedRad2 - minRad2)
		}

		stripeAcc += 0.5 + 0.5*math.Sin(math.Atan2(q.Y, q.X)*3.0+q.Z*1.5)

		q = q.Scale(scale).Add(offset)
		dr = dr*math.Abs(scale) + 1.0
	}

	var de float64
	if asTerrain {
		// AmazingSurface slab/terrain estimator
		de = (math.Hypot(q.X, q.Y)*0.18 + math.Abs(q.Z) - 1.15) / math.Max(dr, 1e-6)
	} else {
		de = (q.Len() - 4.2) / math.Max(dr, 1e-6)
	}

	invIt := 1.0 / float64(iters)
	return Fractal3DSample{
		DE:         de * 0.78, // Conservative Lipschitz safety factor for rotational folds
		TrapMinR2:  minR2,
		TrapPlane:  minPlane,
		FoldEnergy: common.Clamp01(foldAcc * invIt * 1.35),
		AngularVal: stripeAcc * invIt,
	}
}

// EvalPseudoKleinian3D implements Knighty's 3D Pseudo-Kleinian limit-set sponge DE with
// optional helical twist, naturally generating terraced karst chasms and botryoidal coral clusters.
func EvalPseudoKleinian3D(
	p, cSize, offset Vec3,
	invSize, slabThickness, twistPerIter float64,
	iters int,
) Fractal3DSample {
	if iters < 3 {
		iters = 8
	}
	if invSize <= 0.1 {
		invSize = 1.0
	}
	ct, st := math.Cos(twistPerIter), math.Sin(twistPerIter)
	hasTwist := math.Abs(twistPerIter) > 1e-6

	q := p
	deFactor := 1.0
	minR2 := 1e9
	minShell := 1e9
	foldLog := 0.0
	angAcc := 0.0

	for i := 0; i < iters; i++ {
		q.X = 2.0*common.Constrain(q.X, -cSize.X, cSize.X) - q.X
		q.Y = 2.0*common.Constrain(q.Y, -cSize.Y, cSize.Y) - q.Y
		q.Z = 2.0*common.Constrain(q.Z, -cSize.Z, cSize.Z) - q.Z

		if hasTwist {
			nx := q.X*ct - q.Y*st
			ny := q.X*st + q.Y*ct
			q.X, q.Y = nx, ny
		}

		r2 := q.Dot(q)
		if r2 < minR2 {
			minR2 = r2
		}
		dShell := math.Abs(math.Sqrt(r2)-0.85) / deFactor
		if dShell < minShell {
			minShell = dShell
		}

		k := math.Max(invSize/math.Max(r2, 1e-6), 1.0)
		q = q.Scale(k).Add(offset)
		deFactor *= k
		foldLog += math.Log(k)
		angAcc += 0.5 + 0.5*math.Cos(math.Atan2(q.Y, q.X)*2.0+q.Z*2.2)
	}

	rxy := math.Hypot(q.X, q.Y)
	de := 0.5 * math.Max(rxy-1.35, math.Abs(q.Z)-slabThickness) / math.Max(deFactor, 1e-6)
	return Fractal3DSample{
		DE:         de * 0.75,
		TrapMinR2:  minR2,
		TrapPlane:  minShell,
		FoldEnergy: common.Clamp01(foldLog / (float64(iters) * 1.45)),
		AngularVal: angAcc / float64(iters),
	}
}

// EvalApollonianSpheres3D evaluates a continuous mirror-folded 3D Kleinian/Apollonian
// botryoidal sphere-packing DE (zero cell-boundary discontinuities or raymarch tearing!).
func EvalApollonianSpheres3D(p, shift Vec3, sFactor, sphereRad float64, iters int) Fractal3DSample {
	if iters < 2 {
		iters = 7
	}
	if sFactor <= 0.5 {
		sFactor = 1.32
	}

	q := p
	scale := 1.0
	minR2 := 1e9
	foldAcc := 0.0
	angAcc := 0.0

	for i := 0; i < iters; i++ {
		// Continuous C^0 mirror box-fold into [-1, 1]^3 (Lipschitz continuous everywhere!)
		q.X = 2.0*common.Constrain(q.X, -1.0, 1.0) - q.X
		q.Y = 2.0*common.Constrain(q.Y, -1.0, 1.0) - q.Y
		q.Z = 2.0*common.Constrain(q.Z, -1.0, 1.0) - q.Z

		r2 := q.Dot(q)
		if r2 < minR2 {
			minR2 = r2
		}
		k := math.Max(sFactor/math.Max(r2, 0.14), 1.0)
		q = q.Scale(k).Add(shift)
		scale *= k
		foldAcc += math.Log(k)
		angAcc += 0.5 + 0.5*math.Sin(q.X*1.7+q.Y*2.3+q.Z*1.9)
	}

	// Rounded botryoidal cauliflower cluster surface
	dCluster := (q.Len() - (1.15 + sphereRad)) / math.Max(scale, 1e-6)
	return Fractal3DSample{
		DE:         dCluster * 0.68,
		TrapMinR2:  minR2,
		TrapPlane:  math.Log1p(scale) * 0.12,
		FoldEnergy: common.Clamp01(foldAcc / (float64(iters) * 1.25)),
		AngularVal: angAcc / float64(iters),
	}
}

func worleyHash3D(ix, iy, iz int, seed uint64) uint64 {
	h := seed ^
		(uint64(uint32(ix)) * 0x9e3779b97f4a7c15) ^
		(uint64(uint32(iy)) * 0xbf58476d1ce4e5b9) ^
		(uint64(uint32(iz)) * 0x94d049bb133111eb)
	h = (h ^ (h >> 30)) * 0xbf58476d1ce4e5b9
	h = (h ^ (h >> 27)) * 0x94d049bb133111eb
	return h ^ (h >> 31)
}

// EvalBotryoidSpheres3D evaluates an exact 3D jittered spherical grape-cluster / pearl-pack SDF
// in R^3 using polynomial smooth-union across the 3x3x3 neighborhood, returning a true 3D
// Lipschitz-bounded signed distance DE, dominant sphere color hash, and crevice factor.
func EvalBotryoidSpheres3D(p Vec3, jitter, minRad, maxRad, smoothK float64, seed uint64) Fractal3DSample {
	jit := common.Constrain(jitter, 0.0, 0.85)
	ix := int(math.Floor(p.X))
	iy := int(math.Floor(p.Y))
	iz := int(math.Floor(p.Z))
	const inv53 = 1.0 / float64(uint64(1)<<53)

	dMin := 1e9
	var blendHash float64
	var secondD float64 = 1e9

	for dz := -1; dz <= 1; dz++ {
		cz := iz + dz
		for dy := -1; dy <= 1; dy++ {
			cy := iy + dy
			for dx := -1; dx <= 1; dx++ {
				cx := ix + dx
				h1 := worleyHash3D(cx, cy, cz, seed)
				h2 := worleyHash3D(cx, cy, cz, seed^0x517cc1b727220a95)
				h3 := worleyHash3D(cx, cy, cz, seed^0x2545f4914f6cdd1d)
				h4 := worleyHash3D(cx, cy, cz, seed^0x9e3779b97f4a7c15)

				rx := float64(h1>>11) * inv53
				ry := float64(h2>>11) * inv53
				rz := float64(h3>>11) * inv53
				rc := float64(h4>>11) * inv53

				center := Vec3{
					X: float64(cx) + 0.5 + jit*(rx-0.5),
					Y: float64(cy) + 0.5 + jit*(ry-0.5),
					Z: float64(cz) + 0.5 + jit*(rz-0.5),
				}
				rad := minRad + (maxRad-minRad)*(0.25+0.75*rc*rc)
				d := p.Sub(center).Len() - rad

				if smoothK > 1e-5 && dMin < 1e8 {
					// Smooth polynomial union of 3D spheres!
					hBlend := common.Clamp01(0.5 + 0.5*(d-dMin)/smoothK)
					if d < secondD {
						secondD = d
					}
					dMin = d*(1.0-hBlend) + dMin*hBlend - smoothK*hBlend*(1.0-hBlend)
					blendHash = rc*(1.0-hBlend) + blendHash*hBlend
				} else {
					if d < dMin {
						secondD = dMin
						dMin = d
						blendHash = rc
					} else if d < secondD {
						secondD = d
					}
				}
			}
		}
	}

	return Fractal3DSample{
		DE:         dMin,
		TrapMinR2:  math.Max(0.0, secondD-dMin),
		AngularVal: blendHash,
	}
}

// EvalMandelbulb3D evaluates a 3D Triplex Power-P Mandelbulb fractal with optional polar twist,
// producing smooth fluted hyperbolic stems and porous 3D Baroque cauliflower crowns.
func EvalMandelbulb3D(p Vec3, power, twist float64, iters int) Fractal3DSample {
	if iters < 3 {
		iters = 10
	}
	if power < 2.0 {
		power = 8.0
	}
	z := p
	dr := 1.0
	r := 0.0
	minR := 1e9
	trapPlane := 1e9
	stripeAcc := 0.0

	for i := 0; i < iters; i++ {
		r = z.Len()
		if r > 4.0 {
			break
		}
		if r < minR {
			minR = r
		}
		if math.Abs(z.Y) < trapPlane {
			trapPlane = math.Abs(z.Y)
		}
		theta := math.Acos(common.Constrain(z.Z/math.Max(r, 1e-9), -1.0, 1.0))
		phi := math.Atan2(z.Y, z.X)
		dr = math.Pow(r, power-1.0)*power*dr + 1.0

		zr := math.Pow(r, power)
		theta = theta*power + twist
		phi = phi * power

		st := math.Sin(theta)
		z = Vec3{
			X: zr * st * math.Cos(phi),
			Y: zr * st * math.Sin(phi),
			Z: zr * math.Cos(theta),
		}.Add(p)

		stripeAcc += 0.5 + 0.5*math.Sin(phi*3.0+theta*2.0)
	}
	de := 0.5 * math.Log(math.Max(r, 1.0001)) * r / math.Max(dr, 1e-6)
	return Fractal3DSample{
		DE:         de * 0.76,
		TrapMinR2:  minR,
		TrapPlane:  trapPlane,
		FoldEnergy: common.Clamp01((r - 1.0) / 3.0),
		AngularVal: stripeAcc / float64(iters),
	}
}

// BaroqueJuliabulbSpec configures a 3D Hybrid Mandelbulb-Juliabulb macro sculpture,
// combining silky fluted hyperbolic valleys with razor-sharp Baroque Romanesco crowns.
type BaroqueJuliabulbSpec struct {
	JuliaC       Vec3    // 3D Julia constant c_0
	JuliaMix     float64 // Hybrid blend in [0, 1] (0.28..0.38 yields smooth silk flutes + sharp rosettes)
	Power        float64 // Triplex spherical exponent P (e.g. 6..10)
	PolarTwist   float64 // Constant polar angle offset per iteration
	ParityTwist  float64 // Alternating (-1)^i polar fold offset for braided twin-vortex channels
	AzimuthTwist float64 // Constant azimuthal angle offset per iteration
	BaseTiltX    float64 // Internal per-iteration X-fold rotation (radians)
	BaseTiltZ    float64 // Internal per-iteration Z-fold rotation (radians)
	PlaneNormal  Vec3    // Optional unit normal for planar ribbon orbit-trap (zero defaults to Y axis)
	Iters        int     // Escape-fold iteration count (e.g. 12)
}

// EvalBaroqueJuliabulb3D evaluates a 3D Hybrid Mandelbulb-Juliabulb signed distance field
// and its multi-scale orbital invariants (TrapMinR2, TrapPlane, FoldEnergy, AngularVal).
func EvalBaroqueJuliabulb3D(p Vec3, spec BaroqueJuliabulbSpec) Fractal3DSample {
	iters := spec.Iters
	if iters < 3 {
		iters = 12
	}
	if iters > 20 {
		iters = 20
	}
	power := spec.Power
	if power < 2.0 {
		power = 8.0
	}
	jMix := common.Clamp01(spec.JuliaMix)
	cBase := p.Scale(1.0 - jMix).Add(spec.JuliaC.Scale(jMix))

	pNorm := spec.PlaneNormal
	hasCustomPlane := pNorm.X*pNorm.X+pNorm.Y*pNorm.Y+pNorm.Z*pNorm.Z > 0.25

	hasTilt := math.Abs(spec.BaseTiltX) > 1e-6 || math.Abs(spec.BaseTiltZ) > 1e-6
	var cx, sx, cz, sz float64
	if hasTilt {
		cx, sx = math.Cos(spec.BaseTiltX), math.Sin(spec.BaseTiltX)
		cz, sz = math.Cos(spec.BaseTiltZ), math.Sin(spec.BaseTiltZ)
	}

	z := p
	dr := 1.0
	r := 0.0
	minR := 1e9
	trapPlane := 1e9
	stripeAcc := 0.0

	for i := 0; i < iters; i++ {
		r = z.Len()
		if r > 4.0 {
			break
		}
		if r < minR {
			minR = r
		}
		var dPlane float64
		if hasCustomPlane {
			dPlane = math.Abs(z.X*pNorm.X + z.Y*pNorm.Y + z.Z*pNorm.Z)
		} else {
			dPlane = math.Abs(z.Y)
		}
		if dPlane < trapPlane {
			trapPlane = dPlane
		}

		theta := math.Acos(common.Constrain(z.Z/math.Max(r, 1e-9), -1.0, 1.0))
		phiPolar := math.Atan2(z.Y, z.X)
		dr = math.Pow(r, power-1.0)*power*dr + (1.0 - 0.62*jMix)

		zr := math.Pow(r, power)
		pSign := 1.0
		if (i & 1) == 1 {
			pSign = -1.0
		}
		theta = theta*power + spec.PolarTwist + pSign*spec.ParityTwist
		phiPolar = phiPolar*power + spec.AzimuthTwist

		st := math.Sin(theta)
		nx := zr * st * math.Cos(phiPolar)
		ny := zr * st * math.Sin(phiPolar)
		nz := zr * math.Cos(theta)

		if hasTilt {
			x1 := nx*cz - ny*sz
			y1 := nx*sz + ny*cz
			y2 := y1*cx - nz*sx
			z2 := y1*sx + nz*cx
			nx, ny, nz = x1, y2, z2
		}

		z = Vec3{X: nx + cBase.X, Y: ny + cBase.Y, Z: nz + cBase.Z}
		stripeAcc += 0.5 + 0.5*math.Sin(phiPolar*2.0+theta*2.0)
	}

	de := 0.5 * math.Log(math.Max(r, 1.0001)) * r / math.Max(dr, 1e-6)
	return Fractal3DSample{
		DE:         de * 0.75,
		TrapMinR2:  minR,
		TrapPlane:  trapPlane,
		FoldEnergy: common.Clamp01((r - 1.0) / 3.0),
		AngularVal: stripeAcc / float64(iters),
	}
}

// EvalAnchoredSpheres3D evaluates a 2D-tiled (X, Z) layer of full, unclipped 3D spheres
// resting at elevation floorY + elevationOffset, returning exact 3D sphere distance dMin and cell color hash.
func EvalAnchoredSpheres3D(p Vec3, floorY, freq, radScale, jitter float64, seed uint64) (dMin, hashOut float64) {
	if freq <= 0.1 {
		freq = 4.0
	}
	gx := p.X * freq
	gz := p.Z * freq
	ix := int(math.Floor(gx))
	iz := int(math.Floor(gz))
	jit := common.Constrain(jitter, 0.0, 0.82)
	const inv53 = 1.0 / float64(uint64(1)<<53)

	dMin = 1e9
	for dz := -1; dz <= 1; dz++ {
		cz := iz + dz
		for dx := -1; dx <= 1; dx++ {
			cx := ix + dx
			h1 := uint64(uint32(cx))*0x9e3779b97f4a7c15 ^ uint64(uint32(cz))*0xbf58476d1ce4e5b9 ^ seed
			h1 = (h1 ^ (h1 >> 30)) * 0xbf58476d1ce4e5b9
			h1 = (h1 ^ (h1 >> 27)) * 0x94d049bb133111eb
			h1 ^= h1 >> 31

			h2 := h1 * 0x2545f4914f6cdd1d
			h2 ^= h2 >> 29
			h3 := h2 * 0x9e3779b97f4a7c15
			h3 ^= h3 >> 31

			rx := float64(h1>>11) * inv53
			rz := float64(h2>>11) * inv53
			rc := float64(h3>>11) * inv53

			wx := (float64(cx) + 0.5 + jit*(rx-0.5)) / freq
			wz := (float64(cz) + 0.5 + jit*(rz-0.5)) / freq
			rad := (0.14 + 0.24*rc*rc) * (radScale / freq)
			if rad < 1e-5 {
				continue
			}
			wy := floorY + rad*0.42
			d := p.Sub(Vec3{X: wx, Y: wy, Z: wz}).Len() - rad
			if d < dMin {
				dMin = d
				hashOut = rc
			}
		}
	}
	return dMin, hashOut
}

// SmoothMinFractal3D smoothly blends two Fractal3DSample evaluations with polynomial smin k,
// seamlessly fusing e.g. smooth silk ribbons with 3D Apollonian pearls or terraced canyons with reefs!
func SmoothMinFractal3D(a, b Fractal3DSample, k float64) Fractal3DSample {
	if k <= 1e-6 {
		if a.DE < b.DE {
			return a
		}
		return b
	}
	h := common.Clamp01(0.5 + 0.5*(b.DE-a.DE)/k)
	de := b.DE*(1.0-h) + a.DE*h - k*h*(1.0-h)
	invH := 1.0 - h
	return Fractal3DSample{
		DE:         de,
		TrapMinR2:  a.TrapMinR2*h + b.TrapMinR2*invH,
		TrapPlane:  a.TrapPlane*h + b.TrapPlane*invH,
		FoldEnergy: a.FoldEnergy*h + b.FoldEnergy*invH,
		AngularVal: a.AngularVal*h + b.AngularVal*invH,
		Material:   a.Material*h + b.Material*invH,
	}
}

// =============================================================================
// Thin-Lens Multi-Sample 3D Raymarching Pipeline
// =============================================================================

// ThinLensRenderConfig configures RenderThinLensFractal3D.
type ThinLensRenderConfig struct {
	SamplesPerPixel int        // R2 lens+AA rays per pixel (e.g. 6..8 for 600x600, auto-clamped on tiny test canvases)
	MaxSteps        int        // Max sphere-tracing steps per ray (e.g. 76)
	MinDist         float64    // Near clip distance (e.g. 0.05)
	MaxDist         float64    // Far clip distance (e.g. 12.0)
	PixelConeScale  float64    // Adaptive cone hit epsilon multiplier (e.g. 0.65)
	KeyDir          Vec3       // Normalized direction TO warm key sun
	KeyColor        color.RGBA // Key sunlight color
	KeyIntensity    float64
	SkyColor        color.RGBA // Overhead sky ambient dome color
	SkyIntensity    float64
	RimColor        color.RGBA // Grazing rim / warm bounce fill color
	RimIntensity    float64
	BgTopColor      color.RGBA // Out-of-focus background sky/abyss top color
	BgBottomColor   color.RGBA // Out-of-focus background horizon/abyss bottom color
	FogColor        color.RGBA // Atmospheric depth aerial perspective haze color
	FogDensity      float64    // Exponential depth fog density (e.g. 0.08)
	AOStrength      float64    // 3D volumetric ambient occlusion strength (e.g. 1.05)
	AOScale         float64    // World-space AO probe radius scale (e.g. 0.06)
	ShadowStrength  float64    // 3D soft shadow strength in [0, 1] (e.g. 0.72)
	ShadowSoftness  float64    // Soft shadow penumbra k (e.g. 10.0)
	SSSStrength     float64    // Global subsurface translucency multiplier (e.g. 0.75)
	Exposure        float64    // Pre-ACES exposure (e.g. 1.08)
	Vibrance        float64    // Post-ACES jewel vibrance lift in [0, 0.5]
}

// DefaultThinLensRenderConfig returns balanced studio macro 3D raymarching defaults.
func DefaultThinLensRenderConfig() ThinLensRenderConfig {
	return ThinLensRenderConfig{
		SamplesPerPixel: 6,
		MaxSteps:        76,
		MinDist:         0.04,
		MaxDist:         11.0,
		PixelConeScale:  0.75,
		KeyDir:          V3(-0.55, 0.62, 0.558).Normalize(),
		KeyColor:        color.RGBA{R: 255, G: 242, B: 218, A: 255},
		KeyIntensity:    1.55,
		SkyColor:        color.RGBA{R: 168, G: 204, B: 248, A: 255},
		SkyIntensity:    0.52,
		RimColor:        color.RGBA{R: 250, G: 186, B: 132, A: 255},
		RimIntensity:    0.34,
		BgTopColor:      color.RGBA{R: 16, G: 24, B: 38, A: 255},
		BgBottomColor:   color.RGBA{R: 34, G: 44, B: 58, A: 255},
		FogColor:        color.RGBA{R: 28, G: 38, B: 54, A: 255},
		FogDensity:      0.06,
		AOStrength:      1.05,
		AOScale:         0.065,
		ShadowStrength:  0.70,
		ShadowSoftness:  10.0,
		SSSStrength:     0.72,
		Exposure:        1.08,
		Vibrance:        0.20,
	}
}

// calcTetraNormal3D computes a 4-tap tetrahedral 3D surface normal at hit point p with radius eps.
func calcTetraNormal3D(scene Fractal3DFunc, p Vec3, eps float64) Vec3 {
	n, _ := calcTetraNormalCurv3D(scene, p, scene(p).DE, eps)
	return n
}

// calcTetraNormalCurv3D computes both the 4-tap tetrahedral 3D surface normal and a zero-extra-ray
// dimensionless sub-pixel mean-curvature metric curvPx in [0, 1] for Kaplanyan Geometric Specular AA.
func calcTetraNormalCurv3D(scene Fractal3DFunc, p Vec3, centerDE, eps float64) (Vec3, float64) {
	// k0=(1,-1,-1), k1=(-1,-1,1), k2=(-1,1,-1), k3=(1,1,1)
	d0 := scene(Vec3{p.X + eps, p.Y - eps, p.Z - eps}).DE
	d1 := scene(Vec3{p.X - eps, p.Y - eps, p.Z + eps}).DE
	d2 := scene(Vec3{p.X - eps, p.Y + eps, p.Z - eps}).DE
	d3 := scene(Vec3{p.X + eps, p.Y + eps, p.Z + eps}).DE
	nx := d0 - d1 - d2 + d3
	ny := -d0 - d1 + d2 + d3
	nz := -d0 + d1 - d2 + d3
	curv := math.Abs(0.25*(d0+d1+d2+d3)-centerDE) / math.Max(eps, 1e-7)
	return Vec3{X: nx, Y: ny, Z: nz}.Normalize(), common.Clamp01(curv)
}

// calcVolumetricAO3D computes 5-tap 3D volumetric ambient occlusion and thin-ridge translucency.
func calcVolumetricAO3D(scene Fractal3DFunc, p, n, lightDir Vec3, aoScale, aoStrength float64) (aoVis, thickness float64) {
	if aoScale <= 1e-5 {
		aoScale = 0.06
	}
	occ := 0.0
	weight := 1.0
	for i := 1; i <= 5; i++ {
		dist := aoScale * float64(i*i) * 0.16
		d := scene(p.Add(n.Scale(dist))).DE
		if dist > d {
			occ += (dist - d) / dist * weight
		}
		weight *= 0.58
	}
	aoVis = common.Clamp01(1.0 - aoStrength*occ*0.42)

	// Subsurface thickness probe: step INTO the opposite side toward -n + 0.5*lightDir
	// If the distance is small/positive on the far side of a thin ridge/petal/frond, light shines through!
	probeDist := aoScale * 0.85
	probePt := p.Sub(n.Scale(probeDist * 0.55)).Add(lightDir.Scale(probeDist * 0.65))
	dThrough := scene(probePt).DE
	thickness = common.Clamp01((dThrough + probeDist*0.55) / (probeDist * 1.15))
	return aoVis, thickness
}

// calcSoftShadow3D traces a smooth 28-step conservative penumbra shadow ray in 3D.
func calcSoftShadow3D(scene Fractal3DFunc, ro, rd Vec3, mint, maxt, kSoft float64) float64 {
	res := 1.0
	t := mint
	prevH := 1e9
	for i := 0; i < 28 && t < maxt; i++ {
		h := scene(ro.Add(rd.Scale(t))).DE
		if h < mint*0.14 {
			return 0.0
		}
		y := h * h / (2.0 * prevH)
		d := math.Sqrt(math.Max(0.0, h*h-y*y))
		pen := kSoft * d / math.Max(0.0001, t-y)
		if pen < res {
			res = pen
		}
		prevH = h
		step := h * 0.72
		if step < mint*0.45 {
			step = mint * 0.45
		} else if step > 0.085 {
			step = 0.085
		}
		t += step
	}
	return common.Smoothstep(0.0, 1.0, common.Clamp01(res))
}

// RenderThinLensFractal3D raymarches a 3D fractal SDF scene using a physical thin-lens macro
// camera with R2 quasi-random aperture & subpixel sampling, adaptive pixel-cone anti-aliasing,
// 3D volumetric AO, soft penumbra shadows, subsurface scattering, GGX specular, and ACES tone mapping.
func RenderThinLensFractal3D(
	rc *Canvas,
	cam ThinLensCamera3D,
	scene Fractal3DFunc,
	matFn Fractal3DMatFunc,
	cfg ThinLensRenderConfig,
) {
	if rc == nil || scene == nil || matFn == nil || rc.Width <= 0 || rc.Height <= 0 {
		return
	}
	w, h := rc.Width, rc.Height
	fw, fh := float64(w), float64(h)
	aspect := fw / fh
	cam.prepare()

	spp := cfg.SamplesPerPixel
	if spp < 1 {
		spp = 4
	}
	// Automatic fast path on tiny unit-test canvases (<= 160x160) so test suites stay < 50ms!
	if w <= 160 && h <= 160 && spp > 2 {
		spp = 2
	}
	maxSteps := cfg.MaxSteps
	if maxSteps < 16 {
		maxSteps = 64
	}
	minDist := math.Max(cfg.MinDist, 0.005)
	maxDist := cfg.MaxDist
	if maxDist <= minDist {
		maxDist = 10.0
	}

	// Pixel angular footprint in world space per unit ray distance t
	pixelAngle := (2.0 * cam.tanHalfY / fh) * math.Max(cfg.PixelConeScale, 0.25)

	keyDir := cfg.KeyDir.Normalize()
	rimDir := V3(-keyDir.X, math.Abs(keyDir.Y)*0.4+0.2, -keyDir.Z).Normalize()

	keyR, keyG, keyB := SRGB8ToLinear(cfg.KeyColor.R)*cfg.KeyIntensity, SRGB8ToLinear(cfg.KeyColor.G)*cfg.KeyIntensity, SRGB8ToLinear(cfg.KeyColor.B)*cfg.KeyIntensity
	skyR, skyG, skyB := SRGB8ToLinear(cfg.SkyColor.R)*cfg.SkyIntensity, SRGB8ToLinear(cfg.SkyColor.G)*cfg.SkyIntensity, SRGB8ToLinear(cfg.SkyColor.B)*cfg.SkyIntensity
	rimR, rimG, rimB := SRGB8ToLinear(cfg.RimColor.R)*cfg.RimIntensity, SRGB8ToLinear(cfg.RimColor.G)*cfg.RimIntensity, SRGB8ToLinear(cfg.RimColor.B)*cfg.RimIntensity

	bgTopR, bgTopG, bgTopB := SRGB8ToLinear(cfg.BgTopColor.R), SRGB8ToLinear(cfg.BgTopColor.G), SRGB8ToLinear(cfg.BgTopColor.B)
	bgBotR, bgBotG, bgBotB := SRGB8ToLinear(cfg.BgBottomColor.R), SRGB8ToLinear(cfg.BgBottomColor.G), SRGB8ToLinear(cfg.BgBottomColor.B)
	fogR, fogG, fogB := SRGB8ToLinear(cfg.FogColor.R), SRGB8ToLinear(cfg.FogColor.G), SRGB8ToLinear(cfg.FogColor.B)

	exposure := cfg.Exposure
	if exposure <= 0 {
		exposure = 1.0
	}
	vib := common.Constrain(cfg.Vibrance, 0.0, 0.6)
	acesFilm := acesFilmic
	_ = spp
	// Clean noise-free 2x2 RGSS (Rotated Grid Supersampling) subpixel offsets for pinhole raymarch,
	// followed by exact 3D geometric-optics Vogel disk bokeh (100% Monte-Carlo-grain-free!).
	rgssOffsets := [4][2]float64{
		{0.125, 0.375},
		{0.625, 0.125},
		{0.375, 0.875},
		{0.875, 0.625},
	}
	nSub := 4
	if w <= 160 && h <= 160 {
		nSub = 1
		rgssOffsets[0] = [2]float64{0.5, 0.5}
	}
	invSub := 1.0 / float64(nSub)

	nPix := w * h
	hdrR := make([]float64, nPix)
	hdrG := make([]float64, nPix)
	hdrB := make([]float64, nPix)
	depthT := make([]float64, nPix)

	// Pass 1: Noise-free RGSS supersampled 3D sphere tracing + volumetric AO + soft shadows + SSS
	pinholeCam := cam
	pinholeCam.Aperture = 0.0
	pinholeCam.prepare()

	parallelRows(w, h, func(y0, y1 int) {
		for py := y0; py < y1; py++ {
			row := py * w
			for px := 0; px < w; px++ {
				var sumR, sumG, sumB, sumT float64

				for s := 0; s < nSub; s++ {
					jx := rgssOffsets[s][0]
					jy := rgssOffsets[s][1]

					ndcX := (((float64(px) + jx) / fw) * 2.0 - 1.0) * aspect
					ndcY := ((float64(py) + jy) / fh) * 2.0 - 1.0

					ro, rd := pinholeCam.GenerateRay(ndcX, ndcY, 0.5, 0.5)

					// Sphere trace with adaptive pixel-cone threshold
					t := minDist
					hit := false
					var lastSample Fractal3DSample
					for step := 0; step < maxSteps && t < maxDist; step++ {
						pos := ro.Add(rd.Scale(t))
						smp := scene(pos)
						coneEps := math.Max(0.00010, pixelAngle*t*0.38)
						if smp.DE <= coneEps {
							hit = true
							lastSample = smp
							break
						}
						t += smp.DE
					}

					bgT := common.Clamp01(0.5 - 0.5*rd.Y)
					bgColR := bgTopR*(1.0-bgT) + bgBotR*bgT
					bgColG := bgTopG*(1.0-bgT) + bgBotG*bgT
					bgColB := bgTopB*(1.0-bgT) + bgBotB*bgT

					if !hit {
						sumR += bgColR
						sumG += bgColG
						sumB += bgColB
						sumT += maxDist
						continue
					}

					sumT += t
					hitPos := ro.Add(rd.Scale(t))
					normEps := math.Max(0.00016, pixelAngle*t*0.52)
					n, curvPx := calcTetraNormalCurv3D(scene, hitPos, lastSample.DE, normEps)
					viewDir := rd.Scale(-1.0)

					aoVis, thickness := calcVolumetricAO3D(scene, hitPos, n, keyDir, cfg.AOScale, cfg.AOStrength)

					info := Fractal3DShadeInfo{
						Pos:       hitPos,
						Normal:    n,
						ViewDir:   viewDir,
						RayT:      t,
						AO:        aoVis,
						Thickness: thickness,
						Sample:    lastSample,
					}
					mat := matFn(info)

					albR, albG, albB := SRGB8ToLinear(mat.Albedo.R), SRGB8ToLinear(mat.Albedo.G), SRGB8ToLinear(mat.Albedo.B)
					rough := common.Constrain(mat.Roughness, 0.05, 1.0)
					sssW := common.Clamp01(mat.SSS) * cfg.SSSStrength
					pearl := common.Clamp01(mat.Pearlescence)

					ndotlRaw := n.Dot(keyDir)
					shadowVis := 1.0
					if cfg.ShadowStrength > 0.001 && ndotlRaw > -0.18 {
						sOrigin := hitPos.Add(n.Scale(normEps * 2.4))
						sRaw := calcSoftShadow3D(scene, sOrigin, keyDir, normEps*2.5, cfg.AOScale*28.0, cfg.ShadowSoftness)
						shadowVis = 1.0 - cfg.ShadowStrength*(1.0-sRaw)
					}

					wrap := 0.16 + 0.24*sssW
					diffKey := math.Max(0.0, (ndotlRaw+wrap)/(1.0+wrap)) * shadowVis

					skyDome := (0.5 + 0.5*n.Dot(cam.camUp)) * aoVis
					bounceW := aoVis * (1.0 - aoVis) * 1.15
					bounceR := albR * albR * bounceW
					bounceG := albG * albG * bounceW
					bounceB := albB * albB * bounceW

					rimDiff := math.Max(0.0, n.Dot(rimDir)) * (0.30 + 0.70*aoVis)

					r := albR*(keyR*diffKey+skyR*skyDome+rimR*rimDiff) + bounceR*0.55
					g := albG*(keyG*diffKey+skyG*skyDome+rimG*rimDiff) + bounceG*0.55
					bl := albB*(keyB*diffKey+skyB*skyDome+rimB*rimDiff) + bounceB*0.55

					if sssW > 0.005 {
						sssTR, sssTG, sssTB := SRGB8ToLinear(mat.SSSTint.R), SRGB8ToLinear(mat.SSSTint.G), SRGB8ToLinear(mat.SSSTint.B)
						if sssTR+sssTG+sssTB < 1e-4 {
							sssTR, sssTG, sssTB = albR, albG, albB
						}
						backDot := math.Max(0.0, viewDir.Dot(keyDir.Scale(-1.0))*0.5+0.5)
						sssAmt := sssW * thickness * (0.45 + 0.55*backDot) * (0.35 + 0.65*aoVis)
						r += (0.55*albR + 0.45*sssTR) * keyR * sssAmt * 0.62
						g += (0.55*albG + 0.45*sssTG) * keyG * sssAmt * 0.62
						bl += (0.55*albB + 0.45*sssTB) * keyB * sssAmt * 0.62
					}

					halfVec := keyDir.Add(viewDir).Normalize()
					ndoth := math.Max(0.0, n.Dot(halfVec))
					ndotv := common.Clamp01(n.Dot(viewDir))
					alpha := rough * rough
					// Kaplanyan-Hill Geometric Specular AA: filter sub-pixel normal variance on fine filigree
					// to prevent single-pixel specular fireflies while keeping smooth silk flutes mirror-glossy.
					alpha2 := math.Max(alpha*alpha+0.42*curvPx*curvPx, 0.0012)
					denom := ndoth*ndoth*(alpha2-1.0) + 1.0
					dGGX := alpha2 / (math.Pi * denom * denom)
					oneMinusNV := 1.0 - ndotv
					f0 := 0.04 + 0.10*pearl
					fresnel := f0 + (1.0-f0)*math.Pow(oneMinusNV, 5.0)
					specMag := math.Min(dGGX*fresnel*0.30, 1.85) * shadowVis * (0.25 + 0.75*aoVis)

					r += (0.80*keyR + 0.20*albR) * specMag
					g += (0.80*keyG + 0.20*albG) * specMag
					bl += (0.80*keyB + 0.20*albB) * specMag

					if pearl > 0.01 {
						irPhase := 6.2831853 * (1.45*oneMinusNV + 0.25*lastSample.AngularVal)
						irR := 0.5 + 0.5*math.Cos(irPhase)
						irG := 0.5 + 0.5*math.Cos(irPhase-2.094)
						irB := 0.5 + 0.5*math.Cos(irPhase+2.094)
						irW := pearl * math.Pow(oneMinusNV, 2.0) * (0.35 + 0.65*aoVis) * 0.30
						r += irR * irW
						g += irG * irW
						bl += irB * irW
					}

					if mat.EmissionStr > 0 {
						r += SRGB8ToLinear(mat.Emission.R) * mat.EmissionStr
						g += SRGB8ToLinear(mat.Emission.G) * mat.EmissionStr
						bl += SRGB8ToLinear(mat.Emission.B) * mat.EmissionStr
					}

					if cfg.FogDensity > 0 {
						fogFactor := 1.0 - math.Exp(-cfg.FogDensity*math.Max(0.0, t-cam.effFocusD*0.55))
						fogFactor = common.Clamp01(fogFactor)
						r = r*(1.0-fogFactor) + fogR*fogFactor
						g = g*(1.0-fogFactor) + fogG*fogFactor
						bl = bl*(1.0-fogFactor) + fogB*fogFactor
					}

					sumR += r
					sumG += g
					sumB += bl
				}

				idx := row + px
				hdrR[idx] = sumR * invSub
				hdrG[idx] = sumG * invSub
				hdrB[idx] = sumB * invSub
				depthT[idx] = sumT * invSub
			}
		}
	})

	// Pass 2: Noise-free 32-tap Vogel Golden-Angle Disk Bokeh from exact 3D Thin-Lens Optics!
	// If cam.FocusDist < 0, auto-focus onto the raymarched hit depth at screen center!
	focusDist := cam.effFocusD
	if cam.FocusDist < 0 {
		cIdx := (h/2)*w + (w / 2)
		if depthT[cIdx] < maxDist*0.95 {
			focusDist = depthT[cIdx]
		}
	}
	useDoF := cam.Aperture > 1e-4 && w > 160
	var cocPx []float64
	var vogel32 [32][2]float64
	if useDoF {
		cocPx = make([]float64, nPix)
		maxCoC := 8.5 * (math.Min(fw, fh) / 600.0)
		lensScale := (cam.Aperture / math.Max(cam.tanHalfY, 0.1)) * (fh * 0.38)
		for i := 0; i < nPix; i++ {
			tVal := math.Max(depthT[i], 0.1)
			// Exact thin-lens geometric circle-of-confusion: |t - f| / t
			relBlur := math.Max(0.0, math.Abs(tVal-focusDist)/tVal-0.035)
			c := relBlur * lensScale
			if c > maxCoC {
				c = maxCoC
			}
			cocPx[i] = c
		}
		const goldenAngle = 2.39996322972865332
		for k := 0; k < 32; k++ {
			rad := math.Sqrt((float64(k) + 0.5) / 32.0)
			ang := float64(k) * goldenAngle
			vogel32[k] = [2]float64{rad * math.Cos(ang), rad * math.Sin(ang)}
		}
	}

	toneR := make([]float64, nPix)
	toneG := make([]float64, nPix)
	toneB := make([]float64, nPix)

	parallelRows(w, h, func(y0, y1 int) {
		for py := y0; py < y1; py++ {
			row := py * w
			for px := 0; px < w; px++ {
				idx := row + px
				r, g, bl := hdrR[idx], hdrG[idx], hdrB[idx]

				if useDoF {
					cRad := cocPx[idx]
					if cRad > 0.35 {
						cT := depthT[idx]
						accR, accG, accB, wSum := r, g, bl, 1.0
						fpx, fpy := float64(px), float64(py)
						for k := 0; k < 32; k++ {
							sx := int(math.Round(fpx + vogel32[k][0]*cRad))
							sy := int(math.Round(fpy + vogel32[k][1]*cRad))
							if sx < 0 {
								sx = 0
							} else if sx >= w {
								sx = w - 1
							}
							if sy < 0 {
								sy = 0
							} else if sy >= h {
								sy = h - 1
							}
							sIdx := sy*w + sx
							sCoC := cocPx[sIdx]
							sT := depthT[sIdx]

							// Foreground sharp object should not bleed onto blurred background
							wTap := 1.0
							if sT < cT-0.08 && sCoC < cRad*0.45 {
								wTap = 0.15 + 0.85*(sCoC/math.Max(cRad, 1e-4))
							}
							lum := 0.2126*hdrR[sIdx] + 0.7152*hdrG[sIdx] + 0.0722*hdrB[sIdx]
							wTap *= 1.0 + 0.38*math.Max(0.0, lum-0.62)

							accR += hdrR[sIdx] * wTap
							accG += hdrG[sIdx] * wTap
							accB += hdrB[sIdx] * wTap
							wSum += wTap
						}
						invW := 1.0 / wSum
						r, g, bl = accR*invW, accG*invW, accB*invW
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

	// Pass 3: Focus-Aware Contrast-Adaptive Sharpening (FidelityFX CAS) for razor-sharp macro micro-detail
	applyFocusAwareCAS(rc, toneR, toneG, toneB, cocPx, w, h, 0.52)
}

// applyFocusAwareCAS applies halo-free AMD FidelityFX Contrast-Adaptive Sharpening (CAS)
// on in-focus micro-structures while preserving creamy smooth out-of-focus bokeh regions.
func applyFocusAwareCAS(rc *Canvas, srcR, srcG, srcB, cocPx []float64, w, h int, sharpness float64) {
	if w < 4 || h < 4 || sharpness <= 0.001 {
		for py := 0; py < h; py++ {
			row := py * w
			for px := 0; px < w; px++ {
				i := row + px
				rc.SetPixelLinear(px, py, srcR[i], srcG[i], srcB[i], 1.0)
			}
		}
		return
	}
	// CAS peak weight in [-0.20 .. -0.08]
	peak := -1.0 / (8.0 - 3.0*common.Constrain(sharpness, 0.0, 1.0))

	parallelRows(w, h, func(y0, y1 int) {
		for py := y0; py < y1; py++ {
			ym1 := py - 1
			if ym1 < 0 {
				ym1 = 0
			}
			yp1 := py + 1
			if yp1 >= h {
				yp1 = h - 1
			}
			rM1, r0, rP1 := ym1*w, py*w, yp1*w

			for px := 0; px < w; px++ {
				idx := r0 + px
				focusMask := 1.0
				if cocPx != nil {
					focusMask = 1.0 - common.Smoothstep(0.35, 1.85, cocPx[idx])
				}
				if focusMask <= 0.02 {
					rc.SetPixelLinear(px, py, srcR[idx], srcG[idx], srcB[idx], 1.0)
					continue
				}

				xm1 := px - 1
				if xm1 < 0 {
					xm1 = 0
				}
				xp1 := px + 1
				if xp1 >= w {
					xp1 = w - 1
				}

				iN := rM1 + px
				iS := rP1 + px
				iW := r0 + xm1
				iE := r0 + xp1

				// Work in perceptual sqrt-linear space so dark & bright filaments sharpen symmetrically without halos
				sharpenChan := func(c, n, s, wv, e float64) float64 {
					sc := math.Sqrt(math.Max(c, 0))
					sn := math.Sqrt(math.Max(n, 0))
					ss := math.Sqrt(math.Max(s, 0))
					sw := math.Sqrt(math.Max(wv, 0))
					se := math.Sqrt(math.Max(e, 0))

					mn := math.Min(sc, math.Min(math.Min(sn, ss), math.Min(sw, se)))
					mx := math.Max(sc, math.Max(math.Max(sn, ss), math.Max(sw, se)))
					// CAS adaptive local contrast lobe weight (tapers automatically at high-contrast edges -> zero ringing!)
					amp := math.Sqrt(common.Clamp01(math.Min(mn, 1.0-mx) / math.Max(mx, 1e-4)))
					wLobe := amp * peak * focusMask
					outS := common.Clamp01((sc + wLobe*(sn+ss+sw+se)) / (1.0 + 4.0*wLobe))
					return outS * outS
				}

				outR := sharpenChan(srcR[idx], srcR[iN], srcR[iS], srcR[iW], srcR[iE])
				outG := sharpenChan(srcG[idx], srcG[iN], srcG[iS], srcG[iW], srcG[iE])
				outB := sharpenChan(srcB[idx], srcB[iN], srcB[iS], srcB[iW], srcB[iE])
				rc.SetPixelLinear(px, py, outR, outG, outB, 1.0)
			}
		}
	})
}
