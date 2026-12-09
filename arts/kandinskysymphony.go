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

type kandinskySymphony struct {
	orbs   int
	chords int
	grain  float64
}

// NewKandinskySymphony returns a KandinskySymphony generator that synthesizes a
// Weimar Bauhaus geometric gouache, watercolor & India-ink musical composition inspired by
// Wassily Kandinsky's Composition VIII (1923, Solomon R. Guggenheim Museum):
// a dramatic upper-left carbon-black cosmic eclipse disc with concentric carmine-rose,
// royal ultramarine, and warm golden-ochre watercolor halos; interlocking translucent
// architectural prism triangles; a rhythmic horizon arcade of tangent colored semicircles
// doming above an inclined baseline chord; jewel-like overlapping gouache discs with
// spectral Kubelka-Munk subtractive glazing (luminous emerald, royal plum, fiery tangerine)
// and capillary wet-edge rims; precision tapered ruling-pen India-ink chords, musical staff
// bundles, compass scales, undulating acoustic sine ribbons, and curved Bauhaus checkerboards
// on warm cold-pressed cotton rag paper.
func NewKandinskySymphony(orbs int, chords int, grain float64) *kandinskySymphony {
	if orbs <= 0 {
		orbs = 14
	}
	if chords <= 0 {
		chords = 18
	}
	if grain <= 0 {
		grain = 1.0
	}
	return &kandinskySymphony{
		orbs:   common.ConstrainInt(orbs, 6, 28),
		chords: common.ConstrainInt(chords, 6, 40),
		grain:  common.Constrain(grain, 0.2, 2.0),
	}
}

// Generative renders the static KandinskySymphony composition.
func (ks *kandinskySymphony) Generative(c *generativeart.Canva) {
	ks.GenerativeFrame(c, 0, 1, 0.0)
}

type ksGouacheShape struct {
	kind       int // 0: circle, 1: semicircle, 2: 3-vertex triangle, 3: concentric ring
	cx, cy     float64
	radius     float64
	innerR     float64
	angle      float64
	ax, ay     float64 // vertex A for triangle (kind == 2)
	bx, by     float64 // vertex B for triangle
	tx, ty     float64 // apex vertex C for triangle
	r, g, b    float64 // linear RGB pigment
	opacity    float64
	rimBoost   float64
	subMix     float64 // subtractive glaze strength
	inkBorder  float64 // >0 draws a crisp ruling-pen ink rim of this half-width
	noisePhase float64
	minX, maxX float64
	minY, maxY float64
}

type ksInkChord struct {
	x0, y0, x1, y1 float64
	ux, uy, length float64
	thick0, thick1 float64
	r, g, b        float64
	opacity        float64
	invertHero     bool // when true, turns luminous cream-gold inside the dark hero core
	minX, maxX     float64
	minY, maxY     float64
}

