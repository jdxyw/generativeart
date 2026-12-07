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

type haeckelRadiolaria struct {
	shellDepth int
	spines     int
	glow       float64
}

// NewHaeckelRadiolaria returns a HaeckelRadiolaria generator inspired by Ernst Haeckel's
// 1904 Kunstformen der Natur (Plate 61 Phaeodaria / Plate 91 Spumellaria):
// a 64-bit Linear HDR Dark-Field Optical Microscopy simulation of a 3D concentric
// Goldberg-geodesic perforated opaline silica endoskeleton, counter-rotating champagne-gold
// medullary lattice cage, luminous rose-coral protoplasmic nucleolus, and fluted radial
// crystal spicules with Aulacantha-style verticil cross-barbs suspended in an abyssal void.
func NewHaeckelRadiolaria(shellDepth int, spines int, glow float64) *haeckelRadiolaria {
	if shellDepth <= 0 {
		shellDepth = 3
	}
	if spines <= 0 {
		spines = 20
	}
	if glow <= 0 {
		glow = 1.0
	}
	return &haeckelRadiolaria{
		shellDepth: common.ConstrainInt(shellDepth, 2, 4),
		spines:     common.ConstrainInt(spines, 6, 32),
		glow:       common.Constrain(glow, 0.35, 2.5),
	}
}

type radiolariaSeg3D struct {
	p0, p1     render.Vec3
	r0, r1     float64 // screen-space radius in normalized minDim units (multiplied by minDim)
	col0, col1 [3]float64
	energy     float64
	layer      int // 0: outer silica lattice, 1: pore bevel filigree, 2: inner gold cage, 3: core/trabeculae, 4: radial spicule
}

type radiolariaProjSeg struct {
	x0, y0, z0 float64
	x1, y1, z1 float64
	rad0, rad1 float64
	c0, c1     [3]float64
	energy     float64
	layer      int
	minX, maxX int
	minY, maxY int
}

