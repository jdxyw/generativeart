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

type bauhausYellowRedBlue struct {
	planes  int
	ribbons int
	grain   float64
}

// NewBauhausYellowRedBlue returns a BauhausYellowRedBlue generator that synthesizes a
// Weimar/Dessau Bauhaus dual-polarity geometric gouache, watercolor & India-ink masterpiece
// inspired by Wassily Kandinsky's "Yellow-Red-Blue" (1925) and "On White II" (1923) in
// dialogue with László Moholy-Nagy's transparency planes:
//   - Left Sunlit Architectural Realm: luminous Chrome Yellow-Gold, Sunlit Ochre, and
//     Bauhaus Vermilion-Coral rectangles, tapered trapezoids, and acute triangles crossed
//     by ruling-pen grid ladders, parallel musical chord staves, and a miniature Bauhaus
//     red/gold/black checkerboard.
//   - Central Floating Black Architectural Cross-Beam ("On White II" homage): a bold tilted
//     tapered carbon-ink lance slicing diagonally at ~-28 deg, counter-balanced by a crossing
//     crimson-vermilion beam, translucent Moholy-Nagy cross-bars, and counter-changed cream lines.
//   - Right Cosmic Lyrical Realm: a great velvety Prussian Ultramarine & Deep Indigo sphere
//     with atmospheric violet-cerulean watercolor halos, translucent emerald & royal-plum
//     subtractive overlap lenses, crescent arcs, and Kandinsky's iconic variable-width
//     serpentine calligraphic ink ribbon winding across warm cold-pressed Bauhaus rag paper.
func NewBauhausYellowRedBlue(planes int, ribbons int, grain float64) *bauhausYellowRedBlue {
	if planes <= 0 {
		planes = 16
	}
	if ribbons <= 0 {
		ribbons = 6
	}
	if grain <= 0 {
		grain = 1.0
	}
	return &bauhausYellowRedBlue{
		planes:  common.ConstrainInt(planes, 8, 32),
		ribbons: common.ConstrainInt(ribbons, 2, 12),
		grain:   common.Constrain(grain, 0.2, 2.0),
	}
}

// Generative renders the static BauhausYellowRedBlue composition.
func (byrb *bauhausYellowRedBlue) Generative(c *generativeart.Canva) {
	byrb.GenerativeFrame(c, 0, 1, 0.0)
}

type byrbGouachePlane struct {
	kind       int // 0: circle, 1: semicircle, 2: triangle, 3: ring, 4: tapered quad/rect, 5: crescent moon
	cx, cy     float64
	radius     float64
	innerR     float64
	halfW      float64
	halfH      float64
	taper      float64
	angle      float64
	cosA, sinA float64
	ax, ay     float64
	bx, by     float64
	tx, ty     float64
	r, g, b    float64
	opacity    float64
	rimBoost   float64
	subMix     float64
	inkBorder  float64
	noisePhase float64
	minX, maxX float64
	minY, maxY float64
}

type byrbInkChord struct {
	x0, y0, x1, y1 float64
	ux, uy, length float64
	thick0, thick1 float64
	r, g, b        float64
	opacity        float64
	invertDark     bool
	minX, maxX     float64
	minY, maxY     float64
}

type byrbCompassArc struct {
	cx, cy     float64
	radius     float64
	angCenter  float64
	angHalf    float64
	thick      float64
	r, g, b    float64
	opacity    float64
	hasTicks   bool
	tickFreq   float64
	minX, maxX float64
	minY, maxY float64
}

type byrbSerpentineRibbon struct {
	x0, y0, x1, y1 float64
	ux, uy, nx, ny float64
	length         float64
	amp1, freq1    float64
	amp2, freq2    float64
	phaseOff       float64
	thick0, thick1 float64
	r, g, b        float64
	isCalligraphic bool
	invertDark     bool
	minX, maxX     float64
	minY, maxY     float64
}

type byrbCheckerGrid struct {
	cx, cy     float64
	cosA, sinA float64
	cols, rows int
	cellSize   float64
	bend       float64
	minX, maxX float64
	minY, maxY float64
}

type byrbSatellite struct {
	cx, cy              float64
	radius              float64
	isRing              bool
	ringThick           float64
	hasHalo             bool
	haloR, haloG, haloB float64
	r, g, b             float64
	opacity             float64
	minX, maxX          float64
	minY, maxY          float64
}

