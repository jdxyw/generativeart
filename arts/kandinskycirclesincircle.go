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

type kandinskyCirclesInCircle struct {
	orbs  int
	beams int
	grain float64
}

// NewKandinskyCirclesInCircle returns a KandinskyCirclesInCircle generator that synthesizes
// a Weimar Bauhaus geometric gouache, watercolor & India-ink cosmic composition inspired by
// Wassily Kandinsky's "Circles in a Circle" (Kreise im Kreis, 1923, Philadelphia Museum of Art)
// and "Several Circles" (Einige Kreise, 1926, Solomon R. Guggenheim Museum):
// a monumental heavy India-ink master ring centered on warm archival Bauhaus cotton rag paper;
// two intersecting translucent diagonal searchlight beams (Cadmium Yellow-Gold and Cobalt-Cerulean)
// whose central intersection glazes into a luminous Viridian-Emerald diamond via RYB subtractive
// physics; 24-26 planetary watercolor orbs of dramatic scale contrast (including a velvety
// midnight-carbon hero planet with a rose-carmine & golden-ochre corona, overlapping primary/secondary
// gouache discs with capillary wet-edge rims, concentric target rings, crescent overlaps, and
// satellite dots); and razor-sharp ruling-pen secant/diameter chords that counter-change to
// luminous cream-gold inside dark carbon cores.
func NewKandinskyCirclesInCircle(orbs int, beams int, grain float64) *kandinskyCirclesInCircle {
	if orbs <= 0 {
		orbs = 24
	}
	if beams <= 0 {
		beams = 2
	}
	if grain <= 0 {
		grain = 1.0
	}
	return &kandinskyCirclesInCircle{
		orbs:  common.ConstrainInt(orbs, 10, 42),
		beams: common.ConstrainInt(beams, 1, 4),
		grain: common.Constrain(grain, 0.2, 2.0),
	}
}

// Generative renders the static KandinskyCirclesInCircle composition.
func (kc *kandinskyCirclesInCircle) Generative(c *generativeart.Canva) {
	kc.GenerativeFrame(c, 0, 1, 0.0)
}

type kcicBeamQuad struct {
	ax, ay, bx, by float64 // start segment endpoints
	cx, cy, dx, dy float64 // end segment endpoints
	ux, uy, nx, ny float64 // axis unit vector and perpendicular normal
	ox, oy         float64 // beam origin midpoint
	length         float64
	w0, w1         float64 // half-widths at start and end
	r, g, b        float64
	opacity        float64
	rimBoost       float64
	subMix         float64
	edgeInk        float64
	minX, maxX     float64
	minY, maxY     float64
}

type kcicOrb struct {
	kind                int // 0: filled gouache disc, 1: concentric target ring, 2: hollow ink circle, 3: dark carbon-indigo disc, 4: crescent-eclipsed disc
	cx, cy              float64
	radius              float64
	innerR              float64
	r, g, b             float64
	innerColR           float64
	innerColG           float64
	innerColB           float64
	hasInnerCore        bool
	hasHalo             bool
	haloR, haloG, haloB float64
	haloRad             float64
	opacity             float64
	rimBoost            float64
	subMix              float64
	inkBorder           float64
	crescOffX           float64
	crescOffY           float64
	crescRad            float64
	noisePhase          float64
	minX, maxX          float64
	minY, maxY          float64
}

type kcicInkChord struct {
	x0, y0, x1, y1 float64
	ux, uy, length float64
	thick0, thick1 float64
	r, g, b        float64
	opacity        float64
	invertDark     bool // when true, counter-changes to luminous cream-gold inside dark carbon discs
	minX, maxX     float64
	minY, maxY     float64
}