type ksCompassArc struct {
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

type ksSineRibbon struct {
	x0, y0, x1, y1 float64
	ux, uy, nx, ny float64
	length         float64
	amp, freq      float64
	phaseOff       float64
	thick          float64
	r, g, b        float64
	isFilled       bool
	minX, maxX     float64
	minY, maxY     float64
}

type ksCheckerGrid struct {
	cx, cy     float64
	cosA, sinA float64
	cols, rows int
	cellSize   float64
	bend       float64
	minX, maxX float64
	minY, maxY float64
}

type ksSatellite struct {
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

// GenerativeFrame renders frame frameIdx of a seamless 360-degree looping KandinskySymphony animation.
func (ks *kandinskySymphony) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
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
		seed = 19230808
	}
	ne := common.NewNoiseEngine(seed)

	// =========================================================================
	// 1. CURATED WEIMAR BAUHAUS GOUACHE & INDIA-INK PALETTE (HIGH-CHROMA)
	// =========================================================================
	cCarbon := color.RGBA{R: 18, G: 20, B: 28, A: 255}     // #12141C Deep Weimar Carbon Ink
	cCobalt := color.RGBA{R: 18, G: 76, B: 182, A: 255}    // #124CB6 Kandinsky Ultramarine Cobalt
	cTeal := color.RGBA{R: 16, G: 148, B: 122, A: 255}     // #10947A Dessau Viridian Emerald-Teal
	cVermilion := color.RGBA{R: 228, G: 44, B: 30, A: 255} // #E42C1E Bauhaus Cadmium Vermilion
	cGold := color.RGBA{R: 252, G: 204, B: 24, A: 255}     // #FCCC18 Luminous Cadmium Lemon-Gold
	cCarmine := color.RGBA{R: 214, G: 44, B: 102, A: 255}  // #D62C66 Composition VIII Carmine-Rose
	cViolet := color.RGBA{R: 98, G: 36, B: 152, A: 255}    // #622498 Deep Bauhaus Royal Violet
	cAmber := color.RGBA{R: 242, G: 124, B: 28, A: 255}    // #F27C1C Warm Tangerine-Ochre

	userSchema := c.Opts().ColorSchema()
	blendAmt := 0.10
	if len(userSchema) > 0 {
		blendAmt = 0.30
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
	colAmber := render.LerpOklab(cAmber, colGold, 0.30)
	colIndigo := render.LerpOklab(colCarbon, colCobalt, 0.28)
	colCerulean := render.LerpOklab(colCobalt, colTeal, 0.45)

	inkR, inkG, inkB, _ := render.ColorToLinearRGB(colCarbon)
	cobR, cobG, cobB, _ := render.ColorToLinearRGB(colCobalt)
	tealR, tealG, tealB, _ := render.ColorToLinearRGB(colTeal)
	vermR, vermG, vermB, _ := render.ColorToLinearRGB(colVermilion)
	goldR, goldG, goldB, _ := render.ColorToLinearRGB(colGold)
	carmR, carmG, carmB, _ := render.ColorToLinearRGB(colCarmine)
	vioR, vioG, vioB, _ := render.ColorToLinearRGB(colViolet)
	ambR, ambG, ambB, _ := render.ColorToLinearRGB(colAmber)
	indR, indG, indB, _ := render.ColorToLinearRGB(colIndigo)
	cerR, cerG, cerB, _ := render.ColorToLinearRGB(colCerulean)

	// Warm archival cold-pressed Bauhaus rag paper (#F4EFE3)
	paperRGBA := color.RGBA{R: 244, G: 239, B: 227, A: 255}
	paperR, paperG, paperB, _ := render.ColorToLinearRGB(paperRGBA)

	// Hero Focal Eclipse Constellation (Upper-Left ~0.255, 0.265 as in Composition VIII)
	heroBreath := 1.0 + 0.022*math.Sin(phi)
	heroCX := 0.255 + 0.0035*math.Cos(phi)
	heroCY := 0.265 + 0.0035*math.Sin(phi)
	heroCoreR := 0.094 * heroBreath
	heroAuraR := 0.192 * (1.0 + 0.028*math.Sin(phi-0.4))

	// =========================================================================
	// 2. ARCHITECTURAL PRISM TRIANGLES, OVERLAPPING GOUACHE DISCS & SEMICIRCLES
	// =========================================================================
	makeTri := func(ax, ay, bx, by, tx, ty, r, g, b, op, rim, sub, inkB, ph float64) ksGouacheShape {
		dX := 0.0032 * math.Sin(phi+ph)
		dY := 0.0032 * math.Cos(phi+ph*1.2)
		ax, ay = ax+dX*0.5, ay+dY*0.5
		bx, by = bx+dX*0.5, by+dY*0.5
		tx, ty = tx+dX, ty+dY
		minX := math.Min(ax, math.Min(bx, tx)) - 0.012
		maxX := math.Max(ax, math.Max(bx, tx)) + 0.012
		minY := math.Min(ay, math.Min(by, ty)) - 0.012
		maxY := math.Max(ay, math.Max(by, ty)) + 0.012
		return ksGouacheShape{
			kind: 2,
			ax: ax, ay: ay, bx: bx, by: by, tx: tx, ty: ty,
			cx: (ax + bx + tx) / 3.0, cy: (ay + by + ty) / 3.0,
			r: r, g: g, b: b,
			opacity: op, rimBoost: rim, subMix: sub, inkBorder: inkB,
			noisePhase: ph,
			minX: minX, maxX: maxX, minY: minY, maxY: maxY,
		}
	}

	makeDisc := func(kind int, cx, cy, rad, inR, ang, r, g, b, op, rim, sub, inkB, ph float64) ksGouacheShape {
		dX := 0.0035 * math.Sin(phi+ph)
		dY := 0.0035 * math.Cos(phi+ph*1.3)
		sc := 1.0 + 0.020*math.Sin(phi+ph)
		cx += dX
		cy += dY
		rad *= sc
		inR *= sc
		ang += 0.020 * math.Sin(phi+ph)
		pad := rad + 0.012
		return ksGouacheShape{
			kind: kind, cx: cx, cy: cy, radius: rad, innerR: inR, angle: ang,
			r: r, g: g, b: b,
			opacity: op, rimBoost: rim, subMix: sub, inkBorder: inkB,
			noisePhase: ph,
			minX: cx - pad, maxX: cx + pad, minY: cy - pad, maxY: cy + pad,
		}
	}

	// Inclined baseline chord for the Semicircle Arcade:
	// Runs from (0.47, 0.755) to (0.85, 0.565) -> slope angle = atan2(-0.19, 0.38) = -0.463648 rad.
	// Adding Pi flips the semicircle normal upward-left so all 4 arches dome UPWARD above the chord!
	arcadeAng := math.Atan2(-0.19, 0.38) + math.Pi
	arcadeSway := 0.0022 * math.Sin(phi+4.0*0.7) // synchronized with rawChords[4]

	makeArcadeSemi := func(uAlong, rad, r, g, b, op, ph float64) ksGouacheShape {
		x0, y0 := 0.47+arcadeSway, 0.755-arcadeSway
		x1, y1 := 0.85-arcadeSway, 0.565+arcadeSway
		cx := x0 + uAlong*(x1-x0)
		cy := y0 + uAlong*(y1-y0)
		sc := 1.0 + 0.018*math.Sin(phi+ph)
		rad *= sc
		pad := rad + 0.012
		return ksGouacheShape{
			kind: 1, cx: cx, cy: cy, radius: rad, angle: arcadeAng,
			r: r, g: g, b: b,
			opacity: op, rimBoost: 0.28, subMix: 0.74, inkBorder: 0.0008,
			noisePhase: ph,
			minX: cx - pad, maxX: cx + pad, minY: cy - pad, maxY: cy + pad,
		}
	}

	curatedShapes := []ksGouacheShape{
		// 0: Great Central Translucent Cerulean-Blue Acute Pyramid (Composition VIII's central architectural anchor)
		makeTri(0.34, 0.84, 0.62, 0.84, 0.48, 0.19, cerR, cerG, cerB, 0.48, 0.26, 0.72, 0.0011, 0.2),

		// 1: Intersecting Lower-Center Warm Cadmium-Gold Triangle (overlaps right flank of #0 -> luminous Emerald facet!)
		makeTri(0.43, 0.84, 0.69, 0.84, 0.61, 0.43, goldR, goldG, goldB, 0.68, 0.28, 0.78, 0.0010, 0.9),

		// 2: Central Luminous Cadmium-Gold Disc overlapping the Cerulean Pyramid
		makeDisc(0, 0.44, 0.48, 0.074, 0.0, 0.0, goldR, goldG, goldB, 0.84, 0.30, 0.80, 0.0009, 1.5),

		// 3: Royal Ultramarine Cobalt Disc intersecting the Gold Disc -> vibrant Viridian-Emerald lens!
		makeDisc(0, 0.50, 0.43, 0.064, 0.0, 0.0, cobR, cobG, cobB, 0.82, 0.32, 0.82, 0.0009, 2.1),

		// 4: Fiery Cadmium Vermilion Disc overlapping lower-left of Gold Disc -> glowing Tangerine-Scarlet lens!
		makeDisc(0, 0.39, 0.53, 0.045, 0.0, 0.0, vermR, vermG, vermB, 0.84, 0.28, 0.76, 0.0007, 2.7),

		// 5: Upper-Right Solar Counterweight — Luminous Cadmium-Gold Disc
		makeDisc(0, 0.75, 0.24, 0.068, 0.0, 0.0, goldR, goldG, goldB, 0.86, 0.28, 0.76, 0.0008, 3.3),

		// 6: Upper-Right Carmine-Vermilion Concentric Target Ring intersecting the Solar Disc
		makeDisc(3, 0.70, 0.28, 0.056, 0.031, 0.0, vermR, vermG, vermB, 0.85, 0.30, 0.78, 0.0008, 3.9),

		// 7: Upper-Center Royal Violet Target Ring with Cobalt Core (bridging Hero & Solar clusters)
		makeDisc(3, 0.55, 0.25, 0.043, 0.021, 0.0, vioR, vioG, vioB, 0.82, 0.28, 0.76, 0.0007, 4.4),

		// 8: Lower-Left Carmine-Rose Circle in the lyrical baseline cluster
		makeDisc(0, 0.23, 0.67, 0.065, 0.0, 0.0, carmR, carmG, carmB, 0.78, 0.28, 0.76, 0.0008, 5.0),

		// 9: Lower-Left Ultramarine Cobalt Semicircle overlapping Carmine Circle -> rich Royal Plum!
		makeDisc(1, 0.27, 0.64, 0.060, 0.0, 0.62, cobR, cobG, cobB, 0.80, 0.30, 0.80, 0.0009, 5.6),

		// 10..13: KANDINSKY'S ICONIC RHYTHMIC SEMICIRCLE ARCADE doming UPWARD along the inclined chord!
		makeArcadeSemi(0.16, 0.041, goldR, goldG, goldB, 0.85, 0.6),
		makeArcadeSemi(0.38, 0.041, cobR, cobG, cobB, 0.82, 1.2),
		makeArcadeSemi(0.60, 0.041, vermR, vermG, vermB, 0.85, 1.8),
		makeArcadeSemi(0.82, 0.041, tealR, tealG, tealB, 0.84, 2.4),

		// 14: Piercing Deep Carbon-Violet Acute Needle Dart shooting from lower-center toward Hero Eclipse
		makeTri(0.45, 0.73, 0.475, 0.715, 0.31, 0.35, vioR, vioG, vioB, 0.82, 0.26, 0.74, 0.0008, 3.1),

		// 15: Mid-Left Warm Amber Semicircle poised below the Hero Eclipse
		makeDisc(1, 0.19, 0.49, 0.047, 0.0, 0.28, ambR, ambG, ambB, 0.84, 0.28, 0.76, 0.0008, 3.7),

		// 16: Piercing Crimson-Vermilion Acute Shard shooting upward-right toward Solar Disc
		makeTri(0.55, 0.45, 0.575, 0.475, 0.84, 0.16, vermR, vermG, vermB, 0.82, 0.26, 0.74, 0.0008, 4.3),

		// 17: Crisp Viridian Emerald Semicircle Counter-Arc on the upper-right staff
		makeDisc(1, 0.63, 0.38, 0.045, 0.0, 2.68, tealR, tealG, tealB, 0.82, 0.28, 0.78, 0.0008, 4.9),
	}

	targetCount := ks.orbs + 4
	shapes := make([]ksGouacheShape, 0, targetCount)
	for i := 0; i < targetCount; i++ {
		if i < len(curatedShapes) {
			shapes = append(shapes, curatedShapes[i])
		} else {
			t := float64(i-len(curatedShapes)+1) / float64(targetCount-len(curatedShapes)+2)
			ph := float64(i) * 2.39996
			cx := 0.22 + 0.58*t + 0.05*math.Sin(ph)
			cy := 0.76 - 0.52*t + 0.05*math.Cos(ph*1.3)
			rad := 0.022 + 0.014*math.Sin(ph*0.7+1.2)
			col := palGrad.SampleOklab(math.Mod(0.19*float64(i), 1.0))
			cr, cg, cb, _ := render.ColorToLinearRGB(col)
			shapes = append(shapes, makeDisc(i%2, cx, cy, rad, 0.0, ph, cr, cg, cb, 0.78, 0.26, 0.76, 0.0007, ph))
		}
	}

	// =========================================================================
	// 3. WEIMAR INDIA-INK SKELETON (CHORDS, STAFF BUNDLES, ARCS, CHECKERS)
	// =========================================================================
	rawChords := [][7]float64{
		// 0: Primary sweeping golden-ratio diagonal spine (lower-left to upper-right)
		{0.10, 0.86, 0.88, 0.14, 0.0040, 0.0014, 0},
		// 1: Secondary parallel architectural chord
		{0.14, 0.89, 0.78, 0.29, 0.0018, 0.0030, 0},
		// 2: Bold Counter-Diagonal slicing right through the Hero Eclipse (inverts to luminous gold-cream inside core!)
		{0.12, 0.15, 0.72, 0.79, 0.0034, 0.0012, 1},
		// 3: Upper horizontal-tilt cantilever beam piercing the Hero Eclipse
		{0.09, 0.31, 0.64, 0.19, 0.0028, 0.0010, 1},
		// 4: Semicircle Arcade Inclined Baseline Chord (supports the 4 upward-doming semicircles!)
		{0.47, 0.755, 0.85, 0.565, 0.0034, 0.0018, 0},
		// 5: Architectural horizontal baseline anchoring the central prism triangles
		{0.28, 0.84, 0.73, 0.84, 0.0026, 0.0014, 0},
		// 6: Upper-left to mid-right dynamic tension wire
		{0.31, 0.12, 0.87, 0.52, 0.0015, 0.0026, 0},
		// 7..10: Musical Staff Bundle 1 (4 razor-sharp parallel lines in upper-right quadrant)
		{0.48, 0.365, 0.85, 0.240, 0.0011, 0.0011, 0},
		{0.48, 0.377, 0.85, 0.252, 0.0011, 0.0011, 0},
		{0.48, 0.389, 0.85, 0.264, 0.0011, 0.0011, 0},
		{0.48, 0.401, 0.85, 0.276, 0.0011, 0.0011, 0},
		// 11..13: Musical Staff Bundle 2 (3 parallel staccato lines in lower-left quadrant)
		{0.11, 0.595, 0.38, 0.725, 0.0012, 0.0012, 0},
		{0.11, 0.608, 0.38, 0.738, 0.0012, 0.0012, 0},
		{0.11, 0.621, 0.38, 0.751, 0.0012, 0.0012, 0},
		// 14..17: Precision Bauhaus cross-ticks, calliper needles & staccato accents
		{0.20, 0.21, 0.33, 0.34, 0.0026, 0.0009, 1},
		{0.66, 0.18, 0.81, 0.33, 0.0022, 0.0010, 0},
		{0.52, 0.66, 0.70, 0.84, 0.0022, 0.0009, 0},
		{0.16, 0.44, 0.34, 0.40, 0.0026, 0.0011, 0},
	}

	chords := make([]ksInkChord, 0, ks.chords)
	for i := 0; i < ks.chords; i++ {
		var x0, y0, x1, y1, t0, t1 float64
		var invHero bool
		if i < len(rawChords) {
			rc := rawChords[i]
			sway := 0.0022 * math.Sin(phi+float64(i)*0.7)
			x0, y0 = rc[0]+sway, rc[1]-sway
			x1, y1 = rc[2]-sway, rc[3]+sway
			t0, t1 = rc[4], rc[5]
			invHero = rc[6] > 0.5
		} else {
			ang := float64(i)*1.17 + 0.3
			cx := 0.25 + 0.50*(0.5+0.5*math.Sin(float64(i)*1.7))
			cy := 0.25 + 0.50*(0.5+0.5*math.Cos(float64(i)*1.3))
			halfL := 0.06 + 0.04*math.Sin(float64(i)*0.9)
			dx, dy := math.Cos(ang)*halfL, math.Sin(ang)*halfL
			x0, y0 = cx-dx, cy-dy
			x1, y1 = cx+dx, cy+dy
			t0, t1 = 0.0016, 0.0009
		}
		dx, dy := x1-x0, y1-y0
		l := math.Hypot(dx, dy)
		if l < 1e-6 {
			continue
		}
		pad := math.Max(t0, t1) + 0.004
		chords = append(chords, ksInkChord{
			x0: x0, y0: y0, x1: x1, y1: y1,
			ux: dx / l, uy: dy / l, length: l,
			thick0: t0, thick1: t1,
			r: inkR, g: inkG, b: inkB,
			opacity:    0.95,
			invertHero: invHero,
			minX:       math.Min(x0, x1) - pad,
			maxX:       math.Max(x0, x1) + pad,
			minY:       math.Min(y0, y1) - pad,
			maxY:       math.Max(y0, y1) + pad,
		})
	}

	// Open Compass Arcs & Semicircle Scales
	compassArcs := []ksCompassArc{
		// Sweeping outer compass scale around Hero Eclipse
		{
			cx: heroCX, cy: heroCY, radius: 0.142,
			angCenter: -0.32 + 0.07*math.Sin(phi), angHalf: 1.32,
			thick: 0.0015, r: inkR, g: inkG, b: inkB, opacity: 0.92,
			hasTicks: true, tickFreq: 24.0,
		},
		// Concentric semicircle arc bridge in mid-canvas
		{
			cx: 0.47, cy: 0.45, radius: 0.112,
			angCenter: 2.30 + 0.06*math.Cos(phi), angHalf: 1.10,
			thick: 0.0016, r: inkR, g: inkG, b: inkB, opacity: 0.90,
			hasTicks: false,
		},
		// Upper-right solar calliper scale
		{
			cx: 0.73, cy: 0.25, radius: 0.088,
			angCenter: 0.78 + 0.06*math.Sin(phi+1.2), angHalf: 1.35,
			thick: 0.0014, r: inkR, g: inkG, b: inkB, opacity: 0.90,
			hasTicks: true, tickFreq: 18.0,
		},
		// Lower-left counter-arc
		{
			cx: 0.25, cy: 0.66, radius: 0.092,
			angCenter: -1.05 + 0.06*math.Cos(phi+2.0), angHalf: 1.20,
			thick: 0.0015, r: inkR, g: inkG, b: inkB, opacity: 0.88,
			hasTicks: false,
		},
	}
	for i := range compassArcs {
		pad := compassArcs[i].radius + 0.012
		compassArcs[i].minX = compassArcs[i].cx - pad
		compassArcs[i].maxX = compassArcs[i].cx + pad
		compassArcs[i].minY = compassArcs[i].cy - pad
		compassArcs[i].maxY = compassArcs[i].cy + pad
	}

	// Undulating Sine-Ribbon Acoustic Waves
	ribbons := []ksSineRibbon{
		makeSineRibbon(0.16, 0.75, 0.56, 0.35, 0.013, 5.5, phi, 0.0019, inkR, inkG, inkB, false),
		makeSineRibbon(0.54, 0.59, 0.85, 0.36, 0.010, 4.5, -phi+1.2, 0.0017, vermR, vermG, vermB, true),
	}

	// 2 Curved/Tilted Bauhaus Checkerboard Fragments
	checkers := []ksCheckerGrid{
		makeCheckerGrid(0.53, 0.56, -0.58+0.02*math.Sin(phi), 5, 4, 0.0135, 0.15),
		makeCheckerGrid(0.39, 0.17, 0.32+0.02*math.Cos(phi), 4, 3, 0.0125, -0.14),
	}
	checkerPalette := [4][3]float64{
		{vermR, vermG, vermB},
		{goldR, goldG, goldB},
		{cobR, cobG, cobB},
		{carmR, carmG, carmB},
	}

	// Crisp Floating Accent Satellites (with glowing watercolor micro-halos)
	satellites := []ksSatellite{
		{0.13, 0.19, 0.011, false, 0.0, true, goldR, goldG, goldB, vermR, vermG, vermB, 0.94, 0, 0, 0, 0},
		{0.44, 0.13, 0.014, true, 0.0022, false, 0, 0, 0, inkR, inkG, inkB, 0.92, 0, 0, 0, 0},
		{0.63, 0.15, 0.010, false, 0.0, true, vermR, vermG, vermB, goldR, goldG, goldB, 0.94, 0, 0, 0, 0},
		{0.85, 0.33, 0.013, true, 0.0020, true, goldR, goldG, goldB, cobR, cobG, cobB, 0.90, 0, 0, 0, 0},
		{0.55, 0.25, 0.009, false, 0.0, false, 0, 0, 0, cobR, cobG, cobB, 0.94, 0, 0, 0, 0}, // core of ring #7
		{0.13, 0.48, 0.012, true, 0.0019, false, 0, 0, 0, vermR, vermG, vermB, 0.90, 0, 0, 0, 0},
		{0.31, 0.79, 0.011, false, 0.0, true, tealR, tealG, tealB, cobR, cobG, cobB, 0.94, 0, 0, 0, 0},
		{0.61, 0.79, 0.014, true, 0.0022, false, 0, 0, 0, inkR, inkG, inkB, 0.92, 0, 0, 0, 0},
		{0.82, 0.48, 0.010, false, 0.0, true, goldR, goldG, goldB, vermR, vermG, vermB, 0.94, 0, 0, 0, 0},
		{0.83, 0.72, 0.013, false, 0.0, true, vermR, vermG, vermB, goldR, goldG, goldB, 0.92, 0, 0, 0, 0},
	}
	for i := range satellites {
		ang := phi + float64(i)*0.85
		satellites[i].cx += 0.004 * math.Cos(ang)
		satellites[i].cy += 0.004 * math.Sin(ang)
		pad := satellites[i].radius*2.4 + 0.008
		satellites[i].minX = satellites[i].cx - pad
		satellites[i].maxX = satellites[i].cx + pad
		satellites[i].minY = satellites[i].cy - pad
		satellites[i].maxY = satellites[i].cy + pad
	}

	// =========================================================================
	// 4. PARALLEL 2x2 SUPERSAMPLED ANALYTICAL SDF RENDERING
	// =========================================================================
	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	pxScale := 1.0 / math.Min(fw, fh)
	aa := 0.85 * pxScale
	grainAmt := ks.grain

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

					nLow := ne.Perlin2D(nx*6.5+1.3, ny*6.5+2.7)
					nMed := ne.Perlin2D(nx*26.0+7.1, ny*26.0+4.3)
					nFine := ne.Perlin2D(nx*85.0+13.0, ny*85.0+19.0)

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

					// Atmospheric museum watercolor wash clouds infused into the rag paper
					wWarm := math.Exp(-((nx-0.66)*(nx-0.66)+(ny-0.34)*(ny-0.34))/0.065) * (0.08 + 0.025*nLow)
					wCool := math.Exp(-((nx-0.36)*(nx-0.36)+(ny-0.68)*(ny-0.68))/0.075) * (0.06 + 0.020*nLow)
					wRose := math.Exp(-((nx-heroCX)*(nx-heroCX)+(ny-heroCY)*(ny-heroCY))/0.055) * (0.09 + 0.025*nLow)

					washPaperR := basePaperR*(1.0-wWarm-wCool-wRose) + goldR*wWarm + cerR*wCool + carmR*wRose
					washPaperG := basePaperG*(1.0-wWarm-wCool-wRose) + goldG*wWarm + cerG*wCool + carmG*wRose
					washPaperB := basePaperB*(1.0-wWarm-wCool-wRose) + goldB*wWarm + cerB*wCool + carmB*wRose

					wobbleA := 0.0018 * nLow
					wobbleB := 0.0011 * nMed
					paperTooth := 1.0 + 0.14*grainAmt*(0.6*nMed+0.4*nFine)

					var sumR, sumG, sumB float64

					for sIdx := 0; sIdx < 4; sIdx++ {
						sx := (float64(px) + subOffsets[sIdx][0]) / fw
						sy := (float64(py) + subOffsets[sIdx][1]) / fh

						r, g, b := washPaperR, washPaperG, washPaperB

						// ---------------------------------------------------------
						// LAYER A: HERO FOCAL ECLIPSE CONSTELLATION (UPPER-LEFT)
						// ---------------------------------------------------------
						hdx := sx - heroCX
						hdy := sy - heroCY
						hdRaw := math.Hypot(hdx, hdy)
						inHeroDarkCore := hdRaw < heroCoreR*0.98

						if math.Abs(hdx) < heroAuraR && math.Abs(hdy) < heroAuraR {
							hd := hdRaw + wobbleA*1.05
							// 1) Luminous concentric carmine-rose & chrome-gold outer watercolor corona
							if hd < heroAuraR {
								u := hd / heroAuraR
								auraMask := common.Smoothstep(1.0, 0.22, u)
								ringWave := 0.5 + 0.5*math.Cos(u*16.0-phi)
								ar := goldR*(1.0-0.68*ringWave) + carmR*(0.68*ringWave)
								ag := goldG*(1.0-0.68*ringWave) + carmG*(0.68*ringWave)
								ab := goldB*(1.0-0.68*ringWave) + carmB*(0.68*ringWave)
								auraRim := math.Exp(-math.Pow((hd-heroAuraR*0.85)/0.011, 2.0))
								alpha := common.Clamp01((0.42*auraMask + 0.25*auraRim) * paperTooth)
								r, g, b = applyGouacheGlaze(r, g, b, ar, ag, ab, alpha, 0.72)
							}

							// 2) Saturated Royal Ultramarine Cobalt outer halo ring
							haloR := heroCoreR * 1.32
							if hd < haloR+aa {
								dHalo := hd - haloR
								cov := common.Smoothstep(aa, -aa, dHalo)
								rim := math.Exp(-math.Pow(dHalo+0.004, 2.0) / 0.000016)
								alpha := cov * common.Clamp01((0.86+0.18*rim)*paperTooth)
								r = r*(1.0-alpha*0.86) + (cobR*(1.0-0.15*rim))*alpha*0.86
								g = g*(1.0-alpha*0.86) + (cobG*(1.0-0.15*rim))*alpha*0.86
								b = b*(1.0-alpha*0.86) + (cobB*(1.0-0.15*rim))*alpha*0.86
							}

							// 3) Vivid Carmine-Magenta inner eclipse collar ring
							carmRRad := heroCoreR * 1.11
							if hd < carmRRad+aa {
								dCarm := hd - carmRRad
								cov := common.Smoothstep(aa, -aa, dCarm)
								r = r*(1.0-0.88*cov) + carmR*0.88*cov
								g = g*(1.0-0.88*cov) + carmG*0.88*cov
								b = b*(1.0-0.88*cov) + carmB*0.88*cov
							}

							// 4) Deep Weimar Carbon-Indigo cosmic eclipse disc
							if hd < heroCoreR+aa {
								dCore := hd - heroCoreR
								cov := common.Smoothstep(aa, -aa, dCore)
								coreU := common.Clamp01(hd / heroCoreR)
								cr := indR*(1.0-coreU*0.72) + inkR*(coreU*0.72)
								cg := indG*(1.0-coreU*0.72) + inkG*(coreU*0.72)
								cb := indB*(1.0-coreU*0.72) + inkB*(coreU*0.72)
								r = r*(1.0-0.97*cov) + cr*0.97*cov
								g = g*(1.0-0.97*cov) + cg*0.97*cov
								b = b*(1.0-0.97*cov) + cb*0.97*cov
							}

							// 5) Inner eccentric Vermilion & Chrome-Gold solar iris inside Hero Eclipse
							irisX := heroCX - 0.017*math.Cos(phi*0.5+0.4)
							irisY := heroCY - 0.013*math.Sin(phi*0.5+0.4)
							id := math.Hypot(sx-irisX, sy-irisY) + wobbleB
							irisR := heroCoreR * 0.54
							if id < irisR+aa {
								cov := common.Smoothstep(aa, -aa, id-irisR)
								r = r*(1.0-0.92*cov) + vermR*0.92*cov
								g = g*(1.0-0.92*cov) + vermG*0.92*cov
								b = b*(1.0-0.92*cov) + vermB*0.92*cov
							}
							pupilR := heroCoreR * 0.27
							if id < pupilR+aa {
								cov := common.Smoothstep(aa, -aa, id-pupilR)
								r = r*(1.0-0.96*cov) + goldR*0.96*cov
								g = g*(1.0-0.96*cov) + goldG*0.96*cov
								b = b*(1.0-0.96*cov) + goldB*0.96*cov
							}

							// 6) Secondary small Viridian-Teal inner satellite moon inside Hero Eclipse
							moonX := heroCX + 0.036*math.Cos(phi*0.5-0.8)
							moonY := heroCY + 0.032*math.Sin(phi*0.5-0.8)
							md := math.Hypot(sx-moonX, sy-moonY) - heroCoreR*0.16
							if md < aa {
								cov := common.Smoothstep(aa, -aa, md)
								r = r*(1.0-0.90*cov) + tealR*0.90*cov
								g = g*(1.0-0.90*cov) + tealG*0.90*cov
								b = b*(1.0-0.90*cov) + tealB*0.90*cov
							}

							// 7) Crisp cream-white crescent highlight arc inside Hero Core
							crescD := math.Abs(hd-heroCoreR*0.80) - 0.0022
							if crescD < aa && (hdx*0.7-hdy*0.7) > 0 {
								cov := common.Smoothstep(aa, -aa, crescD)
								r = r*(1.0-0.88*cov) + basePaperR*0.88*cov
								g = g*(1.0-0.88*cov) + basePaperG*0.88*cov
								b = b*(1.0-0.88*cov) + basePaperB*0.88*cov
							}
						}

						// ---------------------------------------------------------
						// LAYER B: TRANSLUCENT GOUACHE SHAPES (SPECTRAL GLAZING)
						// ---------------------------------------------------------
						for i := range shapes {
							sh := &shapes[i]
							if sx < sh.minX || sx > sh.maxX || sy < sh.minY || sy > sh.maxY {
								continue
							}
							wob := wobbleA + wobbleB*math.Sin(sh.noisePhase)
							if sh.kind == 2 {
								wob *= 0.40
							}
							sdf := evalGouacheSDF(sx, sy, sh) + wob
							if sdf < aa {
								cov := common.Smoothstep(aa, -aa, sdf)
								rimDist := sdf + 0.0030
								wetRim := math.Exp(-(rimDist * rimDist) / 0.000010)
								washVar := 0.94 + 0.10*nLow
								effAlpha := cov * common.Clamp01((sh.opacity*washVar+sh.rimBoost*wetRim)*paperTooth)
								rimDark := 1.0 - 0.14*wetRim
								r, g, b = applyGouacheGlaze(
									r, g, b,
									sh.r*rimDark, sh.g*rimDark, sh.b*rimDark,
									effAlpha, sh.subMix,
								)
								if sh.inkBorder > 0 {
									dBorder := math.Abs(sdf) - sh.inkBorder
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
						// LAYER C: CURVED BAUHAUS CHECKERBOARD FRAGMENTS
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
									r = r*(1.0-0.75*cov) + basePaperR*0.75*cov
									g = g*(1.0-0.75*cov) + basePaperG*0.75*cov
									b = b*(1.0-0.75*cov) + basePaperB*0.75*cov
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
						// LAYER D: UNDULATING SINE-RIBBON WAVES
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
									waveY := rb.amp * env * math.Sin(2.0*math.Pi*rb.freq*t+rb.phaseOff)
									var d float64
									if rb.isFilled {
										lo := math.Min(0.0, waveY) - rb.thick*0.5
										hi := math.Max(0.0, waveY) + rb.thick*0.5
										d = math.Max(lo-perp, perp-hi)
									} else {
										d = math.Abs(perp-waveY) - rb.thick*(0.65+0.45*env)
									}
									if d < aa {
										cov := common.Smoothstep(aa, -aa, d) * 0.94
										r = r*(1.0-cov) + rb.r*cov
										g = g*(1.0-cov) + rb.g*cov
										b = b*(1.0-cov) + rb.b*cov
									}
								}
							}
						}

						// ---------------------------------------------------------
						// LAYER E: COMPASS ARCS & GRADUATED TICKS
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
								dAng := math.Abs(wrapAngleDiff(ang, ca.angCenter)) - ca.angHalf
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
						// LAYER F: PRECISION WEIMAR INDIA-INK CHORD LINES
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
								if ch.invertHero && inHeroDarkCore {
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
						// LAYER G: CRISP FLOATING ACCENT SATELLITES & MICRO-HALOS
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
								r, g, b = applyGouacheGlaze(r, g, b, sat.haloR, sat.haloG, sat.haloB, hMask, 0.70)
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
						// LAYER H: HAIRLINE ARCHIVAL GALLERY FRAMING RULE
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

// applyGouacheGlaze blends a translucent gouache layer over an existing canvas color (bgR, bgG, bgB)
// using Spectral Kubelka-Munk / RYB subtractive pigment physics.
// When Cadmium Gold (minus-blue filter) and Ultramarine/Cerulean (minus-red filter) overlap,
// red and blue are strongly absorbed while the shared green spectral band passes through,
// producing a luminous Viridian-Emerald overlap instead of muddy RGB brown!
func applyGouacheGlaze(bgR, bgG, bgB, pigR, pigG, pigB, alpha, subMix float64) (float64, float64, float64) {
	// Detect whether background already carries a cool blue/cerulean wash or warm yellow/gold wash
	// (normalized for warm rag paper where baseline B is ~0.86 of R)
	bgBlueExcess := common.Clamp01((bgB*1.12 - bgR) * 2.8)
	bgYellowExcess := common.Clamp01((math.Min(bgR, bgG*1.35) - bgB*1.18) * 2.0)
	bgRedExcess := common.Clamp01((bgR - bgG*1.38) * 2.0)

	pigBlueExcess := common.Clamp01((pigB - pigR) * 2.2)
	pigYellowExcess := common.Clamp01((math.Min(pigR, pigG*1.45) - pigB) * 1.8)
	pigRedExcess := common.Clamp01((pigR - pigG*1.4) * 1.8)

	// RYB spectral overlap synergies:
	emeraldMix := common.Clamp01(bgBlueExcess*pigYellowExcess + bgYellowExcess*pigBlueExcess)
	violetMix := common.Clamp01(bgBlueExcess*pigRedExcess + bgRedExcess*pigBlueExcess)
	amberMix := common.Clamp01(bgYellowExcess*pigRedExcess + bgRedExcess*pigYellowExcess)

	// Base spectral filter transmittance
	trR := common.Clamp01(0.10 + 0.90*pigR)
	trG := common.Clamp01(0.12 + 0.90*pigG)
	trB := common.Clamp01(0.10 + 0.90*pigB)

	multR := bgR * trR
	multG := bgG * trG
	multB := bgB * trB

	targetR := subMix*multR + (1.0-subMix)*pigR
	targetG := subMix*multG + (1.0-subMix)*pigG
	targetB := subMix*multB + (1.0-subMix)*pigB

	// Infuse spectral secondary brilliance at pigment intersections
	if emeraldMix > 0.01 {
		// Luminous Bauhaus Viridian-Emerald (#129E68 in linear RGB ~ 0.012, 0.34, 0.14)
		emW := common.Clamp01(emeraldMix * 0.85)
		targetR = targetR*(1.0-emW) + 0.018*emW
		targetG = targetG*(1.0-emW) + 0.380*emW
		targetB = targetB*(1.0-emW) + 0.145*emW
	}
	if violetMix > 0.01 {
		// Rich Royal Plum-Violet (#5A1E8C in linear RGB ~ 0.10, 0.015, 0.26)
		viW := common.Clamp01(violetMix * 0.80)
		targetR = targetR*(1.0-viW) + 0.120*viW
		targetG = targetG*(1.0-viW) + 0.018*viW
		targetB = targetB*(1.0-viW) + 0.280*viW
	}
	if amberMix > 0.01 {
		// Fiery Tangerine-Scarlet (#F05218 in linear RGB ~ 0.87, 0.085, 0.01)
		amW := common.Clamp01(amberMix * 0.75)
		targetR = targetR*(1.0-amW) + 0.860*amW
		targetG = targetG*(1.0-amW) + 0.110*amW
		targetB = targetB*(1.0-amW) + 0.012*amW
	}

	outR := bgR*(1.0-alpha) + targetR*alpha
	outG := bgG*(1.0-alpha) + targetG*alpha
	outB := bgB*(1.0-alpha) + targetB*alpha
	return outR, outG, outB
}

func evalGouacheSDF(x, y float64, s *ksGouacheShape) float64 {
	dx := x - s.cx
	dy := y - s.cy
	switch s.kind {
	case 0: // Full circle
		return math.Hypot(dx, dy) - s.radius
	case 1: // Semicircle (half-disc cut by diameter line along angle)
		dCirc := math.Hypot(dx, dy) - s.radius
		nx := -math.Sin(s.angle)
		ny := math.Cos(s.angle)
		dPlane := -(dx*nx + dy*ny)
		return math.Max(dCirc, dPlane)
	case 2: // Exact 2D 3-vertex triangle SDF (crisp vertices at A, B, T)
		return sdTriangle2D(x, y, s.ax, s.ay, s.bx, s.by, s.tx, s.ty)
	case 3: // Concentric ring (annulus)
		r := math.Hypot(dx, dy)
		midR := 0.5 * (s.radius + s.innerR)
		halfThick := 0.5 * (s.radius - s.innerR)
		return math.Abs(r-midR) - halfThick
	default:
		return math.Hypot(dx, dy) - s.radius
	}
}

// sdTriangle2D computes the exact signed distance to a 2D triangle (ax,ay)-(bx,by)-(cx,cy).
func sdTriangle2D(px, py, ax, ay, bx, by, cx, cy float64) float64 {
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

func makeSineRibbon(x0, y0, x1, y1, amp, freq, phaseOff, thick, r, g, b float64, isFilled bool) ksSineRibbon {
	dx := x1 - x0
	dy := y1 - y0
	l := math.Hypot(dx, dy)
	ux, uy := dx/l, dy/l
	nx, ny := -uy, ux
	pad := amp + thick + 0.01
	return ksSineRibbon{
		x0: x0, y0: y0, x1: x1, y1: y1,
		ux: ux, uy: uy, nx: nx, ny: ny,
		length: l, amp: amp, freq: freq,
		phaseOff: phaseOff, thick: thick,
		r: r, g: g, b: b, isFilled: isFilled,
		minX: math.Min(x0, x1) - pad,
		maxX: math.Max(x0, x1) + pad,
		minY: math.Min(y0, y1) - pad,
		maxY: math.Max(y0, y1) + pad,
	}
}

func makeCheckerGrid(cx, cy, angle float64, cols, rows int, cellSize, bend float64) ksCheckerGrid {
	rad := 0.65 * math.Hypot(float64(cols)*cellSize, float64(rows)*cellSize)
	return ksCheckerGrid{
		cx: cx, cy: cy,
		cosA: math.Cos(angle), sinA: math.Sin(angle),
		cols: cols, rows: rows,
		cellSize: cellSize, bend: bend,
		minX: cx - rad, maxX: cx + rad,
		minY: cy - rad, maxY: cy + rad,
	}
}

func wrapAngleDiff(a, b float64) float64 {
	d := math.Mod(a-b+math.Pi, 2.0*math.Pi)
	if d < 0 {
		d += 2.0 * math.Pi
	}
	return d - math.Pi
}