// GenerativeFrame renders frame frameIdx of a seamless 360-degree looping BauhausYellowRedBlue animation.
func (byrb *bauhausYellowRedBlue) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)

	// Strict periodicity invariant: phase=0.0 and phase=1.0 produce bit-for-bit identical phi.
	p := phase - math.Floor(phase)
	phi := 2.0 * math.Pi * p

	seed := c.Seed()
	if seed == 0 {
		seed = 19250515
	}
	ne := common.NewNoiseEngine(seed)

	// =========================================================================
	// 1. CURATED BAUHAUS "YELLOW-RED-BLUE" & "ON WHITE II" PIGMENT PALETTE
	// =========================================================================
	cCarbon := color.RGBA{R: 18, G: 20, B: 28, A: 255}     // #12141C Deep Weimar Carbon Ink
	cCobalt := color.RGBA{R: 16, G: 72, B: 180, A: 255}    // #1048B4 Prussian Ultramarine Cobalt
	cTeal := color.RGBA{R: 14, G: 146, B: 118, A: 255}     // #0E9276 Dessau Viridian Emerald-Teal
	cVermilion := color.RGBA{R: 226, G: 42, B: 30, A: 255} // #E22A1E Bauhaus Cadmium Vermilion
	cGold := color.RGBA{R: 252, G: 204, B: 22, A: 255}     // #FCCC16 Luminous Chrome Yellow-Gold
	cCarmine := color.RGBA{R: 210, G: 42, B: 98, A: 255}   // #D22A62 Kandinsky Carmine-Crimson
	cViolet := color.RGBA{R: 92, G: 34, B: 150, A: 255}    // #5C2296 Deep Royal Violet-Plum

	userSchema := c.Opts().ColorSchema()
	blendAmt := 0.10
	if len(userSchema) > 0 {
		blendAmt = 0.28
	}
	palGrad := render.ResolveCyclicGradient(
		userSchema,
		common.Bauhaus,
		cCarbon,
		cCobalt,
		cTeal,
		cVermilion,
		cGold,
		cCarmine,
		cViolet,
		cCarbon,
	)

	colCarbon := render.LerpOklab(cCarbon, palGrad.SampleOklab(0.00), blendAmt*0.5)
	colCobalt := render.LerpOklab(cCobalt, palGrad.SampleOklab(0.16), blendAmt)
	colTeal := render.LerpOklab(cTeal, palGrad.SampleOklab(0.32), blendAmt)
	colVermilion := render.LerpOklab(cVermilion, palGrad.SampleOklab(0.48), blendAmt)
	colGold := render.LerpOklab(cGold, palGrad.SampleOklab(0.64), blendAmt)
	colCarmine := render.LerpOklab(cCarmine, palGrad.SampleOklab(0.78), blendAmt)
	colViolet := render.LerpOklab(cViolet, palGrad.SampleOklab(0.90), blendAmt)
	colPrussian := render.LerpOklab(colCarbon, colCobalt, 0.36)
	colCerulean := render.LerpOklab(colCobalt, colTeal, 0.44)

	inkR, inkG, inkB, _ := render.ColorToLinearRGB(colCarbon)
	cobR, cobG, cobB, _ := render.ColorToLinearRGB(colCobalt)
	tealR, tealG, tealB, _ := render.ColorToLinearRGB(colTeal)
	vermR, vermG, vermB, _ := render.ColorToLinearRGB(colVermilion)
	goldR, goldG, goldB, _ := render.ColorToLinearRGB(colGold)
	carmR, carmG, carmB, _ := render.ColorToLinearRGB(colCarmine)
	vioR, vioG, vioB, _ := render.ColorToLinearRGB(colViolet)
	prusR, prusG, prusB, _ := render.ColorToLinearRGB(colPrussian)
	cerR, cerG, cerB, _ := render.ColorToLinearRGB(colCerulean)

	// Warm archival cold-pressed Bauhaus rag paper (#F2ECE0)
	paperRGBA := color.RGBA{R: 242, G: 236, B: 224, A: 255}
	paperR, paperG, paperB, _ := render.ColorToLinearRGB(paperRGBA)

	// =========================================================================
	// 2. HERO RIGHT-REALM PRUSSIAN SPHERE & CENTRAL "ON WHITE II" CROSS-LANCE
	// =========================================================================
	orbBreath := 1.0 + 0.022*math.Sin(phi)
	blueOrbCX := 0.715 + 0.0035*math.Cos(phi)
	blueOrbCY := 0.425 + 0.0035*math.Sin(phi)
	blueOrbR := 0.106 * orbBreath
	blueAuraR := 0.196 * (1.0 + 0.025*math.Sin(phi-0.4))

	// Left Solar Focal Anchor (Yellow-Red-Blue's warm sunlit architectural pole)
	solarCX := 0.245 + 0.0030*math.Sin(phi)
	solarCY := 0.425 + 0.0030*math.Cos(phi)

	// Central "On White II" (1923) Floating Black Architectural Cross-Lance
	// Slicing diagonally at ~-27 deg (-0.47 rad from vertical) across open center space!
	lanceCX := 0.462 + 0.0028*math.Sin(phi+0.5)
	lanceCY := 0.415 + 0.0028*math.Cos(phi+0.5)
	lanceAng := -0.470 + 0.014*math.Sin(phi)
	lanceCos, lanceSin := math.Cos(lanceAng), math.Sin(lanceAng)
	lanceHalfH := 0.218
	lanceHalfW := 0.023
	lanceTaper := 0.30 // tapers sharply toward the lower-right point in clean paper space

	// Crossing Crimson-Vermilion Counter-Beam (orthogonal tension across the Black Lance)
	crossBeamCX := 0.458 + 0.0028*math.Cos(phi+0.8)
	crossBeamCY := 0.412 + 0.0028*math.Sin(phi+0.8)
	crossBeamAng := 1.02 + 0.014*math.Cos(phi)
	crossCos, crossSin := math.Cos(crossBeamAng), math.Sin(crossBeamAng)
	crossHalfH := 0.162
	crossHalfW := 0.015
	crossTaper := 0.54

	// =========================================================================
	// 3. TRANSLUCENT GOUACHE ARCHITECTURAL PLANES, TRIANGLES & ORBS
	// =========================================================================
	makeQuad := func(cx, cy, hw, hh, ang, taper, r, g, b, op, rim, sub, inkB, ph float64) byrbGouachePlane {
		dX := 0.0028 * math.Sin(phi+ph)
		dY := 0.0028 * math.Cos(phi+ph*1.2)
		cx += dX
		cy += dY
		ang += 0.014 * math.Sin(phi+ph)
		pad := math.Hypot(hw*math.Max(1.0, taper), hh) + 0.014
		return byrbGouachePlane{
			kind: 4, cx: cx, cy: cy, halfW: hw, halfH: hh, taper: taper,
			angle: ang, cosA: math.Cos(ang), sinA: math.Sin(ang),
			r: r, g: g, b: b,
			opacity: op, rimBoost: rim, subMix: sub, inkBorder: inkB,
			noisePhase: ph,
			minX: cx - pad, maxX: cx + pad, minY: cy - pad, maxY: cy + pad,
		}
	}

	makeTri := func(ax, ay, bx, by, tx, ty, r, g, b, op, rim, sub, inkB, ph float64) byrbGouachePlane {
		dX := 0.0030 * math.Sin(phi+ph)
		dY := 0.0030 * math.Cos(phi+ph*1.2)
		ax, ay = ax+dX*0.5, ay+dY*0.5
		bx, by = bx+dX*0.5, by+dY*0.5
		tx, ty = tx+dX, ty+dY
		minX := math.Min(ax, math.Min(bx, tx)) - 0.012
		maxX := math.Max(ax, math.Max(bx, tx)) + 0.012
		minY := math.Min(ay, math.Min(by, ty)) - 0.012
		maxY := math.Max(ay, math.Max(by, ty)) + 0.012
		return byrbGouachePlane{
			kind: 2,
			ax: ax, ay: ay, bx: bx, by: by, tx: tx, ty: ty,
			cx: (ax + bx + tx) / 3.0, cy: (ay + by + ty) / 3.0,
			r: r, g: g, b: b,
			opacity: op, rimBoost: rim, subMix: sub, inkBorder: inkB,
			noisePhase: ph,
			minX: minX, maxX: maxX, minY: minY, maxY: maxY,
		}
	}

	makeDisc := func(kind int, cx, cy, rad, inR, ang, r, g, b, op, rim, sub, inkB, ph float64) byrbGouachePlane {
		dX := 0.0032 * math.Sin(phi+ph)
		dY := 0.0032 * math.Cos(phi+ph*1.3)
		sc := 1.0 + 0.018*math.Sin(phi+ph)
		cx += dX
		cy += dY
		rad *= sc
		inR *= sc
		ang += 0.018 * math.Sin(phi+ph)
		pad := rad + 0.014
		return byrbGouachePlane{
			kind: kind, cx: cx, cy: cy, radius: rad, innerR: inR, angle: ang,
			cosA: math.Cos(ang), sinA: math.Sin(ang),
			r: r, g: g, b: b,
			opacity: op, rimBoost: rim, subMix: sub, inkBorder: inkB,
			noisePhase: ph,
			minX: cx - pad, maxX: cx + pad, minY: cy - pad, maxY: cy + pad,
		}
	}

	// Inclined baseline chord for the Left-to-Center Semicircle Triad:
	// Runs from (0.205, 0.745) to (0.525, 0.835) -> slope angle = atan2(0.090, 0.320) = 0.274167 rad.
	// Adding Pi flips the semicircle normal upward-right so all 3 arches dome cleanly UPWARD above the chord!
	triadAng := math.Atan2(0.090, 0.320) + math.Pi
	triadSway := 0.0020 * math.Sin(phi+6.0*0.65) // synchronized with rawChords[6]

	makeTriadSemi := func(uAlong, rad, r, g, b, op, ph float64) byrbGouachePlane {
		x0, y0 := 0.205+triadSway, 0.745-triadSway
		x1, y1 := 0.525-triadSway, 0.835+triadSway
		cx := x0 + uAlong*(x1-x0)
		cy := y0 + uAlong*(y1-y0)
		sc := 1.0 + 0.016*math.Sin(phi+ph)
		rad *= sc
		pad := rad + 0.012
		return byrbGouachePlane{
			kind: 1, cx: cx, cy: cy, radius: rad, angle: triadAng,
			cosA: math.Cos(triadAng), sinA: math.Sin(triadAng),
			r: r, g: g, b: b,
			opacity: op, rimBoost: 0.28, subMix: 0.74, inkBorder: 0.0008,
			noisePhase: ph,
			minX: cx - pad, maxX: cx + pad, minY: cy - pad, maxY: cy + pad,
		}
	}

	curatedPlanes := []byrbGouachePlane{
		// 0: LEFT REALM — Great Radiant Chrome Lemon-Gold Architectural Monolith Rectangle ("Yellow-Red-Blue" iconic left pole!)
		makeQuad(0.238, 0.435, 0.082, 0.172, -0.07, 0.90, goldR, goldG, goldB, 0.88, 0.30, 0.72, 0.0010, 0.2),

		// 1: LEFT-CENTER ARCHITECTURAL ANCHOR — Tall Soaring Sunlit Gold Spire Pyramid rising from horizontal baseline
		makeTri(0.195, 0.695, 0.405, 0.695, 0.285, 0.165, goldR, goldG, goldB, 0.64, 0.26, 0.72, 0.0010, 0.8),

		// 2: LEFT REALM — Translucent Cerulean-Cobalt Architectural Plane overlapping lower-right of Yellow Monolith -> Luminous Viridian-Emerald window!
		makeQuad(0.328, 0.545, 0.058, 0.088, -0.22, 0.82, cobR, cobG, cobB, 0.80, 0.30, 0.82, 0.0009, 1.4),

		// 3: LEFT REALM — Fiery Bauhaus Vermilion Disc overlapping upper-right of Yellow Monolith -> Tangerine-Scarlet lens!
		makeDisc(0, 0.312, 0.355, 0.052, 0.0, 0.0, vermR, vermG, vermB, 0.84, 0.28, 0.78, 0.0009, 2.0),

		// 4: LEFT REALM — Luminous Chrome-Gold Solar Disc & Concentric Halo Ring poised in the upper-left architectural frame
		makeDisc(3, 0.215, 0.295, 0.064, 0.038, 0.0, goldR, goldG, goldB, 0.88, 0.28, 0.72, 0.0009, 2.5),

		// 5: CENTER REALM ("On White II" Homage) — Translucent Carmine-Rose Diagonal Cross-Trapezoid behind the Black Lance
		makeQuad(0.462, 0.420, 0.082, 0.048, 0.86, 0.76, carmR, carmG, carmB, 0.78, 0.28, 0.78, 0.0008, 3.1),

		// 6: CENTER REALM — Translucent Ultramarine-Cobalt Diagonal Bar intersecting Carmine Cross-Trapezoid -> Royal Plum core!
		makeQuad(0.486, 0.470, 0.068, 0.038, -0.47, 0.84, cobR, cobG, cobB, 0.80, 0.30, 0.82, 0.0008, 3.6),

		// 7: CENTER-TOP — Sharp Acute Vermilion-Scarlet Spire Triangle ("On White II" upper apex!)
		makeTri(0.418, 0.295, 0.505, 0.278, 0.448, 0.125, vermR, vermG, vermB, 0.84, 0.28, 0.76, 0.0009, 4.1),

		// 8: RIGHT REALM — Luminous Chrome-Yellow Disc overlapping the upper-left rim of the Great Prussian Sphere -> Viridian-Emerald Eclipse Lens!
		makeDisc(0, 0.610, 0.348, 0.056, 0.0, 0.0, goldR, goldG, goldB, 0.88, 0.32, 0.82, 0.0009, 4.6),

		// 9: RIGHT REALM — Carmine-Crimson Sphere overlapping lower-right of the Great Prussian Sphere -> Royal Plum Lens!
		makeDisc(0, 0.785, 0.515, 0.052, 0.0, 0.0, carmR, carmG, carmB, 0.84, 0.30, 0.80, 0.0009, 5.1),

		// 10: RIGHT REALM — Sweeping Viridian-Teal Crescent Moon cradling the lower-left of the Prussian Sphere
		makeDisc(5, 0.648, 0.538, 0.062, 0.049, -0.82, tealR, tealG, tealB, 0.85, 0.30, 0.78, 0.0008, 5.6),

		// 11: RIGHT REALM — Upper-Right Royal Violet Concentric Target Ring poised in the cosmic sky
		makeDisc(3, 0.775, 0.215, 0.048, 0.025, 0.0, vioR, vioG, vioB, 0.84, 0.28, 0.78, 0.0008, 0.5),

		// 12: RIGHT REALM — Upper-Right Cerulean Semicircle intersecting the Violet Target Ring
		makeDisc(1, 0.738, 0.245, 0.044, 0.0, 2.35, cerR, cerG, cerB, 0.82, 0.28, 0.78, 0.0008, 1.1),

		// 13..15: BAUHAUS SEMICIRCLE TRIAD doming cleanly upward along the inclined lower-left/center baseline chord!
		makeTriadSemi(0.22, 0.038, vermR, vermG, vermB, 0.86, 1.7),
		makeTriadSemi(0.52, 0.038, goldR, goldG, goldB, 0.88, 2.3),
		makeTriadSemi(0.82, 0.038, tealR, tealG, tealB, 0.85, 2.9),

		// 16: LEFT REALM — Crisp Viridian-Emerald Semicircle Counter-Weight on the left architectural ladder
		makeDisc(1, 0.175, 0.465, 0.040, 0.0, -1.57, tealR, tealG, tealB, 0.85, 0.28, 0.78, 0.0008, 3.5),

		// 17: LOWER-RIGHT — Floating Golden-Chrome Crescent Moon poised below the serpentine ribbon
		makeDisc(5, 0.715, 0.765, 0.044, 0.035, 1.25, goldR, goldG, goldB, 0.88, 0.28, 0.72, 0.0008, 4.2),
	}

	targetPlanes := byrb.planes + 2
	planes := make([]byrbGouachePlane, 0, targetPlanes)
	for i := 0; i < targetPlanes; i++ {
		if i < len(curatedPlanes) {
			planes = append(planes, curatedPlanes[i])
		} else {
			t := float64(i-len(curatedPlanes)+1) / float64(targetPlanes-len(curatedPlanes)+2)
			ph := float64(i) * 2.39996
			cx := 0.20 + 0.60*t + 0.04*math.Sin(ph)
			cy := 0.74 - 0.48*t + 0.04*math.Cos(ph*1.3)
			rad := 0.022 + 0.012*math.Sin(ph*0.7+1.1)
			col := palGrad.SampleOklab(math.Mod(0.21*float64(i), 1.0))
			cr, cg, cb, _ := render.ColorToLinearRGB(col)
			planes = append(planes, makeDisc(i%2, cx, cy, rad, 0.0, ph, cr, cg, cb, 0.78, 0.26, 0.76, 0.0007, ph))
		}
	}

	// =========================================================================
	// 4. WEIMAR RULING-PEN INDIA-INK LADDERS, STAVES & ARCHITECTURAL CHORDS
	// =========================================================================
	rawChords := [][7]float64{
		// 0..1: Left Architectural Double-Mast Vertical Ladder ("Yellow-Red-Blue" iconic left mast!)
		{0.175, 0.175, 0.175, 0.695, 0.0028, 0.0014, 0},
		{0.202, 0.205, 0.202, 0.645, 0.0018, 0.0012, 0},
		// 2..5: Four Crisp Horizontal Ladder Rungs & Cantilever Bars across the Left Yellow Monolith
		{0.135, 0.275, 0.335, 0.275, 0.0024, 0.0012, 0},
		{0.145, 0.355, 0.375, 0.355, 0.0028, 0.0014, 0},
		{0.125, 0.435, 0.395, 0.435, 0.0032, 0.0014, 1},
		{0.145, 0.535, 0.355, 0.535, 0.0022, 0.0012, 0},
		// 6: Semicircle Triad Inclined Baseline Chord (supports the 3 upward-doming semicircles!)
		{0.205, 0.745, 0.525, 0.835, 0.0034, 0.0016, 0},
		// 7: Great Sweeping Diagonal Tension Spine (from lower-left yellow realm through center to upper-right sky!)
		{0.115, 0.835, 0.865, 0.145, 0.0038, 0.0012, 1},
		// 8: Counter-Diagonal "On White II" Razor Chord slicing through both the Black Lance and Prussian Sphere!
		{0.295, 0.155, 0.845, 0.635, 0.0032, 0.0014, 1},
		// 9: Architectural Horizontal Baseline anchoring the Left Gold Spire Pyramid
		{0.155, 0.695, 0.445, 0.695, 0.0024, 0.0012, 0},
		// 10..13: Musical Staff Bundle 1 (4 parallel ruling-pen staves radiating upper-right from center)
		{0.485, 0.315, 0.845, 0.185, 0.0011, 0.0011, 0},
		{0.485, 0.327, 0.845, 0.197, 0.0011, 0.0011, 0},
		{0.485, 0.339, 0.845, 0.209, 0.0011, 0.0011, 0},
		{0.485, 0.351, 0.845, 0.221, 0.0011, 0.0011, 0},
		// 14..16: Musical Staff Bundle 2 (3 parallel staccato chords in mid-left/lower-left)
		{0.115, 0.585, 0.365, 0.675, 0.0012, 0.0012, 0},
		{0.115, 0.597, 0.365, 0.687, 0.0012, 0.0012, 0},
		{0.115, 0.609, 0.365, 0.699, 0.0012, 0.0012, 0},
		// 17..20: Precision Bauhaus Calliper Cross-Ticks & Staccato Accents
		{0.345, 0.175, 0.515, 0.235, 0.0024, 0.0010, 1},
		{0.645, 0.295, 0.795, 0.555, 0.0024, 0.0010, 1},
		{0.585, 0.825, 0.775, 0.825, 0.0024, 0.0011, 0},
		{0.485, 0.625, 0.615, 0.575, 0.0020, 0.0010, 0},
	}

	chords := make([]byrbInkChord, 0, len(rawChords))
	for i, rc := range rawChords {
		sway := 0.0020 * math.Sin(phi+float64(i)*0.65)
		x0, y0 := rc[0]+sway, rc[1]-sway
		x1, y1 := rc[2]-sway, rc[3]+sway
		t0, t1 := rc[4], rc[5]
		invDark := rc[6] > 0.5
		dx, dy := x1-x0, y1-y0
		l := math.Hypot(dx, dy)
		if l < 1e-6 {
			continue
		}
		pad := math.Max(t0, t1) + 0.004
		chords = append(chords, byrbInkChord{
			x0: x0, y0: y0, x1: x1, y1: y1,
			ux: dx / l, uy: dy / l, length: l,
			thick0: t0, thick1: t1,
			r: inkR, g: inkG, b: inkB,
			opacity:    0.95,
			invertDark: invDark,
			minX:       math.Min(x0, x1) - pad,
			maxX:       math.Max(x0, x1) + pad,
			minY:       math.Min(y0, y1) - pad,
			maxY:       math.Max(y0, y1) + pad,
		})
	}

	// =========================================================================
	// 5. KANDINSKY'S SERPENTINE CALLIGRAPHIC RIBBONS & COMPASS ARCS
	// =========================================================================
	curatedRibbons := []byrbSerpentineRibbon{
		// 0: HERO SERPENTINE CALLIGRAPHIC INK RIBBON ("Yellow-Red-Blue" 1925 signature sinuous black ribbon!)
		// Sweeps with a 2.5-cycle variable-width calligraphic S-curve across open lower-center & right cream paper!
		byrbMakeRibbon(0.415, 0.775, 0.875, 0.595, 0.028, 2.5, 0.006, 5.0, phi+0.35, 0.0135, 0.0038, inkR, inkG, inkB, true, false),

		// 1: CENTRAL-TO-RIGHT CALLIGRAPHIC SINE WAVE RIBBON bridging the Black Lance and Prussian Sphere
		byrbMakeRibbon(0.245, 0.625, 0.615, 0.365, 0.016, 4.5, 0.003, 9.0, -phi+0.8, 0.0028, 0.0014, inkR, inkG, inkB, false, true),

		// 2: UPPER-CENTER TO RIGHT VERMILION ACOUSTIC WAVE RIBBON
		byrbMakeRibbon(0.455, 0.245, 0.825, 0.145, 0.011, 4.0, 0.002, 8.0, phi+1.4, 0.0026, 0.0012, vermR, vermG, vermB, false, false),

		// 3: LEFT ARCHITECTURAL ACOUSTIC SINE CHORD
		byrbMakeRibbon(0.125, 0.385, 0.365, 0.625, 0.010, 3.5, 0.002, 7.0, -phi+2.1, 0.0020, 0.0011, inkR, inkG, inkB, false, false),

		// 4: RIGHT COSMIC CERULEAN HARMONIC RIBBON
		byrbMakeRibbon(0.565, 0.635, 0.855, 0.445, 0.012, 3.5, 0.002, 7.0, phi+2.8, 0.0022, 0.0011, cobR, cobG, cobB, false, false),

		// 5: CENTRAL GOLDEN-CARMINE COUNTER-WAVE
		byrbMakeRibbon(0.345, 0.515, 0.645, 0.295, 0.009, 4.5, 0.002, 9.0, -phi+3.5, 0.0020, 0.0011, carmR, carmG, carmB, false, true),
	}

	ribbons := make([]byrbSerpentineRibbon, 0, byrb.ribbons)
	for i := 0; i < byrb.ribbons; i++ {
		if i < len(curatedRibbons) {
			ribbons = append(ribbons, curatedRibbons[i])
		} else {
			ang := float64(i)*1.1 + 0.4
			cx := 0.30 + 0.45*(0.5+0.5*math.Sin(float64(i)*1.7))
			cy := 0.30 + 0.45*(0.5+0.5*math.Cos(float64(i)*1.3))
			dx, dy := 0.12*math.Cos(ang), 0.12*math.Sin(ang)
			ribbons = append(ribbons, byrbMakeRibbon(
				cx-dx, cy-dy, cx+dx, cy+dy,
				0.010, 3.5, 0.002, 7.0, phi+float64(i),
				0.0018, 0.0010, inkR, inkG, inkB, false, true,
			))
		}
	}

	// Open Compass Arcs & Graduated Bauhaus Scales
	compassArcs := []byrbCompassArc{
		// 0: Sweeping outer compass scale around the Great Prussian Sphere (Right Realm)
		{
			cx: blueOrbCX, cy: blueOrbCY, radius: 0.148,
			angCenter: -0.38 + 0.06*math.Sin(phi), angHalf: 1.38,
			thick: 0.0016, r: inkR, g: inkG, b: inkB, opacity: 0.92,
			hasTicks: true, tickFreq: 26.0,
		},
		// 1: Left Solar Compass Scale framing the Yellow Monolith
		{
			cx: solarCX, cy: solarCY, radius: 0.138,
			angCenter: 2.58 + 0.06*math.Cos(phi), angHalf: 1.25,
			thick: 0.0015, r: inkR, g: inkG, b: inkB, opacity: 0.90,
			hasTicks: true, tickFreq: 22.0,
		},
		// 2: Central "On White II" Tension Bridge Arc
		{
			cx: 0.462, cy: 0.415, radius: 0.112,
			angCenter: -1.65 + 0.06*math.Sin(phi+1.1), angHalf: 1.12,
			thick: 0.0016, r: inkR, g: inkG, b: inkB, opacity: 0.90,
			hasTicks: false,
		},
		// 3: Upper-Right Cosmic Calliper Arc
		{
			cx: 0.775, cy: 0.215, radius: 0.074,
			angCenter: 0.65 + 0.06*math.Cos(phi+1.8), angHalf: 1.30,
			thick: 0.0014, r: inkR, g: inkG, b: inkB, opacity: 0.88,
			hasTicks: true, tickFreq: 16.0,
		},
	}
	for i := range compassArcs {
		pad := compassArcs[i].radius + 0.012
		compassArcs[i].minX = compassArcs[i].cx - pad
		compassArcs[i].maxX = compassArcs[i].cx + pad
		compassArcs[i].minY = compassArcs[i].cy - pad
		compassArcs[i].maxY = compassArcs[i].cy + pad
	}

	// Bauhaus Red/Gold/Black Miniature Checkerboard Squares
	checkers := []byrbCheckerGrid{
		// Left architectural mast checkerboard ("Yellow-Red-Blue" upper-left grid accent)
		byrbMakeCheckerGrid(0.322, 0.245, -0.18+0.02*math.Sin(phi), 4, 4, 0.0130, 0.08),
		// Central-right floating counterbalance checkerboard on the Black Lance
		byrbMakeCheckerGrid(0.525, 0.545, 0.42+0.02*math.Cos(phi), 5, 3, 0.0125, -0.12),
	}
	checkerPalette := [4][3]float64{
		{vermR, vermG, vermB},
		{goldR, goldG, goldB},
		{cobR, cobG, cobB},
		{carmR, carmG, carmB},
	}

	// Crisp Floating Accent Satellites & Micro-Halos
	satellites := []byrbSatellite{
		{0.135, 0.215, 0.011, false, 0.0, true, goldR, goldG, goldB, vermR, vermG, vermB, 0.94, 0, 0, 0, 0},
		{0.375, 0.135, 0.013, true, 0.0022, false, 0, 0, 0, inkR, inkG, inkB, 0.92, 0, 0, 0, 0},
		{0.575, 0.155, 0.010, false, 0.0, true, vermR, vermG, vermB, goldR, goldG, goldB, 0.94, 0, 0, 0, 0},
		{0.775, 0.215, 0.009, false, 0.0, false, 0, 0, 0, goldR, goldG, goldB, 0.95, 0, 0, 0, 0}, // core of ring #11
		{0.865, 0.345, 0.013, true, 0.0020, true, goldR, goldG, goldB, cobR, cobG, cobB, 0.90, 0, 0, 0, 0},
		{0.125, 0.515, 0.012, true, 0.0019, false, 0, 0, 0, vermR, vermG, vermB, 0.90, 0, 0, 0, 0},
		{0.215, 0.295, 0.012, false, 0.0, false, 0, 0, 0, vermR, vermG, vermB, 0.94, 0, 0, 0, 0}, // core of solar ring #4
		{0.585, 0.825, 0.013, true, 0.0021, false, 0, 0, 0, inkR, inkG, inkB, 0.92, 0, 0, 0, 0},
		{0.855, 0.525, 0.011, false, 0.0, true, goldR, goldG, goldB, vermR, vermG, vermB, 0.94, 0, 0, 0, 0},
		{0.805, 0.755, 0.012, false, 0.0, true, cobR, cobG, cobB, goldR, goldG, goldB, 0.92, 0, 0, 0, 0},
	}
	for i := range satellites {
		ang := phi + float64(i)*0.85
		satellites[i].cx += 0.0035 * math.Cos(ang)
		satellites[i].cy += 0.0035 * math.Sin(ang)
		pad := satellites[i].radius*2.4 + 0.008
		satellites[i].minX = satellites[i].cx - pad
		satellites[i].maxX = satellites[i].cx + pad
		satellites[i].minY = satellites[i].cy - pad
		satellites[i].maxY = satellites[i].cy + pad
	}

	// =========================================================================
	// 6. PARALLEL 2x2 SUPERSAMPLED ANALYTICAL SDF RENDERING
	// =========================================================================
	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	pxScale := 1.0 / math.Min(fw, fh)
	aa := 0.85 * pxScale
	grainAmt := byrb.grain

	numWorkers := runtime.NumCPU()
	if numWorkers < 1 {
		numWorkers = 1
	}
	var wg sync.WaitGroup
	rowsPerWorker := (h + numWorkers - 1) / numWorkers

	for workerID := 0; workerID < numWorkers; workerID++ {
		yStart := workerID * rowsPerWorker
		yEnd := yStart + rowsPerWorker
		if yEnd > h {
			yEnd = h
		}
		if yStart >= yEnd {
			continue
		}

		wg.Add(1)
		go func(y0, y1 int) {
			defer wg.Done()

			subOffsets := [4][2]float64{
				{0.25, 0.25},
				{0.75, 0.25},
				{0.25, 0.75},
				{0.75, 0.75},
			}

			for py := y0; py < y1; py++ {
				for px := 0; px < w; px++ {
					nx := float64(px) / fw
					ny := float64(py) / fh

					nLow := ne.Perlin2D(nx*6.5+1.7, ny*6.5+2.9)
					nMed := ne.Perlin2D(nx*26.0+7.3, ny*26.0+4.1)
					nFine := ne.Perlin2D(nx*85.0+13.7, ny*85.0+19.3)

					// Woven cotton rag paper micro-crosshatch fiber
					weaveX := math.Sin(nx*fw*1.35 + nMed*2.5)
					weaveY := math.Sin(ny*fh*1.35 - nMed*2.5)
					paperGrain := grainAmt * (0.020*nLow + 0.015*nMed + 0.009*nFine + 0.005*weaveX*weaveY)

					basePaperR := common.Clamp01(paperR * (1.0 + paperGrain))
					basePaperG := common.Clamp01(paperG * (1.0 + paperGrain*0.96))
					basePaperB := common.Clamp01(paperB * (1.0 + paperGrain*0.90))

					// Clean 4% gallery inset margin check
					if nx < 0.040 || nx > 0.960 || ny < 0.040 || ny > 0.960 {
						rc.SetPixelLinear(px, py, basePaperR, basePaperG, basePaperB, 1.0)
						continue
					}

					// Dual-Polarity Atmospheric Watercolor Paper Washes ("Yellow-Red-Blue" 1925):
					// Left realm glows with warm sunlit chrome-gold & amber watercolor mist;
					// Right realm breathes with cool Prussian cerulean & twilight rose-violet clouds!
					wLeftSun := math.Exp(-((nx-solarCX)*(nx-solarCX)/0.048+(ny-solarCY)*(ny-solarCY)/0.068)) * (0.14 + 0.035*nLow)
					wRightCool := math.Exp(-((nx-blueOrbCX)*(nx-blueOrbCX)/0.055+(ny-blueOrbCY)*(ny-blueOrbCY)/0.065)) * (0.11 + 0.030*nLow)
					wCenterRose := math.Exp(-((nx-0.48)*(nx-0.48)/0.045+(ny-0.46)*(ny-0.46)/0.055)) * (0.07 + 0.022*nLow)

					washPaperR := basePaperR*(1.0-wLeftSun-wRightCool-wCenterRose) + goldR*wLeftSun + cerR*wRightCool + carmR*wCenterRose
					washPaperG := basePaperG*(1.0-wLeftSun-wRightCool-wCenterRose) + goldG*wLeftSun + cerG*wRightCool + carmG*wCenterRose
					washPaperB := basePaperB*(1.0-wLeftSun-wRightCool-wCenterRose) + goldB*wLeftSun + cerB*wRightCool + carmB*wCenterRose

					wobbleA := 0.0017 * nLow
					wobbleB := 0.0010 * nMed
					paperTooth := 1.0 + 0.14*grainAmt*(0.6*nMed+0.4*nFine)

					var sumR, sumG, sumB float64

					for sIdx := 0; sIdx < 4; sIdx++ {
						sx := (float64(px) + subOffsets[sIdx][0]) / fw
						sy := (float64(py) + subOffsets[sIdx][1]) / fh

						r, g, b := washPaperR, washPaperG, washPaperB

						// ---------------------------------------------------------
						// LAYER A: RIGHT-REALM PRUSSIAN ULTRAMARINE COSMIC SPHERE
						// ---------------------------------------------------------
						bdx := sx - blueOrbCX
						bdy := sy - blueOrbCY
						bdRaw := math.Hypot(bdx, bdy)
						inBlueDarkCore := bdRaw < blueOrbR*0.97

						if math.Abs(bdx) < blueAuraR && math.Abs(bdy) < blueAuraR {
							bd := bdRaw + wobbleA*1.05
							// 1) Luminous concentric carmine-rose & warm cerulean-gold outer watercolor corona
							if bd < blueAuraR {
								u := bd / blueAuraR
								auraMask := common.Smoothstep(1.0, 0.22, u)
								ringWave := 0.5 + 0.5*math.Cos(u*16.0-phi)
								ar := goldR*(1.0-0.66*ringWave) + carmR*(0.66*ringWave)
								ag := goldG*(1.0-0.66*ringWave) + carmG*(0.66*ringWave)
								ab := goldB*(1.0-0.66*ringWave) + carmB*(0.66*ringWave)
								auraRim := math.Exp(-math.Pow((bd-blueAuraR*0.85)/0.011, 2.0))
								alpha := common.Clamp01((0.38*auraMask + 0.24*auraRim) * paperTooth)
								r, g, b = byrbApplyGouacheGlaze(r, g, b, ar, ag, ab, alpha, 0.72)
							}

							// 2) Saturated Royal Ultramarine Cobalt outer halo ring with capillary wet edge
							haloR := blueOrbR * 1.28
							if bd < haloR+aa {
								dHalo := bd - haloR
								cov := common.Smoothstep(aa, -aa, dHalo)
								rim := math.Exp(-math.Pow(dHalo+0.0038, 2.0) / 0.000015)
								alpha := cov * common.Clamp01((0.84+0.18*rim)*paperTooth)
								r = r*(1.0-alpha*0.85) + (cobR*(1.0-0.14*rim))*alpha*0.85
								g = g*(1.0-alpha*0.85) + (cobG*(1.0-0.14*rim))*alpha*0.85
								b = b*(1.0-alpha*0.85) + (cobB*(1.0-0.14*rim))*alpha*0.85
							}

							// 3) Vivid Carmine-Magenta inner eclipse collar ring
							carmRRad := blueOrbR * 1.10
							if bd < carmRRad+aa {
								dCarm := bd - carmRRad
								cov := common.Smoothstep(aa, -aa, dCarm)
								r = r*(1.0-0.88*cov) + carmR*0.88*cov
								g = g*(1.0-0.88*cov) + carmG*0.88*cov
								b = b*(1.0-0.88*cov) + carmB*0.88*cov
							}

							// 4) Deep Velvety Prussian Ultramarine & Indigo Cosmic Sphere
							if bd < blueOrbR+aa {
								dCore := bd - blueOrbR
								cov := common.Smoothstep(aa, -aa, dCore)
								coreU := common.Clamp01(bd / blueOrbR)
								cr := cobR*(1.0-coreU*0.72) + prusR*(coreU*0.72)
								cg := cobG*(1.0-coreU*0.72) + prusG*(coreU*0.72)
								cb := cobB*(1.0-coreU*0.72) + prusB*(coreU*0.72)
								r = r*(1.0-0.96*cov) + cr*0.96*cov
								g = g*(1.0-0.96*cov) + cg*0.96*cov
								b = b*(1.0-0.96*cov) + cb*0.96*cov
							}

							// 5) Inner eccentric Vermilion & Chrome-Gold solar iris inside Prussian Sphere
							irisX := blueOrbCX + 0.022*math.Cos(phi*0.5+0.4)
							irisY := blueOrbCY - 0.018*math.Sin(phi*0.5+0.4)
							id := math.Hypot(sx-irisX, sy-irisY) + wobbleB
							irisR := blueOrbR * 0.48
							if id < irisR+aa {
								cov := common.Smoothstep(aa, -aa, id-irisR)
								r = r*(1.0-0.92*cov) + vermR*0.92*cov
								g = g*(1.0-0.92*cov) + vermG*0.92*cov
								b = b*(1.0-0.92*cov) + vermB*0.92*cov
							}
							pupilR := blueOrbR * 0.24
							if id < pupilR+aa {
								cov := common.Smoothstep(aa, -aa, id-pupilR)
								r = r*(1.0-0.96*cov) + goldR*0.96*cov
								g = g*(1.0-0.96*cov) + goldG*0.96*cov
								b = b*(1.0-0.96*cov) + goldB*0.96*cov
							}

							// 6) Secondary small Viridian-Teal inner satellite moon inside Prussian Sphere
							moonX := blueOrbCX - 0.036*math.Cos(phi*0.5-0.7)
							moonY := blueOrbCY + 0.030*math.Sin(phi*0.5-0.7)
							md := math.Hypot(sx-moonX, sy-moonY) - blueOrbR*0.16
							if md < aa {
								cov := common.Smoothstep(aa, -aa, md)
								r = r*(1.0-0.90*cov) + tealR*0.90*cov
								g = g*(1.0-0.90*cov) + tealG*0.90*cov
								b = b*(1.0-0.90*cov) + tealB*0.90*cov
							}

							// 7) Crisp cream-white crescent highlight arc inside Prussian Sphere
							crescD := math.Abs(bd-blueOrbR*0.80) - 0.0022
							if crescD < aa && (bdx*0.72+bdy*0.68) > 0 {
								cov := common.Smoothstep(aa, -aa, crescD)
								r = r*(1.0-0.88*cov) + basePaperR*0.88*cov
								g = g*(1.0-0.88*cov) + basePaperG*0.88*cov
								b = b*(1.0-0.88*cov) + basePaperB*0.88*cov
							}
						}

						// ---------------------------------------------------------
						// LAYER B: TRANSLUCENT GOUACHE PLANES (SPECTRAL RYB GLAZING)
						// ---------------------------------------------------------
						for i := range planes {
							pl := &planes[i]
							if sx < pl.minX || sx > pl.maxX || sy < pl.minY || sy > pl.maxY {
								continue
							}
							wob := wobbleA + wobbleB*math.Sin(pl.noisePhase)
							if pl.kind == 2 || pl.kind == 4 {
								wob *= 0.42
							}
							sdf := byrbEvalGouacheSDF(sx, sy, pl) + wob
							if sdf < aa {
								cov := common.Smoothstep(aa, -aa, sdf)
								rimDist := sdf + 0.0030
								wetRim := math.Exp(-(rimDist * rimDist) / 0.000010)
								washVar := 0.94 + 0.10*nLow
								effAlpha := cov * common.Clamp01((pl.opacity*washVar+pl.rimBoost*wetRim)*paperTooth)
								rimDark := 1.0 - 0.14*wetRim
								r, g, b = byrbApplyGouacheGlaze(
									r, g, b,
									pl.r*rimDark, pl.g*rimDark, pl.b*rimDark,
									effAlpha, pl.subMix,
								)
								if pl.inkBorder > 0 {
									dBorder := math.Abs(sdf) - pl.inkBorder
									if dBorder < aa {
										bCov := common.Smoothstep(aa, -aa, dBorder) * 0.65
										r = r*(1.0-bCov) + inkR*bCov
										g = g*(1.0-bCov) + inkG*bCov
										b = b*(1.0-bCov) + inkB*bCov
									}
								}
							}
						}

						// ---------------------------------------------------------
						// LAYER C: CENTRAL "ON WHITE II" FLOATING BLACK CROSS-LANCE
						//          & CROSSING CRIMSON COUNTER-BEAM
						// ---------------------------------------------------------
						// 1) Crossing Crimson-Vermilion Counter-Beam
						cdx := sx - crossBeamCX
						cdy := sy - crossBeamCY
						clx := cdx*crossCos + cdy*crossSin
						cly := -cdx*crossSin + cdy*crossCos
						if math.Abs(clx) < crossHalfW*1.6 && math.Abs(cly) < crossHalfH*1.1 {
							dCross := byrbSdTaperedBox(clx, cly, crossHalfW, crossHalfH, crossTaper) + wobbleB*0.35
							if dCross < aa {
								cov := common.Smoothstep(aa, -aa, dCross) * 0.90
								r, g, b = byrbApplyGouacheGlaze(r, g, b, vermR, vermG, vermB, cov, 0.65)
								dEdge := math.Abs(dCross) - 0.0008
								if dEdge < aa {
									eCov := common.Smoothstep(aa, -aa, dEdge) * 0.72
									r = r*(1.0-eCov) + inkR*eCov
									g = g*(1.0-eCov) + inkG*eCov
									b = b*(1.0-eCov) + inkB*eCov
								}
							}
						}

						// 2) Hero "On White II" Tilted Tapered Black Architectural Lance
						ldx := sx - lanceCX
						ldy := sy - lanceCY
						llx := ldx*lanceCos + ldy*lanceSin
						lly := -ldx*lanceSin + ldy*lanceCos
						inBlackLance := false
						if math.Abs(llx) < lanceHalfW*1.6 && math.Abs(lly) < lanceHalfH*1.1 {
							dLance := byrbSdTaperedBox(llx, lly, lanceHalfW, lanceHalfH, lanceTaper) + wobbleB*0.30
							if dLance < aa {
								cov := common.Smoothstep(aa, -aa, dLance)
								inBlackLance = dLance < -aa*1.5
								r = r*(1.0-0.96*cov) + inkR*0.96*cov
								g = g*(1.0-0.96*cov) + inkG*0.96*cov
								b = b*(1.0-0.96*cov) + inkB*0.96*cov
								// Crisp inner cream-gold architectural bevel rule inside the Black Lance
								bevelD := math.Abs(dLance+0.0042) - 0.0007
								if bevelD < aa && lly < lanceHalfH*0.75 {
									bCov := common.Smoothstep(aa, -aa, bevelD) * 0.78
									r = r*(1.0-bCov) + (0.7*basePaperR+0.3*goldR)*bCov
									g = g*(1.0-bCov) + (0.7*basePaperG+0.3*goldG)*bCov
									b = b*(1.0-bCov) + (0.7*basePaperB+0.3*goldB)*bCov
								}
							}
						}

						inDarkFeature := inBlackLance || inBlueDarkCore

						// ---------------------------------------------------------
						// LAYER D: BAUHAUS CHECKERBOARD FRAGMENTS
						// ---------------------------------------------------------
						for i := range checkers {
							cg := &checkers[i]
							if sx < cg.minX || sx > cg.maxX || sy < cg.minY || sy > cg.maxY {
								continue
							}
							dx := sx - cg.cx
							dy := sy - cg.cy
							lx := dx*cg.cosA + dy*cg.sinA
							ly := -dx*cg.sinA + dy*cg.cosA + cg.bend*lx*lx
							halfW := 0.5 * float64(cg.cols) * cg.cellSize
							halfH := 0.5 * float64(cg.rows) * cg.cellSize
							boxD := math.Max(math.Abs(lx)-halfW, math.Abs(ly)-halfH)
							if boxD < aa {
								u := (lx + halfW) / cg.cellSize
								v := (ly + halfH) / cg.cellSize
								ci := int(math.Floor(u))
								cj := int(math.Floor(v))
								fu := u - math.Floor(u)
								fv := v - math.Floor(v)
								gridLineD := math.Min(math.Min(fu, 1.0-fu), math.Min(fv, 1.0-fv))*cg.cellSize - 0.0008
								cov := common.Smoothstep(aa, -aa, boxD)
								if (ci+cj)&1 == 0 {
									if (ci*3+cj)&3 == 0 {
										cCol := checkerPalette[(ci+cj+40)%4]
										r = r*(1.0-0.90*cov) + cCol[0]*0.90*cov
										g = g*(1.0-0.90*cov) + cCol[1]*0.90*cov
										b = b*(1.0-0.90*cov) + cCol[2]*0.90*cov
									} else {
										r = r*(1.0-0.94*cov) + inkR*0.94*cov
										g = g*(1.0-0.94*cov) + inkG*0.94*cov
										b = b*(1.0-0.94*cov) + inkB*0.94*cov
									}
								} else {
									r = r*(1.0-0.78*cov) + basePaperR*0.78*cov
									g = g*(1.0-0.78*cov) + basePaperG*0.78*cov
									b = b*(1.0-0.78*cov) + basePaperB*0.78*cov
									if gridLineD < aa {
										lCov := cov * common.Smoothstep(aa, -aa, gridLineD)
										r = r*(1.0-0.92*lCov) + inkR*0.92*lCov
										g = g*(1.0-0.92*lCov) + inkG*0.92*lCov
										b = b*(1.0-0.92*lCov) + inkB*0.92*lCov
									}
								}
							}
						}

						// ---------------------------------------------------------
						// LAYER E: SERPENTINE CALLIGRAPHIC INK RIBBONS
						// ---------------------------------------------------------
						for i := range ribbons {
							rb := &ribbons[i]
							if sx >= rb.minX && sx <= rb.maxX && sy >= rb.minY && sy <= rb.maxY {
								dx := sx - rb.x0
								dy := sy - rb.y0
								proj := dx*rb.ux + dy*rb.uy
								if proj >= -aa && proj <= rb.length+aa {
									t := common.Clamp01(proj / rb.length)
									perp := dx*rb.nx + dy*rb.ny
									env := math.Sin(math.Pi * t)
									waveY := env * (rb.amp1*math.Sin(2.0*math.Pi*rb.freq1*t+rb.phaseOff) +
										rb.amp2*math.Cos(2.0*math.Pi*rb.freq2*t-rb.phaseOff*0.5))
									baseHalfW := 0.5 * (rb.thick0*(1.0-t) + rb.thick1*t)
									if rb.isCalligraphic {
										// Calligraphic ruling-brush swell on the wave crests
										swell := 0.65 + 0.55*math.Abs(math.Cos(2.0*math.Pi*rb.freq1*t+rb.phaseOff))
										baseHalfW *= env * swell
									} else {
										baseHalfW *= 0.65 + 0.45*env
									}
									d := math.Abs(perp-waveY) - baseHalfW
									if d < aa {
										cov := common.Smoothstep(aa, -aa, d) * 0.95
										if rb.invertDark && inDarkFeature {
											invR := 0.62*basePaperR + 0.38*goldR
											invG := 0.62*basePaperG + 0.38*goldG
											invB := 0.62*basePaperB + 0.38*goldB
											r = r*(1.0-cov*0.92) + invR*cov*0.92
											g = g*(1.0-cov*0.92) + invG*cov*0.92
											b = b*(1.0-cov*0.92) + invB*cov*0.92
										} else {
											r = r*(1.0-cov) + rb.r*cov
											g = g*(1.0-cov) + rb.g*cov
											b = b*(1.0-cov) + rb.b*cov
										}
									}
								}
							}
						}

						// ---------------------------------------------------------
						// LAYER F: COMPASS ARCS & GRADUATED TICKS
						// ---------------------------------------------------------
						for i := range compassArcs {
							ca := &compassArcs[i]
							if sx < ca.minX || sx > ca.maxX || sy < ca.minY || sy > ca.maxY {
								continue
							}
							dx := sx - ca.cx
							dy := sy - ca.cy
							rad := math.Hypot(dx, dy)
							if math.Abs(rad-ca.radius) < 0.012 {
								ang := math.Atan2(dy, dx)
								dAng := math.Abs(byrbWrapAngleDiff(ang, ca.angCenter)) - ca.angHalf
								if dAng < 0.02 {
									taper := common.Clamp01(-dAng / 0.25)
									dArc := math.Abs(rad-ca.radius) - ca.thick*(0.35+0.65*taper)
									if dAng > 0 {
										dArc = math.Hypot(dArc, dAng*ca.radius)
									}
									if ca.hasTicks && dAng < -0.04 {
										tickWave := math.Abs(math.Sin((ang - ca.angCenter) * ca.tickFreq))
										if tickWave > 0.96 && math.Abs(rad-ca.radius) < 0.0055 {
											dArc = math.Min(dArc, math.Abs(rad-ca.radius)-0.0045)
										}
									}
									if dArc < aa {
										cov := common.Smoothstep(aa, -aa, dArc) * ca.opacity
										r = r*(1.0-cov) + ca.r*cov
										g = g*(1.0-cov) + ca.g*cov
										b = b*(1.0-cov) + ca.b*cov
									}
								}
							}
						}

						// ---------------------------------------------------------
						// LAYER G: PRECISION WEIMAR INDIA-INK CHORD LINES
						// ---------------------------------------------------------
						for i := range chords {
							ch := &chords[i]
							if sx < ch.minX || sx > ch.maxX || sy < ch.minY || sy > ch.maxY {
								continue
							}
							dx := sx - ch.x0
							dy := sy - ch.y0
							t := (dx*ch.ux + dy*ch.uy) / ch.length
							tc := common.Clamp01(t)
							dist := math.Hypot(dx-tc*ch.length*ch.ux, dy-tc*ch.length*ch.uy)
							halfW := 0.5 * (ch.thick0*(1.0-tc) + ch.thick1*tc)
							dLine := dist - halfW
							if dLine < aa {
								cov := common.Smoothstep(aa, -aa, dLine) * ch.opacity
								if ch.invertDark && inDarkFeature {
									invR := 0.65*basePaperR + 0.35*goldR
									invG := 0.65*basePaperG + 0.35*goldG
									invB := 0.65*basePaperB + 0.35*goldB
									r = r*(1.0-cov*0.92) + invR*cov*0.92
									g = g*(1.0-cov*0.92) + invG*cov*0.92
									b = b*(1.0-cov*0.92) + invB*cov*0.92
								} else {
									r = r*(1.0-cov) + ch.r*cov
									g = g*(1.0-cov) + ch.g*cov
									b = b*(1.0-cov) + ch.b*cov
								}
							}
						}

						// ---------------------------------------------------------
						// LAYER H: CRISP FLOATING ACCENT SATELLITES & MICRO-HALOS
						// ---------------------------------------------------------
						for i := range satellites {
							sat := &satellites[i]
							if sx < sat.minX || sx > sat.maxX || sy < sat.minY || sy > sat.maxY {
								continue
							}
							dist := math.Hypot(sx-sat.cx, sy-sat.cy)
							if sat.hasHalo && dist < sat.radius*2.3 {
								u := dist / (sat.radius * 2.3)
								hMask := common.Smoothstep(1.0, 0.15, u) * 0.32
								r, g, b = byrbApplyGouacheGlaze(r, g, b, sat.haloR, sat.haloG, sat.haloB, hMask, 0.70)
							}
							d := dist - sat.radius
							if sat.isRing {
								d = math.Abs(d) - sat.ringThick*0.5
							}
							if d < aa {
								cov := common.Smoothstep(aa, -aa, d) * sat.opacity
								r = r*(1.0-cov) + sat.r*cov
								g = g*(1.0-cov) + sat.g*cov
								b = b*(1.0-cov) + sat.b*cov
							}
						}

						// ---------------------------------------------------------
						// LAYER I: HAIRLINE ARCHIVAL GALLERY FRAMING RULE
						// ---------------------------------------------------------
						frameD := math.Min(
							math.Min(math.Abs(sx-0.044), math.Abs(sx-0.956)),
							math.Min(math.Abs(sy-0.044), math.Abs(sy-0.956)),
						)
						if frameD < 0.0009+aa && sx >= 0.043 && sx <= 0.957 && sy >= 0.043 && sy <= 0.957 {
							fCov := common.Smoothstep(aa, -aa, frameD-0.0006) * 0.50
							r = r*(1.0-fCov) + inkR*fCov
							g = g*(1.0-fCov) + inkG*fCov
							b = b*(1.0-fCov) + inkB*fCov
						}

						sumR += common.Clamp01(r)
						sumG += common.Clamp01(g)
						sumB += common.Clamp01(b)
					}

					rc.SetPixelLinear(px, py, 0.25*sumR, 0.25*sumG, 0.25*sumB, 1.0)
				}
			}
		}(yStart, yEnd)
	}

	wg.Wait()
	c.MergeRenderCanvas(rc)
}