// Generative renders the static HaeckelRadiolaria dark-field microscopy plate.
func (hr *haeckelRadiolaria) Generative(c *generativeart.Canva) {
	hr.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping HaeckelRadiolaria animation.
func (hr *haeckelRadiolaria) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	minDim := math.Min(fw, fh)

	// Seamless 360° phase wrapping: phase=0.0 and phase=1.0 both map to p=0.0 exactly.
	p := phase - math.Floor(phase)
	phi := 2.0 * math.Pi * p

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// Resolve palette via Oklab cyclic gradient (defaults to Biolum dark-field microscopy palette)
	palGrad := render.ResolveCyclicGradient(
		c.Opts().ColorSchema(),
		common.Biolum,
		color.RGBA{R: 12, G: 52, B: 116, A: 255},  // 0.00: Deep Abyssal Sapphire
		color.RGBA{R: 24, G: 192, B: 238, A: 255}, // 0.25: Bioluminescent Cerulean-Cyan
		color.RGBA{R: 152, G: 252, B: 244, A: 255}, // 0.50: Opaline Ice-Aquamarine Silica
		color.RGBA{R: 248, G: 212, B: 126, A: 255}, // 0.75: Warm Champagne-Gold Medullary Cage
		color.RGBA{R: 255, G: 112, B: 142, A: 255}, // 0.90: Luminous Rose-Coral Nucleolus
		color.RGBA{R: 12, G: 52, B: 116, A: 255},  // 1.00: Wrap
	)

	// Explicitly mix curated stops with explicit museum dark-field microscopy colors so that
	// common.Biolum's 6 stops map to authentic Abyssal Sapphire, Cerulean-Cyan, Opaline Ice-Glass,
	// Warm Champagne-Gold (instead of 0.75 Rose-Magenta!), and Soft Peach-Coral Nucleolus!
	blendLin := func(t float64, curWeight float64, ref color.RGBA, boost float64) [3]float64 {
		cPal := palGrad.SampleOklab(t - math.Floor(t))
		mixed := render.LerpOklab(cPal, ref, curWeight)
		r, g, b, _ := render.ColorToLinearRGB(mixed)
		return [3]float64{r * boost, g * boost, b * boost}
	}

	colSapphire := blendLin(0.16, 0.55, color.RGBA{R: 14, G: 64, B: 156, A: 255}, 1.05)
	colCyan := blendLin(0.34, 0.52, color.RGBA{R: 28, G: 206, B: 244, A: 255}, 1.18)
	colOpalIce := blendLin(0.42, 0.62, color.RGBA{R: 168, G: 248, B: 252, A: 255}, 1.34)
	colPearlWhite := [3]float64{
		colOpalIce[0]*0.32 + 0.88,
		colOpalIce[1]*0.32 + 0.94,
		colOpalIce[2]*0.32 + 0.98,
	}
	colChampagne := blendLin(0.66, 0.65, color.RGBA{R: 252, G: 216, B: 124, A: 255}, 1.32)
	colAmberGold := blendLin(0.64, 0.65, color.RGBA{R: 244, G: 174, B: 68, A: 255}, 1.16)
	colRoseCoral := blendLin(0.76, 0.58, color.RGBA{R: 248, G: 116, B: 108, A: 255}, 1.20)
	colCoralGold := [3]float64{
		colRoseCoral[0]*0.42 + colChampagne[0]*0.58,
		colRoseCoral[1]*0.42 + colChampagne[1]*0.58,
		colRoseCoral[2]*0.42 + colChampagne[2]*0.58,
	}

	// =========================================================================
	// 1. Construct Base Icosahedron (12 vertices, 20 faces, 30 edges)
	// =========================================================================
	golden := (1.0 + math.Sqrt(5.0)) * 0.5
	rawVerts := [12]render.Vec3{
		render.V3(-1, golden, 0), render.V3(1, golden, 0), render.V3(-1, -golden, 0), render.V3(1, -golden, 0),
		render.V3(0, -1, golden), render.V3(0, 1, golden), render.V3(0, -1, -golden), render.V3(0, 1, -golden),
		render.V3(golden, 0, -1), render.V3(golden, 0, 1), render.V3(-golden, 0, -1), render.V3(-golden, 0, 1),
	}
	var icoVerts [12]render.Vec3
	for i, v := range rawVerts {
		icoVerts[i] = v.Normalize()
	}
	icoFaces := [20][3]int{
		{0, 11, 5}, {0, 5, 1}, {0, 1, 7}, {0, 7, 10}, {0, 10, 11},
		{1, 5, 9}, {5, 11, 4}, {11, 10, 2}, {10, 7, 6}, {7, 1, 8},
		{3, 9, 4}, {3, 4, 2}, {3, 2, 6}, {3, 6, 8}, {3, 8, 9},
		{4, 9, 5}, {2, 4, 11}, {6, 2, 10}, {8, 6, 7}, {9, 8, 1},
	}

	// Rotations for seamless 360° loop:
	// Outer shell rotates by +phi around Y with a gentle harmonic nutation in X and Z.
	// Middle cage counter-rotates by -phi around Y.
	// Inner nucleolus breathes gently with sin(phi).
	tiltOuterX := 0.32 + 0.14*math.Sin(phi)
	tiltOuterZ := 0.16 + 0.12*math.Cos(phi)
	rotOuterY := 0.38 + phi

	tiltMidX := -0.26 + 0.15*math.Cos(phi)
	tiltMidZ := -0.14 * math.Sin(phi)
	rotMidY := -0.44 - phi

	pulseCore := 1.0 + 0.042*math.Sin(phi)

	xformOuter := func(v render.Vec3) render.Vec3 {
		return v.RotateY(rotOuterY).RotateX(tiltOuterX).RotateZ(tiltOuterZ)
	}
	xformMid := func(v render.Vec3) render.Vec3 {
		return v.RotateY(rotMidY).RotateX(tiltMidX).RotateZ(tiltMidZ)
	}

	var segs []radiolariaSeg3D
	addSeg := func(a, b render.Vec3, r0, r1 float64, c0, c1 [3]float64, energy float64, layer int) {
		segs = append(segs, radiolariaSeg3D{
			p0: a, p1: b, r0: r0, r1: r1, col0: c0, col1: c1, energy: energy, layer: layer,
		})
	}

	// Helper to add a 3-segment organically tapered silica strut (graceful Haeckel hourglass meniscus:
	// flared siliceous vertex collars that narrow smoothly to a razor-slender opaline glass waist)
	addTaperedStrut := func(a, b render.Vec3, baseRad float64, cEnd, cMid [3]float64, energy float64, layer int) {
		lenA := a.Len()
		lenB := b.Len()
		m1 := a.Scale(0.72).Add(b.Scale(0.28)).Normalize().Scale(lenA*0.72 + lenB*0.28)
		m2 := a.Scale(0.28).Add(b.Scale(0.72)).Normalize().Scale(lenA*0.28 + lenB*0.72)
		rCollar := baseRad * 1.48
		rWaist := baseRad * 0.62
		addSeg(a, m1, rCollar, rWaist, cEnd, cMid, energy, layer)
		addSeg(m1, m2, rWaist, rWaist, cMid, cMid, energy*0.92, layer)
		addSeg(m2, b, rWaist, rCollar, cMid, cEnd, energy, layer)
	}

	// =========================================================================
	// 2. Outer Perforated Goldberg-Geodesic Silica Endoskeleton (R = 0.340)
	// =========================================================================
	outerR := 0.340
	freq := hr.shellDepth + 1 // default shellDepth=3 -> freq=4 (162 dual hexagonal/pentagonal pores)

	// Subdivide each icosahedral triangle into freq^2 micro-triangles and connect their
	// spherical centroids across shared edges to form the exact Dual Goldberg Hexagonal/Pentagonal Lattice!
	type edgeKey struct {
		ax, ay, az int
		bx, by, bz int
	}
	quantVec := func(v render.Vec3) (int, int, int) {
		return int(math.Round(v.X * 10000)), int(math.Round(v.Y * 10000)), int(math.Round(v.Z * 10000))
	}
	makeEdgeKey := func(u, v render.Vec3) edgeKey {
		ax, ay, az := quantVec(u)
		bx, by, bz := quantVec(v)
		if ax > bx || (ax == bx && (ay > by || (ay == by && az > bz))) {
			ax, bx = bx, ax
			ay, by = by, ay
			az, bz = bz, az
		}
		return edgeKey{ax, ay, az, bx, by, bz}
	}

	edgeDualMap := make(map[edgeKey][]render.Vec3, 20*freq*freq*2)
	type poreRing struct {
		center  render.Vec3
		corners []render.Vec3
	}
	type vertKey struct{ x, y, z int }
	poreMap := make(map[vertKey]*poreRing, 10*freq*freq+12)

	shellRadiusAt := func(dir render.Vec3) float64 {
		// Gentle spherical harmonic undulation so the geodesic sphere remains stately and crystalline
		harm := 0.0055 * (3.0*dir.Y*dir.Y - 1.0) * math.Cos(5.0*math.Atan2(dir.Z, dir.X))
		return outerR + harm
	}

	gridPt := func(v0, v1, v2 render.Vec3, i, j int, f int) render.Vec3 {
		k := f - i - j
		p := v0.Scale(float64(i)).Add(v1.Scale(float64(j))).Add(v2.Scale(float64(k))).Normalize()
		return p.Scale(shellRadiusAt(p))
	}

	registerMicroTri := func(a, b, d render.Vec3) {
		centroid := a.Add(b).Add(d).Normalize()
		cPt := centroid.Scale(shellRadiusAt(centroid))

		for _, ek := range [3]edgeKey{makeEdgeKey(a, b), makeEdgeKey(b, d), makeEdgeKey(d, a)} {
			edgeDualMap[ek] = append(edgeDualMap[ek], cPt)
		}
		for _, v := range [3]render.Vec3{a, b, d} {
			vx, vy, vz := quantVec(v)
			vk := vertKey{vx, vy, vz}
			pr, ok := poreMap[vk]
			if !ok {
				pr = &poreRing{center: v}
				poreMap[vk] = pr
			}
			pr.corners = append(pr.corners, cPt)
		}
	}

	for _, f := range icoFaces {
		v0, v1, v2 := icoVerts[f[0]], icoVerts[f[1]], icoVerts[f[2]]
		for i := 0; i < freq; i++ {
			for j := 0; j < freq-i; j++ {
				a := gridPt(v0, v1, v2, i, j, freq)
				b := gridPt(v0, v1, v2, i+1, j, freq)
				d := gridPt(v0, v1, v2, i, j+1, freq)
				registerMicroTri(a, b, d)
				if i+j+1 < freq {
					e := gridPt(v0, v1, v2, i+1, j+1, freq)
					registerMicroTri(b, e, d)
				}
			}
		}
	}

	// Emit all Dual Goldberg hexagonal/pentagonal primary silica struts
	strutRad := 0.00168
	for _, pair := range edgeDualMap {
		if len(pair) == 2 {
			p0 := xformOuter(pair[0])
			p1 := xformOuter(pair[1])
			addTaperedStrut(p0, p1, strutRad, colPearlWhite, colOpalIce, 1.16, 0)
		}
	}

	// Order corners around each pore center & emit rounded organic silica meniscus pore collars
	// (each polygon corner is bridged by a delicate curved fillet chord, rounding the sharp
	// hexagonal/pentagonal vertices into authentic biological radiolarian circular apertures!)
	for _, pr := range poreMap {
		n := len(pr.corners)
		if n < 5 {
			continue
		}
		uNorm := pr.center.Normalize()
		ref := render.V3(0, 1, 0)
		if math.Abs(uNorm.Y) > 0.9 {
			ref = render.V3(1, 0, 0)
		}
		t1 := uNorm.Cross(ref).Normalize()
		t2 := uNorm.Cross(t1).Normalize()

		// Sort corners by angle in tangent plane
		for i := 0; i < n-1; i++ {
			for j := i + 1; j < n; j++ {
				dI := pr.corners[i].Sub(pr.center)
				dJ := pr.corners[j].Sub(pr.center)
				angI := math.Atan2(dI.Dot(t2), dI.Dot(t1))
				angJ := math.Atan2(dJ.Dot(t2), dJ.Dot(t1))
				if angJ < angI {
					pr.corners[i], pr.corners[j] = pr.corners[j], pr.corners[i]
				}
			}
		}

		if n > 8 {
			n = 8
		}
		// Construct a smooth 2*n rounded aperture rim by placing two points along each polygon edge
		// (at 33% and 67% between adjacent corners, pulled 20% inward toward pore center so every
		// hexagonal/pentagonal cell frames a round biological silica pore aperture)
		var rimPts [16]render.Vec3
		for i := 0; i < n; i++ {
			next := (i + 1) % n
			cA := pr.corners[i]
			cB := pr.corners[next]
			e1 := cA.Scale(0.67).Add(cB.Scale(0.33)).Scale(0.80).Add(pr.center.Scale(0.20))
			e2 := cA.Scale(0.33).Add(cB.Scale(0.67)).Scale(0.80).Add(pr.center.Scale(0.20))
			rimPts[2*i] = xformOuter(e1)
			rimPts[2*i+1] = xformOuter(e2)
		}
		totalRim := 2 * n
		for k := 0; k < totalRim; k++ {
			nextK := (k + 1) % totalRim
			isCornerFillet := (k % 2) == 1
			radRim := strutRad * 0.56
			eRim := 0.78
			cA := colOpalIce
			cB := colCyan
			if isCornerFillet {
				// Corner meniscus web is thicker and brighter where 3 primary struts meet
				radRim = strutRad * 0.68
				eRim = 0.94
				cA = colPearlWhite
				cB = colOpalIce
			}
			addSeg(rimPts[k], rimPts[nextK], radRim, radRim, cA, cB, eRim, 1)
		}
	}

	// =========================================================================
	// 3. Middle Counter-Rotating Champagne-Gold Medullary Cage (R = 0.206)
	// =========================================================================
	if hr.shellDepth >= 2 {
		midR := 0.206
		midFreq := 2
		midEdgeMap := make(map[edgeKey][2]render.Vec3, 120)
		addMidEdge := func(u, v render.Vec3) {
			ek := makeEdgeKey(u, v)
			midEdgeMap[ek] = [2]render.Vec3{u, v}
		}
		for _, f := range icoFaces {
			v0, v1, v2 := icoVerts[f[0]], icoVerts[f[1]], icoVerts[f[2]]
			for i := 0; i < midFreq; i++ {
				for j := 0; j < midFreq-i; j++ {
					a := v0.Scale(float64(i)).Add(v1.Scale(float64(j))).Add(v2.Scale(float64(midFreq-i-j))).Normalize().Scale(midR)
					b := v0.Scale(float64(i+1)).Add(v1.Scale(float64(j))).Add(v2.Scale(float64(midFreq-i-1-j))).Normalize().Scale(midR)
					d := v0.Scale(float64(i)).Add(v1.Scale(float64(j+1))).Add(v2.Scale(float64(midFreq-i-j-1))).Normalize().Scale(midR)
					addMidEdge(a, b)
					addMidEdge(b, d)
					addMidEdge(d, a)
				}
			}
		}
		midRad := 0.00162
		for _, pair := range midEdgeMap {
			p0 := xformMid(pair[0])
			p1 := xformMid(pair[1])
			addTaperedStrut(p0, p1, midRad, colChampagne, colAmberGold, 1.12, 2)
		}

		// 12 Radial Siliceous Trabeculae (internal suspension beams linking inner cage to outer shell)
		for _, v := range icoVerts {
			inPt := xformMid(v.Scale(midR * 0.97))
			outPt := xformOuter(v.Scale(outerR * 0.97))
			midBridge := inPt.Scale(0.52).Add(outPt.Scale(0.48))
			addSeg(inPt, midBridge, 0.00145, 0.00095, colChampagne, colOpalIce, 0.84, 3)
			addSeg(midBridge, outPt, 0.00095, 0.00155, colOpalIce, colCyan, 0.88, 3)
		}
	}

	// =========================================================================
	// 4. Inner Bioluminescent Rose-Coral & Gold Protoplasmic Capsule (R = 0.104)
	// =========================================================================
	coreR := 0.104 * pulseCore
	if hr.shellDepth >= 3 {
		// Delicate icosahedral inner medullary capsule (30 clean edges + 12 radial spokes,
		// avoiding dense face triangulation so the glowing nucleolus remains pristine and airy)
		innerEdgeMap := make(map[edgeKey][2]render.Vec3, 30)
		for _, f := range icoFaces {
			a := icoVerts[f[0]].Scale(coreR)
			b := icoVerts[f[1]].Scale(coreR)
			d := icoVerts[f[2]].Scale(coreR)
			innerEdgeMap[makeEdgeKey(a, b)] = [2]render.Vec3{a, b}
			innerEdgeMap[makeEdgeKey(b, d)] = [2]render.Vec3{b, d}
			innerEdgeMap[makeEdgeKey(d, a)] = [2]render.Vec3{d, a}
		}
		for _, pair := range innerEdgeMap {
			p0 := xformMid(pair[0])
			p1 := xformMid(pair[1])
			addTaperedStrut(p0, p1, 0.00132, colChampagne, colCoralGold, 0.96, 3)
		}
		for _, v := range icoVerts {
			cIn := xformMid(v.Scale(coreR * 0.36))
			cOut := xformMid(v.Scale(coreR * 0.98))
			addSeg(cIn, cOut, 0.00150, 0.00098, colRoseCoral, colChampagne, 0.92, 3)
		}
	}

	// =========================================================================
	// 5. Graceful Fluted Radial Silica Spicules & Verticil Cross-Barbs
	// =========================================================================
	// Collect up to 32 symmetric radial axes: 12 icosahedral vertices + 20 face centers
	var spineDirs []render.Vec3
	for _, v := range icoVerts {
		spineDirs = append(spineDirs, v)
	}
	for _, f := range icoFaces {
		fc := icoVerts[f[0]].Add(icoVerts[f[1]]).Add(icoVerts[f[2]]).Normalize()
		spineDirs = append(spineDirs, fc)
	}
	nSpines := hr.spines
	if nSpines > len(spineDirs) {
		nSpines = len(spineDirs)
	}

	for idx := 0; idx < nSpines; idx++ {
		dir := spineDirs[idx]
		isPrimary := idx < 12
		rShell := shellRadiusAt(dir)
		baseR := rShell * 0.982
		tipR := 0.506
		baseThick := 0.0038
		if !isPrimary {
			tipR = 0.468
			baseThick = 0.0028
		}

		// Orthogonal tangent frame around dir for 3-bladed pyramidal buttresses and verticil barbs
		ref := render.V3(0, 1, 0)
		if math.Abs(dir.Y) > 0.9 {
			ref = render.V3(1, 0, 0)
		}
		u1 := dir.Cross(ref).Normalize()
		u2 := dir.Cross(u1).Normalize()

		// 3-bladed pyramidal buttress struts anchoring the spine base to the surrounding shell wall
		for b := 0; b < 3; b++ {
			ang := float64(b) * (2.0 * math.Pi / 3.0)
			tangent := u1.Scale(math.Cos(ang)).Add(u2.Scale(math.Sin(ang)))
			footDir := dir.Scale(rShell).Add(tangent.Scale(0.032)).Normalize()
			foot := xformOuter(footDir.Scale(shellRadiusAt(footDir)))
			collar := xformOuter(dir.Scale(rShell + 0.030))
			addSeg(foot, collar, 0.00195, 0.00245, colOpalIce, colPearlWhite, 1.24, 4)
		}

		// Subdivide main spicule shaft into 8 segments for smooth exponential base flare + razor-sharp needle tip
		const shaftSteps = 8
		for s := 0; s < shaftSteps; s++ {
			t0 := float64(s) / float64(shaftSteps)
			t1 := float64(s+1) / float64(shaftSteps)
			r0 := baseR + (tipR-baseR)*t0
			r1 := baseR + (tipR-baseR)*t1

			p0 := xformOuter(dir.Scale(r0))
			p1 := xformOuter(dir.Scale(r1))

			// Graceful Haeckel spicule silhouette: sculpted mid-shaft body tapering to a continuous crystal point
			w0 := baseThick * (math.Pow(1.0-t0, 0.88)*0.89 + 0.11)
			w1 := baseThick * (math.Pow(1.0-t1, 0.88)*0.89 + 0.11)

			c0 := colPearlWhite
			c1 := colOpalIce
			if t0 > 0.42 {
				c0 = colOpalIce
				c1 = colChampagne
			}
			if t0 > 0.74 {
				c0 = colChampagne
				c1 = colPearlWhite
			}
			// Boost energy slightly along the thin distal needle so the sub-pixel tip gleams continuously without dotting
			tipEnergy := 1.54 * (1.0 - 0.04*t0)
			addSeg(p0, p1, w0, w1, c0, c1, tipEnergy, 4)
		}

		// Three tiers of Aulacantha-style curved verticil cross-apophyses (barbs)
		tiers := []struct {
			tPos  float64
			span  float64
			flare float64
		}{
			{0.34, 0.028, 0.014},
			{0.58, 0.020, 0.010},
			{0.78, 0.012, 0.006},
		}
		for tIdx, tr := range tiers {
			if !isPrimary && tIdx == 2 {
				continue
			}
			rHub := baseR + (tipR-baseR)*tr.tPos
			hubPt := xformOuter(dir.Scale(rHub))
			for b := 0; b < 3; b++ {
				ang := float64(b)*(2.0*math.Pi/3.0) + float64(tIdx)*0.52
				tan := u1.Scale(math.Cos(ang)).Add(u2.Scale(math.Sin(ang)))
				barbMid := xformOuter(dir.Scale(rHub + tr.flare*0.42).Add(tan.Scale(tr.span * 0.54)))
				barbTip := xformOuter(dir.Scale(rHub + tr.flare).Add(tan.Scale(tr.span)))
				addSeg(hubPt, barbMid, 0.00142, 0.00095, colPearlWhite, colOpalIce, 1.15, 4)
				addSeg(barbMid, barbTip, 0.00095, 0.00048, colOpalIce, colChampagne, 1.02, 4)
			}
		}
	}

	// =========================================================================
	// 6. Project 3D Segments with Perspective & Precompute Tight 2D Bounding Boxes
	// =========================================================================
	camZ := 1.66
	fovScale := 1.34 * minDim // Maps r=0.506 neatly to ~0.438*minDim (generous dark-field margin)
	cx, cy := 0.5*fw, 0.5*fh

	projSegs := make([]radiolariaProjSeg, 0, len(segs))
	for _, s := range segs {
		d0 := camZ - s.p0.Z
		d1 := camZ - s.p1.Z
		if d0 < 0.2 || d1 < 0.2 {
			continue
		}
		inv0 := fovScale / d0
		inv1 := fovScale / d1
		x0 := cx + s.p0.X*inv0
		y0 := cy - s.p0.Y*inv0
		x1 := cx + s.p1.X*inv1
		y1 := cy - s.p1.Y*inv1

		// Perspective-scaled radius in pixels, with slight depth-of-field softening on rear hemisphere
		dof0 := 1.0
		if s.p0.Z < 0 {
			dof0 = 1.0 + 0.38*(-s.p0.Z/outerR)
		}
		dof1 := 1.0
		if s.p1.Z < 0 {
			dof1 = 1.0 + 0.38*(-s.p1.Z/outerR)
		}
		minClamp := 0.45
		if s.layer == 4 {
			// Ensure continuous sub-pixel anti-aliasing along diagonal needle tips without stipple beading
			minClamp = 0.42
		} else if s.layer == 1 {
			minClamp = 0.40
		}
		rad0 := math.Max(minClamp, s.r0*inv0*dof0)
		rad1 := math.Max(minClamp, s.r1*inv1*dof1)

		maxRad := math.Max(rad0, rad1) * 2.65
		minX := int(math.Floor(math.Min(x0, x1) - maxRad))
		maxX := int(math.Ceil(math.Max(x0, x1) + maxRad))
		minY := int(math.Floor(math.Min(y0, y1) - maxRad))
		maxY := int(math.Ceil(math.Max(y0, y1) + maxRad))
		if maxX < 0 || minX >= w || maxY < 0 || minY >= h {
			continue
		}
		if minX < 0 {
			minX = 0
		}
		if maxX >= w {
			maxX = w - 1
		}
		if minY < 0 {
			minY = 0
		}
		if maxY >= h {
			maxY = h - 1
		}

		projSegs = append(projSegs, radiolariaProjSeg{
			x0: x0, y0: y0, z0: s.p0.Z,
			x1: x1, y1: y1, z1: s.p1.Z,
			rad0: rad0, rad1: rad1,
			c0: s.col0, c1: s.col1,
			energy: s.energy,
			layer:  s.layer,
			minX:   minX, maxX: maxX,
			minY:   minY, maxY: maxY,
		})
	}

	// =========================================================================
	// 7. Parallel Row-Bucketed 64-Bit Linear HDR Dark-Field Optical Rasterizer
	// =========================================================================
	hdrR := make([]float64, w*h)
	hdrG := make([]float64, w*h)
	hdrB := make([]float64, w*h)

	// Bucket projected segments into horizontal bands of 16 rows so goroutines run lock-free!
	const bandH = 16
	numBands := (h + bandH - 1) / bandH
	bandBuckets := make([][]int, numBands)
	for idx, ps := range projSegs {
		b0 := ps.minY / bandH
		b1 := ps.maxY / bandH
		for b := b0; b <= b1; b++ {
			bandBuckets[b] = append(bandBuckets[b], idx)
		}
	}

	numWorkers := runtime.NumCPU()
	if numWorkers > numBands {
		numWorkers = numBands
	}
	var wg sync.WaitGroup
	bandCh := make(chan int, numBands)
	for b := 0; b < numBands; b++ {
		bandCh <- b
	}
	close(bandCh)

	coreScreenR := (coreR * fovScale / camZ)
	midScreenR := (0.206 * fovScale / camZ)
	outerScreenR := (outerR * fovScale / camZ)
	glowGain := hr.glow

	for wIdx := 0; wIdx < numWorkers; wIdx++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for band := range bandCh {
				yStart := band * bandH
				yEnd := yStart + bandH
				if yEnd > h {
					yEnd = h
				}

				// 1) Initialize Dark-Field Optical Microscopy Background + Volumetric Nucleolus & Shell Caustic Halo
				for py := yStart; py < yEnd; py++ {
					dy := float64(py) + 0.5 - cy
					for px := 0; px < w; px++ {
						dx := float64(px) + 0.5 - cx
						rPx := math.Hypot(dx, dy)
						rNorm := rPx / (0.5 * minDim)

						// Deep abyssal dark-field midnight ground (#02050E -> #040F22)
						bgFade := math.Exp(-rNorm * rNorm * 1.95)
						bR := 0.0010 + 0.0038*bgFade*colSapphire[0]
						bG := 0.0024 + 0.0058*bgFade*colSapphire[1]
						bB := 0.0068 + 0.0122*bgFade*colSapphire[2]

						// Subtle dark-field optical condenser ring glow at the outer silica shell rim
						shellRimDist := math.Abs(rPx-outerScreenR) / math.Max(1.0, outerScreenR)
						condenserHalo := math.Exp(-shellRimDist*shellRimDist*24.0) * 0.036 * glowGain
						bR += condenserHalo * colCyan[0]
						bG += condenserHalo * colCyan[1]
						bB += condenserHalo * colCyan[2]

						// Subtle warm champagne-gold Fresnel halo around the middle medullary cage rim
						if rPx < midScreenR*1.45 {
							midRimDist := math.Abs(rPx-midScreenR) / math.Max(1.0, midScreenR)
							midHalo := math.Exp(-midRimDist*midRimDist*22.0) * 0.038 * glowGain
							bR += midHalo * colChampagne[0]
							bG += midHalo * colChampagne[1]
							bB += midHalo * colChampagne[2]
						}

						// Translucent bioluminescent nucleolus core glow (warm rose-coral & champagne-gold protoplasm)
						if rPx < coreScreenR*2.25 {
							uCore := rPx / math.Max(1.0, coreScreenR)
							coreBody := math.Exp(-uCore*uCore*1.85) * 0.165 * glowGain
							// Warm gold-pearl nuclear inner spark + delicate cortical membrane rim at uCore ≈ 0.88
							innerSpark := math.Exp(-uCore*uCore*6.5) * 0.115 * glowGain
							membrane := math.Exp(-math.Pow((uCore-0.88)/0.15, 2.0)) * 0.125 * glowGain
							bR += coreBody*colRoseCoral[0] + innerSpark*colChampagne[0] + membrane*colChampagne[0]
							bG += coreBody*colRoseCoral[1] + innerSpark*colChampagne[1] + membrane*colChampagne[1]
							bB += coreBody*colRoseCoral[2] + innerSpark*colChampagne[2] + membrane*colChampagne[2]
						}

						idx := py*w + px
						hdrR[idx] = bR
						hdrG[idx] = bG
						hdrB[idx] = bB
					}
				}

				// 2) Accumulate 3D Opaline Glass Segments intersecting this horizontal band
				for _, segIdx := range bandBuckets[band] {
					ps := projSegs[segIdx]
					sy0 := ps.minY
					if sy0 < yStart {
						sy0 = yStart
					}
					sy1 := ps.maxY
					if sy1 >= yEnd {
						sy1 = yEnd - 1
					}

					vx := ps.x1 - ps.x0
					vy := ps.y1 - ps.y0
					lenSq := vx*vx + vy*vy

					for py := sy0; py <= sy1; py++ {
						fy := float64(py) + 0.5
						rowOff := py * w
						for px := ps.minX; px <= ps.maxX; px++ {
							fx := float64(px) + 0.5
							var t float64
							if lenSq > 1e-6 {
								t = ((fx-ps.x0)*vx + (fy-ps.y0)*vy) / lenSq
								if t < 0.0 {
									t = 0.0
								} else if t > 1.0 {
									t = 1.0
								}
							}
							qx := ps.x0 + t*vx
							qy := ps.y0 + t*vy
							dist := math.Hypot(fx-qx, fy-qy)

							rad := ps.rad0 + t*(ps.rad1-ps.rad0)
							if dist > rad*2.45 {
								continue
							}

							// Interpolate 3D depth z in [-outerR, +outerR] for strong depth-cued translucency
							z := ps.z0 + t*(ps.z1-ps.z0)
							zNorm := common.Clamp01((z + outerR) / (2.0 * outerR))
							// Back hemisphere recedes into quiet sapphire-teal shadow; front gleams like opaline glass!
							depthAtten := 0.14 + 0.86*math.Pow(zNorm, 1.65)
							if ps.layer == 2 || ps.layer == 3 {
								// Keep the inner champagne-gold medullary cage & core capsule warmly luminous through the pores
								zMid := common.Clamp01((z + 0.21) / 0.42)
								depthAtten = 0.34 + 0.66*math.Pow(zMid, 1.15)
							}

							// Hollow opaline silica glass cross-section:
							// - Razor-crisp crystalline specular core + dark-field double-walled refractive edge highlight
							// - Subtle translucent scattering sheath
							u := dist / rad
							coreProfile := math.Exp(-u * u * 3.15)
							refractRim := math.Exp(-math.Pow((u-0.72)/0.28, 2.0)) * 0.46
							haloProfile := math.Exp(-u*u*0.64) * 0.12

							// Subtle silica vertex meniscus highlight at primary lattice junctions
							nodeBead := 1.0
							if ps.layer == 0 {
								endProx := math.Min(t, 1.0-t)
								if endProx < 0.12 {
									nodeBead = 1.0 + 0.16*(1.0-endProx/0.12)
								}
							}

							weight := (coreProfile + refractRim + haloProfile) * depthAtten * ps.energy * nodeBead * 0.148 * glowGain

							// Blend segment color with deep sapphire on the rear hemisphere for authentic 3D depth
							rCol := ps.c0[0] + t*(ps.c1[0]-ps.c0[0])
							gCol := ps.c0[1] + t*(ps.c1[1]-ps.c0[1])
							bCol := ps.c0[2] + t*(ps.c1[2]-ps.c0[2])

							frontMix := 0.26 + 0.74*math.Pow(zNorm, 1.20)
							if ps.layer == 2 || ps.layer == 3 {
								frontMix = 0.68 + 0.32*zNorm
							}
							rFinal := rCol*frontMix + colSapphire[0]*(1.0-frontMix)*0.78
							gFinal := gCol*frontMix + colSapphire[1]*(1.0-frontMix)*0.78
							bFinal := bCol*frontMix + colSapphire[2]*(1.0-frontMix)*0.78

							// Specular crystalline white-opal glint along the front-most spine & lattice ridges
							if zNorm > 0.58 && u < 0.52 {
								spec := math.Pow((zNorm-0.58)/0.42, 1.55) * (1.0 - u/0.52) * 0.54
								rFinal += spec * 1.18
								gFinal += spec * 1.25
								bFinal += spec * 1.32
							}

							idx := rowOff + px
							hdrR[idx] += rFinal * weight
							hdrG[idx] += gFinal * weight
							hdrB[idx] += bFinal * weight
						}
					}
				}
			}
		}()
	}
	wg.Wait()

	// =========================================================================
	// 8. Two-Scale Separable Gaussian HDR Dark-Field Optical Bloom + ACES Filmic Tone Mapping
	// =========================================================================
	radTight := common.ConstrainInt(int(math.Round(minDim*0.007)), 2, 6)
	radWide := common.ConstrainInt(int(math.Round(minDim*0.024)), 5, 18)

	bloomTightR := radiolariaSeparableBlur(hdrR, w, h, radTight)
	bloomTightG := radiolariaSeparableBlur(hdrG, w, h, radTight)
	bloomTightB := radiolariaSeparableBlur(hdrB, w, h, radTight)

	bloomWideR := radiolariaSeparableBlur(hdrR, w, h, radWide)
	bloomWideG := radiolariaSeparableBlur(hdrG, w, h, radWide)
	bloomWideB := radiolariaSeparableBlur(hdrB, w, h, radWide)

	acesChannel := func(x float64) float64 {
		if x <= 0.0 {
			return 0.0
		}
		// Soft highlight shoulder compression before ACES prevents overlapping vertex nodes from clipping to flat white
		x = x / (1.0 + 0.14*x)
		const a = 2.51
		const b = 0.03
		const c = 2.43
		const d = 0.59
		const e = 0.14
		return common.Clamp01((x * (a*x + b)) / (x*(c*x+d) + e))
	}

	for py := 0; py < h; py++ {
		dy := (float64(py) + 0.5 - cy) / (0.5 * fh)
		rowOff := py * w
		for px := 0; px < w; px++ {
			dx := (float64(px) + 0.5 - cx) / (0.5 * fw)
			rVig := math.Hypot(dx, dy)
			vig := 1.0 - 0.22*common.Smoothstep(0.68, 1.35, rVig)

			idx := rowOff + px
			rLin := (hdrR[idx]*0.86 + bloomTightR[idx]*0.22 + bloomWideR[idx]*0.10) * vig
			gLin := (hdrG[idx]*0.86 + bloomTightG[idx]*0.22 + bloomWideG[idx]*0.10) * vig
			bLin := (hdrB[idx]*0.86 + bloomTightB[idx]*0.22 + bloomWideB[idx]*0.10) * vig

			rc.SetPixelLinear(px, py, acesChannel(rLin), acesChannel(gLin), acesChannel(bLin), 1.0)
		}
	}

	c.MergeRenderCanvas(rc)
}