type kcicCompassArc struct {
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

// GenerativeFrame renders frame frameIdx of a seamless 360-degree looping KandinskyCirclesInCircle animation.
func (kc *kandinskyCirclesInCircle) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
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
		seed = 19230926
	}
	ne := common.NewNoiseEngine(seed)

	// =========================================================================
	// 1. CURATED WEIMAR BAUHAUS GOUACHE & INDIA-INK PALETTE (HIGH-CHROMA)
	// =========================================================================
	cCarbon := color.RGBA{R: 18, G: 20, B: 28, A: 255}     // #12141C Deep Weimar Carbon Ink
	cCobalt := color.RGBA{R: 18, G: 82, B: 188, A: 255}    // #1252BC Kandinsky Ultramarine Cobalt
	cCerulean := color.RGBA{R: 30, G: 136, B: 204, A: 255} // #1E88CC Luminous Bauhaus Cerulean
	cTeal := color.RGBA{R: 16, G: 152, B: 118, A: 255}     // #109876 Viridian Emerald-Teal
	cVermilion := color.RGBA{R: 228, G: 46, B: 32, A: 255} // #E42E20 Bauhaus Cadmium Vermilion
	cGold := color.RGBA{R: 252, G: 204, B: 24, A: 255}     // #FCCC18 Luminous Cadmium Lemon-Gold
	cCarmine := color.RGBA{R: 214, G: 44, B: 102, A: 255}  // #D62C66 Weimar Carmine-Rose
	cViolet := color.RGBA{R: 102, G: 36, B: 154, A: 255}   // #66249A Royal Plum-Violet
	cAmber := color.RGBA{R: 244, G: 126, B: 26, A: 255}    // #F47E1A Warm Tangerine-Ochre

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
		cCerulean,
		cTeal,
		cVermilion,
		cGold,
		cCarmine,
		cViolet,
		cCarbon,
	)

	colCarbon := render.LerpOklab(cCarbon, palGrad.SampleOklab(0.00), blendAmt*0.5)
	colCobalt := render.LerpOklab(cCobalt, palGrad.SampleOklab(0.14), blendAmt)
	colCerulean := render.LerpOklab(cCerulean, palGrad.SampleOklab(0.28), blendAmt)
	colTeal := render.LerpOklab(cTeal, palGrad.SampleOklab(0.42), blendAmt)
	colVermilion := render.LerpOklab(cVermilion, palGrad.SampleOklab(0.56), blendAmt)
	colGold := render.LerpOklab(cGold, palGrad.SampleOklab(0.70), blendAmt)
	colCarmine := render.LerpOklab(cCarmine, palGrad.SampleOklab(0.82), blendAmt)
	colViolet := render.LerpOklab(cViolet, palGrad.SampleOklab(0.92), blendAmt)
	colAmber := render.LerpOklab(cAmber, colGold, 0.28)
	colIndigo := render.LerpOklab(colCarbon, colCobalt, 0.26)

	inkR, inkG, inkB, _ := render.ColorToLinearRGB(colCarbon)
	cobR, cobG, cobB, _ := render.ColorToLinearRGB(colCobalt)
	cerR, cerG, cerB, _ := render.ColorToLinearRGB(colCerulean)
	tealR, tealG, tealB, _ := render.ColorToLinearRGB(colTeal)
	vermR, vermG, vermB, _ := render.ColorToLinearRGB(colVermilion)
	goldR, goldG, goldB, _ := render.ColorToLinearRGB(colGold)
	carmR, carmG, carmB, _ := render.ColorToLinearRGB(colCarmine)
	vioR, vioG, vioB, _ := render.ColorToLinearRGB(colViolet)
	ambR, ambG, ambB, _ := render.ColorToLinearRGB(colAmber)
	indR, indG, indB, _ := render.ColorToLinearRGB(colIndigo)

	// Warm archival cold-pressed Bauhaus rag paper (#F2ECE0)
	paperRGBA := color.RGBA{R: 242, G: 236, B: 224, A: 255}
	paperR, paperG, paperB, _ := render.ColorToLinearRGB(paperRGBA)

	// =========================================================================
	// 2. MONUMENTAL HEAVY INDIA-INK MASTER RING (CENTERED NEAR 0.50, 0.50)
	// =========================================================================
	masterCX := 0.500 + 0.0020*math.Cos(phi)
	masterCY := 0.500 + 0.0020*math.Sin(phi)
	masterOuterR := 0.396 * (1.0 + 0.006*math.Sin(phi))
	masterStroke := 0.0172 // monumental hand-inked Weimar master ring stroke
	masterMidR := masterOuterR - 0.5*masterStroke
	masterHalfT := 0.5 * masterStroke

	// =========================================================================
	// 3. INTERSECTING TRANSLUCENT DIAGONAL SEARCHLIGHT BEAMS
	// =========================================================================
	makeBeam := func(x0, y0, x1, y1, w0, w1, r, g, b, op, rim, sub, edgeInk, swayPh float64) kcicBeamQuad {
		sw := 0.0035 * math.Sin(phi+swayPh)
		x0, y0 = x0+sw, y0-sw
		x1, y1 = x1-sw, y1+sw
		dx, dy := x1-x0, y1-y0
		l := math.Hypot(dx, dy)
		ux, uy := dx/l, dy/l
		nx, ny := -uy, ux
		ax, ay := x0+nx*w0, y0+ny*w0
		bx, by := x0-nx*w0, y0-ny*w0
		cx, cy := x1+nx*w1, y1+ny*w1
		dx2, dy2 := x1-nx*w1, y1-ny*w1
		minX := math.Min(math.Min(ax, bx), math.Min(cx, dx2)) - 0.015
		maxX := math.Max(math.Max(ax, bx), math.Max(cx, dx2)) + 0.015
		minY := math.Min(math.Min(ay, by), math.Min(cy, dy2)) - 0.015
		maxY := math.Max(math.Max(ay, by), math.Max(cy, dy2)) + 0.015
		return kcicBeamQuad{
			ax: ax, ay: ay, bx: bx, by: by,
			cx: cx, cy: cy, dx: dx2, dy: dy2,
			ux: ux, uy: uy, nx: nx, ny: ny,
			ox: x0, oy: y0, length: l,
			w0: w0, w1: w1,
			r: r, g: g, b: b,
			opacity: op, rimBoost: rim, subMix: sub, edgeInk: edgeInk,
			minX: minX, maxX: maxX, minY: minY, maxY: maxY,
		}
	}

	rawBeams := []kcicBeamQuad{
		// Beam A: Luminous translucent Cadmium Yellow-Gold wedge sweeping from upper-left across master ring to lower-right!
		makeBeam(0.110, 0.140, 0.890, 0.860, 0.032, 0.110, goldR, goldG, goldB, 0.68, 0.28, 0.78, 0.0008, 0.0),
		// Beam B: Airy translucent Cobalt-Cerulean wedge sweeping from upper-right across master ring to lower-left!
		// Where Beam A and Beam B cross near (0.50, 0.50), RYB subtractive glazing turns the intersection into a glowing Viridian-Emerald diamond!
		makeBeam(0.885, 0.135, 0.115, 0.865, 0.030, 0.108, cerR, cerG, cerB, 0.64, 0.30, 0.80, 0.0008, 1.4),
		// Optional Beam C (when beams >= 3): Warm Rose-Carmine narrow harmonic counter-shaft
		makeBeam(0.180, 0.580, 0.830, 0.340, 0.016, 0.044, carmR, carmG, carmB, 0.42, 0.20, 0.74, 0.0006, 2.6),
		// Optional Beam D (when beams >= 4): Soft Viridian-Teal zenith-to-nadir shaft
		makeBeam(0.420, 0.110, 0.580, 0.890, 0.015, 0.042, tealR, tealG, tealB, 0.40, 0.20, 0.74, 0.0006, 3.8),
	}
	activeBeams := rawBeams[:kc.beams]

	// =========================================================================
	// 4. 25 RYB-GLAZED PLANETARY WATERCOLOR ORBS OF DRAMATIC SCALE CONTRAST
	// =========================================================================
	makeOrb := func(
		kind int, cx, cy, rad, inR float64,
		r, g, b float64,
		hasInner bool, icR, icG, icB float64,
		hasHalo bool, hR, hG, hB, haloMult float64,
		op, rim, sub, inkB, ph float64,
	) kcicOrb {
		dX := 0.0036 * math.Cos(phi+ph)
		dY := 0.0036 * math.Sin(phi+ph*1.2)
		sc := 1.0 + 0.020*math.Sin(phi+ph)
		cx += dX
		cy += dY
		rad *= sc
		inR *= sc
		hRad := rad * haloMult * (1.0 + 0.025*math.Sin(phi+ph-0.5))
		maxR := rad
		if kind == 3 && rad > 0.065 {
			// Hero multi-ringed eclipse planet has outer Ultramarine & Carmine corona rings up to 1.28*rad
			if rad*1.32 > maxR {
				maxR = rad * 1.32
			}
		}
		if hasHalo && hRad > maxR {
			maxR = hRad
		}
		pad := maxR + 0.016
		return kcicOrb{
			kind: kind, cx: cx, cy: cy, radius: rad, innerR: inR,
			r: r, g: g, b: b,
			hasInnerCore: hasInner, innerColR: icR, innerColG: icG, innerColB: icB,
			hasHalo: hasHalo, haloR: hR, haloG: hG, haloB: hB, haloRad: hRad,
			opacity: op, rimBoost: rim, subMix: sub, inkBorder: inkB,
			noisePhase: ph,
			minX: cx - pad, maxX: cx + pad, minY: cy - pad, maxY: cy + pad,
		}
	}

	curatedOrbs := []kcicOrb{
		// 0: HERO MULTI-RINGED MIDNIGHT-CARBON SOLAR ECLIPSE PLANET (upper-left interior of master ring)
		// Features outer Ultramarine corona ring, Carmine-Magenta collar ring, velvety Carbon-Indigo core,
		// eccentric Vermilion & Gold iris, tiny Viridian moon, and soft atmospheric Rose-Gold aura!
		makeOrb(3, 0.352, 0.348, 0.076, 0.038, indR, indG, indB, true, vermR, vermG, vermB, true, carmR, carmG, carmB, 1.92, 0.98, 0.24, 0.76, 0.0012, 0.0),

		// 1: Large Luminous Cadmium Vermilion Planet (right-of-center) kissing the Viridian beam diamond & overlapping Cobalt (#2) -> rich Royal Plum-Violet lens!
		makeOrb(0, 0.548, 0.468, 0.064, 0.0, vermR, vermG, vermB, false, 0, 0, 0, true, goldR, goldG, goldB, 1.38, 0.86, 0.32, 0.84, 0.0010, 0.6),

		// 2: Large Royal Ultramarine Cobalt Planet overlapping Vermilion (#1) & Lemon-Gold (#3) -> dual Royal Plum & Viridian-Emerald lenses!
		makeOrb(0, 0.608, 0.542, 0.068, 0.0, cobR, cobG, cobB, false, 0, 0, 0, true, cerR, cerG, cerB, 1.36, 0.86, 0.34, 0.86, 0.0010, 1.2),

		// 3: Luminous Cadmium Lemon-Gold Planet overlapping Ultramarine (#2) -> vibrant Viridian-Emerald vesica piscis lens!
		makeOrb(0, 0.522, 0.605, 0.058, 0.0, goldR, goldG, goldB, false, 0, 0, 0, false, 0, 0, 0, 1.0, 0.90, 0.32, 0.86, 0.0009, 1.8),

		// 4: Upper-Right Mineral Viridian-Emerald Disc perched inside the upper-right Beam B shaft
		makeOrb(0, 0.648, 0.312, 0.054, 0.0, tealR, tealG, tealB, false, 0, 0, 0, true, goldR, goldG, goldB, 1.45, 0.86, 0.30, 0.82, 0.0009, 2.4),

		// 5: Upper-Right Overlapping Warm Cadmium-Gold Disc kissing Viridian (#4) -> glowing Chartreuse-Emerald lens!
		makeOrb(0, 0.702, 0.362, 0.046, 0.0, goldR, goldG, goldB, false, 0, 0, 0, false, 0, 0, 0, 1.0, 0.90, 0.30, 0.84, 0.0009, 3.0),

		// 6: Secondary Dark Carbon-Indigo Eclipse Planet in lower-right cluster (anchors diagonal chord counter-change!)
		makeOrb(3, 0.692, 0.648, 0.052, 0.020, inkR, inkG, inkB, true, goldR, goldG, goldB, true, ambR, ambG, ambB, 1.60, 0.97, 0.22, 0.74, 0.0010, 3.6),

		// 7: Lower-Left Weimar Carmine-Rose Planet overlapping Cerulean (#8) -> deep Amethyst-Violet lens!
		makeOrb(0, 0.348, 0.625, 0.054, 0.0, carmR, carmG, carmB, false, 0, 0, 0, false, 0, 0, 0, 1.0, 0.86, 0.32, 0.84, 0.0009, 4.2),

		// 8: Lower-Left Luminous Cerulean Blue Disc overlapping Carmine (#7) -> rich Royal Violet intersection!
		makeOrb(0, 0.298, 0.568, 0.045, 0.0, cerR, cerG, cerB, false, 0, 0, 0, false, 0, 0, 0, 1.0, 0.86, 0.32, 0.84, 0.0008, 4.8),

		// 9: Nested Concentric Target Ring (Royal Violet outer ring + Luminous Gold inner core) at upper-center
		makeOrb(1, 0.538, 0.222, 0.044, 0.023, vioR, vioG, vioB, true, goldR, goldG, goldB, false, 0, 0, 0, 1.0, 0.90, 0.28, 0.78, 0.0009, 5.4),

		// 10: Nested Concentric Target Ring (Cadmium Vermilion outer ring + Royal Cobalt inner core) at lower-center
		makeOrb(1, 0.468, 0.752, 0.042, 0.021, vermR, vermG, vermB, true, cobR, cobG, cobB, true, goldR, goldG, goldB, 1.50, 0.90, 0.28, 0.78, 0.0009, 0.3),

		// 11: Mid-Left Luminous Gold Disc overlapping Vermilion (#12) -> fiery Tangerine-Scarlet lens!
		makeOrb(0, 0.212, 0.442, 0.040, 0.0, goldR, goldG, goldB, false, 0, 0, 0, false, 0, 0, 0, 1.0, 0.90, 0.30, 0.84, 0.0008, 0.9),

		// 12: Mid-Left Cadmium Vermilion Disc overlapping Gold (#11) -> glowing Scarlet-Orange lens!
		makeOrb(0, 0.248, 0.478, 0.033, 0.0, vermR, vermG, vermB, false, 0, 0, 0, false, 0, 0, 0, 1.0, 0.88, 0.30, 0.84, 0.0008, 1.5),

		// 13: Right-Flank Royal Violet Disc balanced in open ivory space
		makeOrb(0, 0.772, 0.492, 0.038, 0.0, vioR, vioG, vioB, false, 0, 0, 0, false, 0, 0, 0, 1.0, 0.86, 0.30, 0.80, 0.0008, 2.1),

		// 14: Delicate Crescent-Eclipsed Gold & Vermilion Orb in upper-left Beam A
		{
			kind: 4, cx: 0.238 + 0.003*math.Cos(phi+2.7), cy: 0.238 + 0.003*math.Sin(phi+2.7),
			radius: 0.034, innerR: 0.0,
			r: goldR, g: goldG, b: goldB,
			hasInnerCore: true, innerColR: vermR, innerColG: vermG, innerColB: vermB,
			crescOffX: 0.011, crescOffY: -0.008, crescRad: 0.026,
			opacity: 0.92, rimBoost: 0.28, subMix: 0.78, inkBorder: 0.0009,
			noisePhase: 2.7,
			minX: 0.18, maxX: 0.30, minY: 0.18, maxY: 0.30,
		},

		// 15: Crisp Hollow Ruling-Pen India-Ink Circle intersecting Hero Planet's upper-right corona
		makeOrb(2, 0.432, 0.278, 0.035, 0.0315, inkR, inkG, inkB, false, 0, 0, 0, false, 0, 0, 0, 1.0, 0.95, 0.0, 0.0, 0.0, 3.3),

		// 16: Crisp Hollow Ruling-Pen India-Ink Circle in lower-right quadrant intersecting Dark Eclipse (#6)
		makeOrb(2, 0.625, 0.702, 0.031, 0.0280, inkR, inkG, inkB, false, 0, 0, 0, false, 0, 0, 0, 1.0, 0.94, 0.0, 0.0, 0.0, 3.9),

		// 17: Medium-Small Cobalt Blue Satellite Orb crossing the upper-right Master Ring perimeter!
		makeOrb(0, 0.768, 0.232, 0.028, 0.0, cobR, cobG, cobB, false, 0, 0, 0, true, cerR, cerG, cerB, 1.65, 0.90, 0.28, 0.78, 0.0008, 4.5),

		// 18: Medium-Small Vermilion-Coral Satellite Orb crossing the lower-left Master Ring perimeter!
		makeOrb(0, 0.222, 0.758, 0.027, 0.0, vermR, vermG, vermB, false, 0, 0, 0, true, goldR, goldG, goldB, 1.68, 0.92, 0.28, 0.78, 0.0008, 5.1),

		// 19: Small Dark Carbon-Black Satellite Moon near top of Master Ring
		makeOrb(3, 0.435, 0.165, 0.021, 0.0, inkR, inkG, inkB, false, 0, 0, 0, true, carmR, carmG, carmB, 1.75, 0.96, 0.20, 0.70, 0.0007, 5.7),

		// 20: Small Luminous Lemon-Gold Satellite Orb in lower-right Beam A
		makeOrb(0, 0.768, 0.722, 0.023, 0.0, goldR, goldG, goldB, false, 0, 0, 0, true, ambR, ambG, ambB, 1.60, 0.92, 0.26, 0.76, 0.0007, 0.4),

		// 21: Small Carmine-Magenta Ringed Satellite in lower-left open field
		makeOrb(1, 0.195, 0.565, 0.021, 0.010, carmR, carmG, carmB, true, goldR, goldG, goldB, false, 0, 0, 0, 1.0, 0.90, 0.24, 0.74, 0.0007, 1.1),

		// 22: Tiny Crisp Viridian-Emerald Satellite Dot inside the central crossing diamond
		makeOrb(0, 0.455, 0.492, 0.015, 0.0, tealR, tealG, tealB, false, 0, 0, 0, true, goldR, goldG, goldB, 1.75, 0.94, 0.24, 0.74, 0.0007, 1.9),

		// 23: Tiny Crisp Cobalt-Blue Satellite Dot near lower-left chord
		makeOrb(0, 0.375, 0.728, 0.014, 0.0, cobR, cobG, cobB, false, 0, 0, 0, true, cerR, cerG, cerB, 1.75, 0.94, 0.22, 0.72, 0.0006, 2.5),

		// 24: Tiny Crisp Vermilion Satellite Dot floating outside upper-left of Master Ring
		makeOrb(0, 0.162, 0.288, 0.013, 0.0, vermR, vermG, vermB, false, 0, 0, 0, true, goldR, goldG, goldB, 1.85, 0.94, 0.22, 0.72, 0.0006, 3.2),

		// 25: Tiny Hollow Ink Ring Satellite floating outside lower-right of Master Ring
		makeOrb(2, 0.832, 0.688, 0.015, 0.0125, inkR, inkG, inkB, false, 0, 0, 0, false, 0, 0, 0, 1.0, 0.92, 0.0, 0.0, 0.0, 3.8),
	}

	targetOrbs := kc.orbs
	if targetOrbs == 24 && len(curatedOrbs) >= 26 {
		targetOrbs = 25
	}
	orbs := make([]kcicOrb, 0, targetOrbs)
	for i := 0; i < targetOrbs; i++ {
		if i < len(curatedOrbs) {
			orbs = append(orbs, curatedOrbs[i])
		} else {
			// Golden-angle spiral inside the master circle for extra user-requested orbs
			idx := float64(i - len(curatedOrbs) + 1)
			ang := idx * 2.3999632
			rDist := 0.12 + 0.22*math.Sqrt(idx/float64(targetOrbs-len(curatedOrbs)+2))
			cx := 0.50 + rDist*math.Cos(ang)
			cy := 0.50 + rDist*math.Sin(ang)
			rad := 0.014 + 0.012*(0.5+0.5*math.Sin(idx*1.7))
			col := palGrad.SampleOklab(math.Mod(0.17*float64(i), 1.0))
			cr, cg, cb, _ := render.ColorToLinearRGB(col)
			orbs = append(orbs, makeOrb(0, cx, cy, rad, 0.0, cr, cg, cb, false, 0, 0, 0, false, 0, 0, 0, 1.0, 0.80, 0.26, 0.78, 0.0007, ang))
		}
	}

	// =========================================================================
	// 5. PRECISION INDIA-INK STRUCTURAL CHORDS & COMPASS ARCS (10 CHORDS)
	// =========================================================================
	rawChords := [][7]float64{
		// 0: Primary NW-to-SE diameter/secant spine slicing cleanly through Crescent (#14), Hero Planet (#0), central Viridian diamond, and Dark Eclipse (#6) (counter-changes!)
		{0.150, 0.165, 0.840, 0.785, 0.0035, 0.0014, 1},
		// 1: Primary NE-to-SW diameter/secant spine pinning Viridian (#4), Cobalt (#2), and Carmine (#7)
		{0.815, 0.205, 0.185, 0.795, 0.0032, 0.0014, 1},
		// 2: Upper secant chord slicing cleanly through Hero Planet (#0) & Upper Target Ring (#9) (counter-changes inside #0!)
		{0.195, 0.455, 0.685, 0.122, 0.0028, 0.0012, 1},
		// 3: Steep central secant chord linking Upper Target Ring (#9) through Vermilion/Gold (#1/#3) to Lower Target Ring (#10)
		{0.552, 0.115, 0.455, 0.850, 0.0024, 0.0011, 0},
		// 4: Lower-right architectural secant chord slicing through Lower Target Ring (#10) & Dark Planet (#6) (counter-changes inside #6!)
		{0.365, 0.800, 0.845, 0.577, 0.0028, 0.0012, 1},
		// 5-7: Parallel 3-line Bauhaus ruling-pen acoustic tension staff across upper-right Viridian/Gold cluster
		{0.440, 0.425, 0.835, 0.285, 0.0013, 0.0011, 0},
		{0.446, 0.441, 0.841, 0.301, 0.0012, 0.0010, 0},
		{0.452, 0.457, 0.847, 0.317, 0.0012, 0.0010, 0},
		// 8: Lower-left secant chord linking Mid-Left Gold/Vermilion (#11/#12) through Carmine/Cerulean (#7/#8)
		{0.155, 0.395, 0.435, 0.705, 0.0022, 0.0011, 0},
		// 9: Fine high-altitude parallel tension line above Chord #0
		{0.295, 0.150, 0.845, 0.645, 0.0014, 0.0012, 1},
	}

	chords := make([]kcicInkChord, 0, len(rawChords))
	for i, rc := range rawChords {
		sway := 0.0020 * math.Sin(phi+float64(i)*0.75)
		x0, y0 := rc[0]+sway, rc[1]-sway
		x1, y1 := rc[2]-sway, rc[3]+sway
		t0, t1 := rc[4], rc[5]
		invDark := rc[6] > 0.5
		dx, dy := x1-x0, y1-y0
		l := math.Hypot(dx, dy)
		pad := math.Max(t0, t1) + 0.005
		chords = append(chords, kcicInkChord{
			x0: x0, y0: y0, x1: x1, y1: y1,
			ux: dx / l, uy: dy / l, length: l,
			thick0: t0, thick1: t1,
			r: inkR, g: inkG, b: inkB,
			opacity:    0.94,
			invertDark: invDark,
			minX:       math.Min(x0, x1) - pad,
			maxX:       math.Max(x0, x1) + pad,
			minY:       math.Min(y0, y1) - pad,
			maxY:       math.Max(y0, y1) + pad,
		})
	}

	// 2 Delicate Tick-Marked Open Compass Arcs inside the Master Ring
	compassArcs := []kcicCompassArc{
		// 0: Graduated outer compass scale hugging the Hero Planet (#0)
		{
			cx: orbs[0].cx, cy: orbs[0].cy, radius: 0.118,
			angCenter: -0.35 + 0.06*math.Sin(phi), angHalf: 1.15,
			thick: 0.0014, r: inkR, g: inkG, b: inkB, opacity: 0.90,
			hasTicks: true, tickFreq: 22.0,
		},
		// 1: Counter-balanced graduated compass arc in the lower-right quadrant around Dark Planet (#6)
		{
			cx: orbs[6].cx, cy: orbs[6].cy, radius: 0.078,
			angCenter: 2.45 + 0.06*math.Cos(phi), angHalf: 1.12,
			thick: 0.0013, r: inkR, g: inkG, b: inkB, opacity: 0.88,
			hasTicks: true, tickFreq: 18.0,
		},
	}
	for i := range compassArcs {
		pad := compassArcs[i].radius + 0.012
		compassArcs[i].minX = compassArcs[i].cx - pad
		compassArcs[i].maxX = compassArcs[i].cx + pad
		compassArcs[i].minY = compassArcs[i].cy - pad
		compassArcs[i].maxY = compassArcs[i].cy + pad
	}

	// =========================================================================
	// 6. PARALLEL 2x2 SUPERSAMPLED ANALYTICAL SDF RENDERING
	// =========================================================================
	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	pxScale := 1.0 / math.Min(fw, fh)
	aa := 0.85 * pxScale
	grainAmt := kc.grain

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

					nLow := ne.Perlin2D(nx*6.5+1.7, ny*6.5+3.1)
					nMed := ne.Perlin2D(nx*26.0+5.3, ny*26.0+8.9)
					nFine := ne.Perlin2D(nx*85.0+11.0, ny*85.0+17.0)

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

					// Subtle atmospheric museum watercolor paper tone inside the Master Ring
					distCenterSq := (nx-masterCX)*(nx-masterCX) + (ny-masterCY)*(ny-masterCY)
					wGold := math.Exp(-((nx-0.46)*(nx-0.46)+(ny-0.46)*(ny-0.46))/0.095) * (0.048 + 0.015*nLow)
					wCool := math.Exp(-((nx-0.58)*(nx-0.58)+(ny-0.42)*(ny-0.42))/0.085) * (0.040 + 0.012*nLow)
					wRingGlow := math.Exp(-math.Pow(math.Sqrt(distCenterSq)-masterMidR, 2.0)/0.0035) * 0.032

					washPaperR := basePaperR*(1.0-wGold-wCool-wRingGlow) + goldR*(wGold+wRingGlow) + cerR*wCool
					washPaperG := basePaperG*(1.0-wGold-wCool-wRingGlow) + goldG*(wGold+wRingGlow) + cerG*wCool
					washPaperB := basePaperB*(1.0-wGold-wCool-wRingGlow) + goldB*(wGold+wRingGlow) + cerB*wCool

					wobbleA := 0.0017 * nLow
					wobbleB := 0.0010 * nMed
					paperTooth := 1.0 + 0.14*grainAmt*(0.6*nMed+0.4*nFine)

					var sumR, sumG, sumB float64

					for sIdx := 0; sIdx < 4; sIdx++ {
						sx := (float64(px) + subOffsets[sIdx][0]) / fw
						sy := (float64(py) + subOffsets[sIdx][1]) / fh

						r, g, b := washPaperR, washPaperG, washPaperB

						// ---------------------------------------------------------
						// LAYER A: INTERSECTING TRANSLUCENT DIAGONAL SEARCHLIGHT BEAMS
						// ---------------------------------------------------------
						var beamCov0, beamCov1 float64
						var beamRim0, beamRim1 float64
						for bIdx := range activeBeams {
							bm := &activeBeams[bIdx]
							if sx < bm.minX || sx > bm.maxX || sy < bm.minY || sy > bm.maxY {
								continue
							}
							dx := sx - bm.ox
							dy := sy - bm.oy
							u := (dx*bm.ux + dy*bm.uy) / bm.length
							v := dx*bm.nx + dy*bm.ny
							if u >= -0.02 && u <= 1.02 {
								uc := common.Clamp01(u)
								halfW := bm.w0*(1.0-uc) + bm.w1*uc
								dSide := math.Abs(v) - halfW + wobbleA*0.65
								dEnd := math.Max(-u*bm.length, (u-1.0)*bm.length)
								dBeam := math.Max(dSide, dEnd)
								if dBeam < aa {
									cov := common.Smoothstep(aa, -aa, dBeam)
									// Longitudinal searchlight falloff + soft capillary edge pooling
									longFade := common.Smoothstep(0.0, 0.08, uc) * common.Smoothstep(1.0, 0.88, uc)
									rimDist := dSide + 0.0032
									wetRim := math.Exp(-(rimDist * rimDist) / 0.000014)
									crossProfile := 0.84 + 0.16*(1.0-common.Clamp01(math.Abs(v)/(halfW+1e-6)))
									alpha := cov * longFade * common.Clamp01((bm.opacity*crossProfile+bm.rimBoost*wetRim)*paperTooth)
									rimDark := 1.0 - 0.10*wetRim
									// Glaze searchlight beam over paper with luminous watercolor clarity
									r, g, b = kcicApplyGouacheGlaze(
										r, g, b,
										bm.r*rimDark, bm.g*rimDark, bm.b*rimDark,
										alpha, 0.45,
									)
									if bIdx == 0 {
										beamCov0 = cov * longFade
										beamRim0 = wetRim
									} else if bIdx == 1 {
										beamCov1 = cov * longFade
										beamRim1 = wetRim
									}
									// Delicate ruling-pen graphite/ink guide hairline along searchlight flanks
									if bm.edgeInk > 0 && uc > 0.04 && uc < 0.94 {
										dFlank := math.Abs(dSide) - bm.edgeInk
										if dFlank < aa {
											fCov := common.Smoothstep(aa, -aa, dFlank) * 0.42 * longFade
											r = r*(1.0-fCov) + inkR*fCov
											g = g*(1.0-fCov) + inkG*fCov
											b = b*(1.0-fCov) + inkB*fCov
										}
									}
								}
							}
						}
						// Where Yellow-Gold Beam A and Cobalt-Cerulean Beam B intersect near (0.50, 0.50),
						// synthesize a radiant, jewel-like Viridian-Emerald crossing diamond!
						if beamCov0 > 0.01 && beamCov1 > 0.01 {
							diamondCov := beamCov0 * beamCov1
							diamondRim := math.Max(beamRim0, beamRim1)
							emAlpha := common.Clamp01(diamondCov * (0.76 + 0.22*diamondRim) * paperTooth)
							emR := tealR * (1.0 - 0.12*diamondRim)
							emG := (0.82*tealG + 0.18*goldG) * (1.0 - 0.10*diamondRim)
							emB := (0.86*tealB + 0.14*cerB) * (1.0 - 0.12*diamondRim)
							r = r*(1.0-emAlpha) + emR*emAlpha
							g = g*(1.0-emAlpha) + emG*emAlpha
							b = b*(1.0-emAlpha) + emB*emAlpha
						}

						// ---------------------------------------------------------
						// LAYER B: PLANETARY WATERCOLOR AURAS / CORONAS (UNDERGLAZE)
						// ---------------------------------------------------------
						for i := range orbs {
							ob := &orbs[i]
							if !ob.hasHalo || sx < ob.minX || sx > ob.maxX || sy < ob.minY || sy > ob.maxY {
								continue
							}
							hd := math.Hypot(sx-ob.cx, sy-ob.cy) + wobbleA
							if hd < ob.haloRad {
								u := hd / ob.haloRad
								auraMask := common.Smoothstep(1.0, 0.18, u)
								hr, hg, hb := ob.haloR, ob.haloG, ob.haloB
								// Hero planet (#0) gets a rich dual carmine-rose & golden-ochre corona
								if i == 0 {
									ringWave := 0.5 + 0.5*math.Cos(u*16.0-phi)
									hr = goldR*(1.0-0.68*ringWave) + carmR*(0.68*ringWave)
									hg = goldG*(1.0-0.68*ringWave) + carmG*(0.68*ringWave)
									hb = goldB*(1.0-0.68*ringWave) + carmB*(0.68*ringWave)
								}
								auraRim := math.Exp(-math.Pow((hd-ob.haloRad*0.85)/0.011, 2.0))
								alpha := common.Clamp01((0.38*auraMask + 0.22*auraRim) * paperTooth)
								r, g, b = kcicApplyGouacheGlaze(r, g, b, hr, hg, hb, alpha, 0.55)
							}
						}

						// ---------------------------------------------------------
						// LAYER C: 25 RYB-GLAZED PLANETARY WATERCOLOR ORBS
						// (High-chroma gouache over beams + pure RYB lens intersections where orbs overlap!)
						// ---------------------------------------------------------
						inDarkCarbonOrb := false
						var prevOrbR, prevOrbG, prevOrbB, prevOrbCov float64

						for i := range orbs {
							ob := &orbs[i]
							if sx < ob.minX || sx > ob.maxX || sy < ob.minY || sy > ob.maxY {
								continue
							}
							dx := sx - ob.cx
							dy := sy - ob.cy
							distRaw := math.Hypot(dx, dy)
							wob := wobbleA*0.85 + wobbleB*math.Sin(ob.noisePhase)
							if ob.kind == 2 {
								wob *= 0.25
							}
							dist := distRaw + wob

							switch ob.kind {
							case 0: // Translucent RYB-glazed gouache planet
								d := dist - ob.radius
								if d < aa {
									cov := common.Smoothstep(aa, -aa, d)
									rimDist := d + 0.0030
									wetRim := math.Exp(-(rimDist * rimDist) / 0.000010)
									washVar := 0.94 + 0.10*nLow
									effAlpha := cov * common.Clamp01((ob.opacity*washVar+ob.rimBoost*wetRim)*paperTooth)
									rimDark := 1.0 - 0.15*wetRim
									curR, curG, curB := ob.r*rimDark, ob.g*rimDark, ob.b*rimDark

									// High-chroma gouache over paper/beams so primary colors stay jewel-pure
									r, g, b = kcicApplyGouacheGlaze(r, g, b, curR, curG, curB, effAlpha, 0.14)

									// Where this orb overlaps a previous planetary orb, synthesize a pure RYB lens!
									if prevOrbCov > 0.01 {
										lensW := common.Clamp01(cov * prevOrbCov * 0.96)
										lr, lg, lb := kcicApplyGouacheGlaze(prevOrbR, prevOrbG, prevOrbB, curR, curG, curB, 1.0, 0.96)
										r = r*(1.0-lensW) + lr*lensW
										g = g*(1.0-lensW) + lg*lensW
										b = b*(1.0-lensW) + lb*lensW
									}
									prevOrbR, prevOrbG, prevOrbB = curR, curG, curB
									prevOrbCov = math.Max(prevOrbCov, cov)

									if ob.inkBorder > 0 {
										dBorder := math.Abs(d) - ob.inkBorder
										if dBorder < aa {
											bCov := common.Smoothstep(aa, -aa, dBorder) * 0.68
											r = r*(1.0-bCov) + inkR*bCov
											g = g*(1.0-bCov) + inkG*bCov
											b = b*(1.0-bCov) + inkB*bCov
										}
									}
								}

							case 1: // Nested concentric target ring + inner contrasting core
								dOuter := dist - ob.radius
								if dOuter < aa {
									if ob.hasInnerCore && dist < ob.innerR+aa {
										// Inner contrasting core disc
										covIn := common.Smoothstep(aa, -aa, dist-ob.innerR)
										r, g, b = kcicApplyGouacheGlaze(r, g, b, ob.innerColR, ob.innerColG, ob.innerColB, covIn*0.94, 0.22)
									}
									// Outer annulus ring
									midR := 0.5 * (ob.radius + ob.innerR)
									halfT := 0.5 * (ob.radius - ob.innerR)
									dRing := math.Abs(dist-midR) - halfT
									if dRing < aa {
										covR := common.Smoothstep(aa, -aa, dRing)
										rimDist := dOuter + 0.0025
										wetRim := math.Exp(-(rimDist * rimDist) / 0.000009)
										effAlpha := covR * common.Clamp01((ob.opacity+ob.rimBoost*wetRim)*paperTooth)
										r, g, b = kcicApplyGouacheGlaze(r, g, b, ob.r, ob.g, ob.b, effAlpha, 0.24)
									}
									if ob.inkBorder > 0 {
										dB := math.Min(math.Abs(dOuter), math.Abs(dist-ob.innerR)) - ob.inkBorder
										if dB < aa {
											bCov := common.Smoothstep(aa, -aa, dB) * 0.72
											r = r*(1.0-bCov) + inkR*bCov
											g = g*(1.0-bCov) + inkG*bCov
											b = b*(1.0-bCov) + inkB*bCov
										}
									}
								}

							case 2: // Crisp hollow ruling-pen India-ink circle
								midR := 0.5 * (ob.radius + ob.innerR)
								halfT := 0.5 * (ob.radius - ob.innerR)
								dRing := math.Abs(distRaw+wob*0.25-midR) - halfT
								if dRing < aa {
									cov := common.Smoothstep(aa, -aa, dRing) * ob.opacity
									r = r*(1.0-cov) + ob.r*cov
									g = g*(1.0-cov) + ob.g*cov
									b = b*(1.0-cov) + ob.b*cov
								}

							case 3: // Velvety midnight-carbon / indigo planet (supports chord counter-change!)
								// Hero Planet (#0) gets outer Royal Ultramarine Cobalt & Vivid Carmine-Magenta corona rings!
								if i == 0 {
									ultRad := ob.radius * 1.26
									if dist < ultRad+aa {
										dUlt := dist - ultRad
										uCov := common.Smoothstep(aa, -aa, dUlt)
										uRim := math.Exp(-math.Pow(dUlt+0.0035, 2.0) / 0.000014)
										uAlpha := uCov * common.Clamp01((0.86+0.18*uRim)*paperTooth)
										r = r*(1.0-uAlpha*0.88) + (cobR*(1.0-0.14*uRim))*uAlpha*0.88
										g = g*(1.0-uAlpha*0.88) + (cobG*(1.0-0.14*uRim))*uAlpha*0.88
										b = b*(1.0-uAlpha*0.88) + (cobB*(1.0-0.14*uRim))*uAlpha*0.88
									}
									carmRad := ob.radius * 1.10
									if dist < carmRad+aa {
										dCarm := dist - carmRad
										cCov := common.Smoothstep(aa, -aa, dCarm) * 0.90
										r = r*(1.0-cCov) + carmR*cCov
										g = g*(1.0-cCov) + carmG*cCov
										b = b*(1.0-cCov) + carmB*cCov
									}
								}

								d := dist - ob.radius
								if distRaw < ob.radius*0.97 {
									inDarkCarbonOrb = true
								}
								if d < aa {
									cov := common.Smoothstep(aa, -aa, d)
									coreU := common.Clamp01(dist / ob.radius)
									cr := ob.r*(1.0-coreU*0.70) + inkR*(coreU*0.70)
									cg := ob.g*(1.0-coreU*0.70) + inkG*(coreU*0.70)
									cb := ob.b*(1.0-coreU*0.70) + inkB*(coreU*0.70)
									r = r*(1.0-cov*ob.opacity) + cr*cov*ob.opacity
									g = g*(1.0-cov*ob.opacity) + cg*cov*ob.opacity
									b = b*(1.0-cov*ob.opacity) + cb*cov*ob.opacity

									// Eccentric inner iris + pupil inside Hero Planet (#0) or Dark Planet (#6)
									if ob.hasInnerCore {
										offX := -0.18 * ob.radius * math.Cos(phi*0.5+ob.noisePhase)
										offY := -0.15 * ob.radius * math.Sin(phi*0.5+ob.noisePhase)
										id := math.Hypot(dx-offX, dy-offY) + wobbleB*0.6
										if id < ob.innerR+aa {
											iCov := common.Smoothstep(aa, -aa, id-ob.innerR) * 0.94
											r = r*(1.0-iCov) + ob.innerColR*iCov
											g = g*(1.0-iCov) + ob.innerColG*iCov
											b = b*(1.0-iCov) + ob.innerColB*iCov
										}
										// Luminous golden-cream pupil + tiny emerald moon + cream crescent inside Hero Planet (#0)
										if i == 0 {
											pupilR := ob.innerR * 0.50
											if id < pupilR+aa {
												pCov := common.Smoothstep(aa, -aa, id-pupilR) * 0.96
												r = r*(1.0-pCov) + goldR*pCov
												g = g*(1.0-pCov) + goldG*pCov
												b = b*(1.0-pCov) + goldB*pCov
											}
											moonX := 0.42 * ob.radius * math.Cos(phi*0.5-0.8)
											moonY := 0.38 * ob.radius * math.Sin(phi*0.5-0.8)
											md := math.Hypot(dx-moonX, dy-moonY) - ob.radius*0.16
											if md < aa {
												mCov := common.Smoothstep(aa, -aa, md) * 0.92
												r = r*(1.0-mCov) + tealR*mCov
												g = g*(1.0-mCov) + tealG*mCov
												b = b*(1.0-mCov) + tealB*mCov
											}
											crescD := math.Abs(dist-ob.radius*0.78) - 0.0020
											if crescD < aa && (dx*0.7-dy*0.7) > 0 {
												hCov := common.Smoothstep(aa, -aa, crescD) * 0.88
												r = r*(1.0-hCov) + basePaperR*hCov
												g = g*(1.0-hCov) + basePaperG*hCov
												b = b*(1.0-hCov) + basePaperB*hCov
											}
										}
									}
								}

							case 4: // Crescent-eclipsed dual-tone orb
								dOuter := dist - ob.radius
								if dOuter < aa {
									cov := common.Smoothstep(aa, -aa, dOuter) * ob.opacity
									dCut := math.Hypot(dx-ob.crescOffX, dy-ob.crescOffY) + wob*0.5 - ob.crescRad
									// Base warm gold body + vermilion crescent complement
									r, g, b = kcicApplyGouacheGlaze(r, g, b, ob.r, ob.g, ob.b, cov, 0.22)
									if dCut < aa {
										cutCov := cov * common.Smoothstep(aa, -aa, dCut) * 0.90
										r, g, b = kcicApplyGouacheGlaze(r, g, b, ob.innerColR, ob.innerColG, ob.innerColB, cutCov, 0.24)
									}
									dB := math.Min(math.Abs(dOuter), math.Max(dOuter, math.Abs(dCut))) - ob.inkBorder
									if dB < aa {
										bCov := common.Smoothstep(aa, -aa, dB) * 0.72
										r = r*(1.0-bCov) + inkR*bCov
										g = g*(1.0-bCov) + inkG*bCov
										b = b*(1.0-bCov) + inkB*bCov
									}
								}
							}
						}

						// ---------------------------------------------------------
						// LAYER D: MONUMENTAL HEAVY INDIA-INK MASTER RING
						// ---------------------------------------------------------
						mdx := sx - masterCX
						mdy := sy - masterCY
						mRad := math.Hypot(mdx, mdy)
						mAng := math.Atan2(mdy, mdx)
						// Subtle hand-brushed Weimar calligraphy thickness modulation + organic edge wobble
						thickMod := 1.0 + 0.08*math.Sin(2.0*mAng+0.6) + 0.04*math.Cos(3.0*mAng-phi)
						dMaster := math.Abs(mRad+wobbleA*0.42+wobbleB*0.30-masterMidR) - masterHalfT*thickMod
						if dMaster < aa {
							mCov := common.Smoothstep(aa, -aa, dMaster) * 0.97
							// Subtle warm carbon-bronze sheen inside the heavy India-ink band
							edgeHighlight := math.Exp(-math.Pow(dMaster+0.0020, 2.0) / 0.000004)
							mr := inkR * (1.0 - 0.12*edgeHighlight)
							mg := inkG * (1.0 - 0.12*edgeHighlight)
							mb := inkB * (1.0 - 0.08*edgeHighlight)
							r = r*(1.0-mCov) + mr*mCov
							g = g*(1.0-mCov) + mg*mCov
							b = b*(1.0-mCov) + mb*mCov
						}

						// ---------------------------------------------------------
						// LAYER E: GRADUATED COMPASS ARCS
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
								dAng := math.Abs(kcicWrapAngleDiff(ang, ca.angCenter)) - ca.angHalf
								if dAng < 0.02 {
									taper := common.Clamp01(-dAng / 0.25)
									dArc := math.Abs(rad-ca.radius) - ca.thick*(0.35+0.65*taper)
									if dAng > 0 {
										dArc = math.Hypot(dArc, dAng*ca.radius)
									}
									if ca.hasTicks && dAng < -0.04 {
										tickWave := math.Abs(math.Sin((ang - ca.angCenter) * ca.tickFreq))
										if tickWave > 0.96 && math.Abs(rad-ca.radius) < 0.0052 {
											dArc = math.Min(dArc, math.Abs(rad-ca.radius)-0.0042)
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
						// LAYER F: PRECISION RULING-PEN INDIA-INK STRUCTURAL CHORDS
						// (Counter-changing to cream-gold where slicing dark carbon discs!)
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
								if ch.invertDark && inDarkCarbonOrb {
									invR := 0.66*basePaperR + 0.34*goldR
									invG := 0.66*basePaperG + 0.34*goldG
									invB := 0.66*basePaperB + 0.34*goldB
									r = r*(1.0-cov*0.94) + invR*cov*0.94
									g = g*(1.0-cov*0.94) + invG*cov*0.94
									b = b*(1.0-cov*0.94) + invB*cov*0.94
								} else {
									r = r*(1.0-cov) + ch.r*cov
									g = g*(1.0-cov) + ch.g*cov
									b = b*(1.0-cov) + ch.b*cov
								}
							}
						}

						// ---------------------------------------------------------
						// LAYER G: HAIRLINE ARCHIVAL GALLERY FRAMING RULE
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

// kcicApplyGouacheGlaze blends a translucent gouache layer over an existing canvas color (bgR, bgG, bgB)
// using Spectral Kubelka-Munk / RYB subtractive pigment physics:
//   - Yellow-Gold + Cobalt/Cerulean -> vibrant Viridian-Emerald
//   - Carmine/Vermilion + Cobalt/Cerulean -> rich Royal Plum-Violet
//   - Gold + Vermilion/Carmine -> fiery Tangerine-Scarlet
func kcicApplyGouacheGlaze(bgR, bgG, bgB, pigR, pigG, pigB, alpha, subMix float64) (float64, float64, float64) {
	bgBlueExcess := common.Clamp01((bgB*1.12 - bgR) * 2.8)
	bgYellowExcess := common.Clamp01((math.Min(bgR, bgG*1.32) - bgB*1.28) * 2.6)
	bgRedExcess := common.Clamp01((bgR - bgG*1.38) * 2.0)

	pigBlueExcess := common.Clamp01((pigB - pigR) * 2.4)
	pigYellowExcess := common.Clamp01((math.Min(pigR, pigG*1.45) - pigB) * 2.0)
	pigRedExcess := common.Clamp01((pigR - pigG*1.4) * 1.8)

	emeraldMix := common.Clamp01((bgBlueExcess*pigYellowExcess + bgYellowExcess*pigBlueExcess) * 1.25)
	violetMix := common.Clamp01(bgBlueExcess*pigRedExcess + bgRedExcess*pigBlueExcess)
	amberMix := common.Clamp01(bgYellowExcess*pigRedExcess + bgRedExcess*pigYellowExcess)

	trR := common.Clamp01(0.10 + 0.90*pigR)
	trG := common.Clamp01(0.12 + 0.90*pigG)
	trB := common.Clamp01(0.10 + 0.90*pigB)

	multR := bgR * trR
	multG := bgG * trG
	multB := bgB * trB

	targetR := subMix*multR + (1.0-subMix)*pigR
	targetG := subMix*multG + (1.0-subMix)*pigG
	targetB := subMix*multB + (1.0-subMix)*pigB

	if emeraldMix > 0.01 {
		// Luminous Bauhaus Viridian-Emerald (#12A46C in linear RGB)
		emW := common.Clamp01(emeraldMix * subMix * 0.92)
		targetR = targetR*(1.0-emW) + 0.016*emW
		targetG = targetG*(1.0-emW) + 0.415*emW
		targetB = targetB*(1.0-emW) + 0.165*emW
	}
	if violetMix > 0.01 {
		// Rich Royal Plum-Violet (#622098 in linear RGB)
		viW := common.Clamp01(violetMix * subMix * 0.90)
		targetR = targetR*(1.0-viW) + 0.145*viW
		targetG = targetG*(1.0-viW) + 0.018*viW
		targetB = targetB*(1.0-viW) + 0.320*viW
	}
	if amberMix > 0.01 {
		// Fiery Tangerine-Scarlet (#F45818 in linear RGB)
		amW := common.Clamp01(amberMix * subMix * 0.88)
		targetR = targetR*(1.0-amW) + 0.885*amW
		targetG = targetG*(1.0-amW) + 0.125*amW
		targetB = targetB*(1.0-amW) + 0.014*amW
	}

	outR := bgR*(1.0-alpha) + targetR*alpha
	outG := bgG*(1.0-alpha) + targetG*alpha
	outB := bgB*(1.0-alpha) + targetB*alpha
	return outR, outG, outB
}

func kcicWrapAngleDiff(a, b float64) float64 {
	d := math.Mod(a-b+math.Pi, 2.0*math.Pi)
	if d < 0 {
		d += 2.0 * math.Pi
	}
	return d - math.Pi
}