// byrbApplyGouacheGlaze blends a translucent gouache layer over an existing canvas color
// using Spectral Kubelka-Munk / RYB subtractive pigment physics:
//   - Yellow + Cobalt -> Luminous Viridian-Emerald
//   - Carmine/Vermilion + Cobalt -> Rich Royal Plum-Violet
//   - Chrome Gold + Vermilion -> Fiery Tangerine-Scarlet
//   - Pure Chrome Gold over paper/gold -> Radiant Bauhaus Lemon-Gold (zero muddy ochre/brown)
func byrbApplyGouacheGlaze(bgR, bgG, bgB, pigR, pigG, pigB, alpha, subMix float64) (float64, float64, float64) {
	bgBlueExcess := common.Clamp01((bgB*1.12 - bgR) * 2.8)
	bgYellowExcess := common.Clamp01((math.Min(bgR, bgG*1.45) - bgB*1.22) * 2.2)
	bgRedExcess := common.Clamp01((bgR - bgG*2.55) * 2.0)

	pigBlueExcess := common.Clamp01((pigB - pigR) * 2.2)
	pigYellowExcess := common.Clamp01((math.Min(pigR, pigG*1.50) - pigB*1.20) * 2.0)
	pigRedExcess := common.Clamp01((pigR - pigG*2.55) * 2.0)

	emeraldMix := common.Clamp01(bgBlueExcess*pigYellowExcess + bgYellowExcess*pigBlueExcess)
	violetMix := common.Clamp01(bgBlueExcess*pigRedExcess + bgRedExcess*pigBlueExcess)
	amberMix := common.Clamp01(bgYellowExcess*pigRedExcess + bgRedExcess*pigYellowExcess)

	// Preserve luminous green-band transmittance for Chrome Yellow so it stays singing Lemon-Gold
	trR := common.Clamp01(0.10 + 0.90*pigR)
	trG := common.Clamp01(0.12 + 0.90*pigG + 0.24*pigYellowExcess*(1.0-bgBlueExcess)*(1.0-bgRedExcess))
	trB := common.Clamp01(0.10 + 0.90*pigB)

	multR := bgR * trR
	multG := bgG * trG
	multB := bgB * trB

	targetR := subMix*multR + (1.0-subMix)*pigR
	targetG := subMix*multG + (1.0-subMix)*pigG
	targetB := subMix*multB + (1.0-subMix)*pigB

	if emeraldMix > 0.01 {
		emW := common.Clamp01(emeraldMix * 0.85)
		targetR = targetR*(1.0-emW) + 0.018*emW
		targetG = targetG*(1.0-emW) + 0.380*emW
		targetB = targetB*(1.0-emW) + 0.145*emW
	}
	if violetMix > 0.01 {
		viW := common.Clamp01(violetMix * 0.80)
		targetR = targetR*(1.0-viW) + 0.120*viW
		targetG = targetG*(1.0-viW) + 0.018*viW
		targetB = targetB*(1.0-viW) + 0.280*viW
	}
	if amberMix > 0.01 {
		amW := common.Clamp01(amberMix * 0.78)
		targetR = targetR*(1.0-amW) + 0.860*amW
		targetG = targetG*(1.0-amW) + 0.120*amW
		targetB = targetB*(1.0-amW) + 0.012*amW
	}

	outR := bgR*(1.0-alpha) + targetR*alpha
	outG := bgG*(1.0-alpha) + targetG*alpha
	outB := bgB*(1.0-alpha) + targetB*alpha
	return outR, outG, outB
}