func radiolariaSeparableBlur(src []float64, w, h, radius int) []float64 {
	if radius <= 0 {
		out := make([]float64, len(src))
		copy(out, src)
		return out
	}
	sigma := float64(radius) * 0.52
	kern := make([]float64, 2*radius+1)
	var sum float64
	for i := -radius; i <= radius; i++ {
		val := math.Exp(-float64(i*i) / (2.0 * sigma * sigma))
		kern[i+radius] = val
		sum += val
	}
	for i := range kern {
		kern[i] /= sum
	}

	tmp := make([]float64, w*h)
	out := make([]float64, w*h)

	// Horizontal pass
	for y := 0; y < h; y++ {
		row := y * w
		for x := 0; x < w; x++ {
			var acc float64
			for k := -radius; k <= radius; k++ {
				xx := x + k
				if xx < 0 {
					xx = 0
				} else if xx >= w {
					xx = w - 1
				}
				acc += src[row+xx] * kern[k+radius]
			}
			tmp[row+x] = acc
		}
	}

	// Vertical pass
	for y := 0; y < h; y++ {
		row := y * w
		for x := 0; x < w; x++ {
			var acc float64
			for k := -radius; k <= radius; k++ {
				yy := y + k
				if yy < 0 {
					yy = 0
				} else if yy >= h {
					yy = h - 1
				}
				acc += tmp[yy*w+x] * kern[k+radius]
			}
			out[row+x] = acc
		}
	}
	return out
}