func byrbEvalGouacheSDF(x, y float64, s *byrbGouachePlane) float64 {
	dx := x - s.cx
	dy := y - s.cy
	switch s.kind {
	case 0: // Full circle
		return math.Hypot(dx, dy) - s.radius
	case 1: // Semicircle
		dCirc := math.Hypot(dx, dy) - s.radius
		nx := -s.sinA
		ny := s.cosA
		dPlane := -(dx*nx + dy*ny)
		return math.Max(dCirc, dPlane)
	case 2: // Exact 2D 3-vertex triangle
		return byrbSdTriangle2D(x, y, s.ax, s.ay, s.bx, s.by, s.tx, s.ty)
	case 3: // Concentric ring (annulus)
		r := math.Hypot(dx, dy)
		midR := 0.5 * (s.radius + s.innerR)
		halfThick := 0.5 * (s.radius - s.innerR)
		return math.Abs(r-midR) - halfThick
	case 4: // Rotated / Tapered Architectural Rectangle or Trapezoid
		lx := dx*s.cosA + dy*s.sinA
		ly := -dx*s.sinA + dy*s.cosA
		return byrbSdTaperedBox(lx, ly, s.halfW, s.halfH, s.taper)
	case 5: // Crescent moon (outer circle minus offset inner circle)
		dOuter := math.Hypot(dx, dy) - s.radius
		offX := dx - 0.42*s.radius*s.cosA
		offY := dy - 0.42*s.radius*s.sinA
		dInner := math.Hypot(offX, offY) - s.innerR
		return math.Max(dOuter, -dInner)
	default:
		return math.Hypot(dx, dy) - s.radius
	}
}

func byrbSdTaperedBox(lx, ly, halfW, halfH, taper float64) float64 {
	u := common.Clamp01((ly + halfH) / (2.0*halfH + 1e-12))
	curHalfW := halfW * ((1.0 - u) + taper*u)
	dx := math.Abs(lx) - curHalfW
	dy := math.Abs(ly) - halfH
	outD := math.Hypot(math.Max(dx, 0.0), math.Max(dy, 0.0))
	inD := math.Min(math.Max(dx, dy), 0.0)
	return outD + inD
}

func byrbSdTriangle2D(px, py, ax, ay, bx, by, cx, cy float64) float64 {
	e0x, e0y := bx-ax, by-ay
	e1x, e1y := cx-bx, cy-by
	e2x, e2y := ax-cx, ay-cy

	v0x, v0y := px-ax, py-ay
	v1x, v1y := px-bx, py-by
	v2x, v2y := px-cx, py-cy

	pq0 := common.Clamp01((v0x*e0x + v0y*e0y) / (e0x*e0x + e0y*e0y + 1e-12))
	pq1 := common.Clamp01((v1x*e1x + v1y*e1y) / (e1x*e1x + e1y*e1y + 1e-12))
	pq2 := common.Clamp01((v2x*e2x + v2y*e2y) / (e2x*e2x + e2y*e2y + 1e-12))

	dx0, dy0 := v0x-e0x*pq0, v0y-e0y*pq0
	dx1, dy1 := v1x-e1x*pq1, v1y-e1y*pq1
	dx2, dy2 := v2x-e2x*pq2, v2y-e2y*pq2

	d2 := math.Min(dx0*dx0+dy0*dy0, math.Min(dx1*dx1+dy1*dy1, dx2*dx2+dy2*dy2))

	s := e0x*e2y - e0y*e2x
	c0 := s * (v0x*e0y - v0y*e0x)
	c1 := s * (v1x*e1y - v1y*e1x)
	c2 := s * (v2x*e2y - v2y*e2x)
	sign := 1.0
	if c0 >= 0 && c1 >= 0 && c2 >= 0 {
		sign = -1.0
	}
	return sign * math.Sqrt(d2)
}

func byrbMakeRibbon(x0, y0, x1, y1, amp1, freq1, amp2, freq2, phaseOff, thick0, thick1, r, g, b float64, isCalligraphic, invertDark bool) byrbSerpentineRibbon {
	dx := x1 - x0
	dy := y1 - y0
	l := math.Hypot(dx, dy)
	ux, uy := dx/l, dy/l
	nx, ny := -uy, ux
	pad := amp1 + amp2 + math.Max(thick0, thick1) + 0.015
	return byrbSerpentineRibbon{
		x0: x0, y0: y0, x1: x1, y1: y1,
		ux: ux, uy: uy, nx: nx, ny: ny,
		length: l,
		amp1: amp1, freq1: freq1,
		amp2: amp2, freq2: freq2,
		phaseOff: phaseOff,
		thick0: thick0, thick1: thick1,
		r: r, g: g, b: b,
		isCalligraphic: isCalligraphic,
		invertDark:     invertDark,
		minX:           math.Min(x0, x1) - pad,
		maxX:           math.Max(x0, x1) + pad,
		minY:           math.Min(y0, y1) - pad,
		maxY:           math.Max(y0, y1) + pad,
	}
}

func byrbMakeCheckerGrid(cx, cy, angle float64, cols, rows int, cellSize, bend float64) byrbCheckerGrid {
	rad := 0.65 * math.Hypot(float64(cols)*cellSize, float64(rows)*cellSize)
	return byrbCheckerGrid{
		cx: cx, cy: cy,
		cosA: math.Cos(angle), sinA: math.Sin(angle),
		cols: cols, rows: rows,
		cellSize: cellSize, bend: bend,
		minX: cx - rad, maxX: cx + rad,
		minY: cy - rad, maxY: cy + rad,
	}
}

func byrbWrapAngleDiff(a, b float64) float64 {
	d := math.Mod(a-b+math.Pi, 2.0*math.Pi)
	if d < 0 {
		d += 2.0 * math.Pi
	}
	return d - math.Pi
}
