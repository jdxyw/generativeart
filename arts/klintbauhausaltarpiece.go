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

type klintBauhausAltarpiece struct {
	tiers int
	rings int
	grain float64
}

// NewKlintBauhausAltarpiece returns a KlintBauhausAltarpiece generator that synthesizes
// a sacred geometric Bauhaus gouache, watercolor & India-ink altarpiece fusing Hilma af Klint's
// "Altarpieces" (1915) & "The Swan" (1915) with Wassily Kandinsky's "Transverse Line" (1923):
// a monumental central golden-vermilion stepped solar pyramid divided by golden-ratio India-ink
// elevation tiers; a crowning dual-hemisphere solar-lunar eclipse medallion (velvety Prussian
// ultramarine-carbon left half with cream-gold orbitals, radiant ochre-gold & rose-vermilion
// right half with compass rays); and a sweeping asymmetric 4-band rainbow quarter-arc bridge
// withRYB subtractive Kubelka-Munk glazing, capillary wet-edge rims, transverse ink chords,
// geometric pennants, and a miniature Bauhaus checkerboard on archival cotton rag paper.
func NewKlintBauhausAltarpiece(tiers int, rings int, grain float64) *klintBauhausAltarpiece {
	if tiers <= 0 {
		tiers = 7
	}
	if rings <= 0 {
		rings = 10
	}
	if grain <= 0 {
		grain = 1.0
	}
	return &klintBauhausAltarpiece{
		tiers: common.ConstrainInt(tiers, 4, 12),
		rings: common.ConstrainInt(rings, 4, 18),
		grain: common.Constrain(grain, 0.2, 2.0),
	}
}

// Generative renders the static KlintBauhausAltarpiece composition.
func (kba *klintBauhausAltarpiece) Generative(c *generativeart.Canva) {
	kba.GenerativeFrame(c, 0, 1, 0.0)
}

type kbaGouacheShape struct {
	kind       int // 0: circle, 1: semicircle, 2: 3-vertex triangle, 3: concentric ring
	cx, cy     float64
	radius     float64
	innerR     float64
	angle      float64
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

type kbaInkChord struct {
	x0, y0, x1, y1 float64
	ux, uy, length float64
	thick0, thick1 float64
	r, g, b        float64
	opacity        float64
	invertDark     bool
	minX, maxX     float64
	minY, maxY     float64
}

type kbaCompassArc struct {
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

type kbaSineRibbon struct {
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

type kbaCheckerGrid struct {
	cx, cy     float64
	cosA, sinA float64
	cols, rows int
	cellSize   float64
	bend       float64
	minX, maxX float64
	minY, maxY float64
}

type kbaSatellite struct {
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

// GenerativeFrame renders frame frameIdx of a seamless 360-degree looping KlintBauhausAltarpiece animation.
func (kba *klintBauhausAltarpiece) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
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
		seed = 19151923
	}
	ne := common.NewNoiseEngine(seed)

	// =========================================================================
	// 1. HILMA AF KLINT x WEIMAR BAUHAUS SACRED GOUACHE PALETTE
	// =========================================================================
	cCarbon := color.RGBA{R: 18, G: 20, B: 28, A: 255}     // #12141C Deep Weimar Carbon Ink
	cCobalt := color.RGBA{R: 20, G: 78, B: 184, A: 255}    // #144EB8 Royal Ultramarine Cobalt
	cTeal := color.RGBA{R: 16, G: 148, B: 122, A: 255}     // #10947A Mineral Viridian Emerald-Teal
	cVermilion := color.RGBA{R: 228, G: 46, B: 32, A: 255} // #E42E20 Bauhaus Cadmium Vermilion-Coral
	cGold := color.RGBA{R: 252, G: 204, B: 26, A: 255}     // #FCCC1A Luminous Altarpiece Solar Gold
	cCarmine := color.RGBA{R: 214, G: 46, B: 104, A: 255}  // #D62E68 Sacred Rose-Carmine
	cViolet := color.RGBA{R: 98, G: 38, B: 154, A: 255}    // #62269A Theosophical Royal Violet
	cAmber := color.RGBA{R: 244, G: 126, B: 28, A: 255}    // #F47E1C Warm Ochre-Tangerine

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
	colAmber := render.LerpOklab(cAmber, colGold, 0.28)
	colPrussian := render.LerpOklab(colCarbon, colCobalt, 0.30)
	colCerulean := render.LerpOklab(colCobalt, colTeal, 0.45)

	inkR, inkG, inkB, _ := render.ColorToLinearRGB(colCarbon)
	cobR, cobG, cobB, _ := render.ColorToLinearRGB(colCobalt)
	tealR, tealG, tealB, _ := render.ColorToLinearRGB(colTeal)
	vermR, vermG, vermB, _ := render.ColorToLinearRGB(colVermilion)
	goldR, goldG, goldB, _ := render.ColorToLinearRGB(colGold)
	carmR, carmG, carmB, _ := render.ColorToLinearRGB(colCarmine)
	vioR, vioG, vioB, _ := render.ColorToLinearRGB(colViolet)
	ambR, ambG, ambB, _ := render.ColorToLinearRGB(colAmber)
	prusR, prusG, prusB, _ := render.ColorToLinearRGB(colPrussian)
	cerR, cerG, cerB, _ := render.ColorToLinearRGB(colCerulean)

	// Warm archival cold-pressed Bauhaus rag paper (#F2ECE0)
	paperRGBA := color.RGBA{R: 242, G: 236, B: 224, A: 255}
	paperR, paperG, paperB, _ := render.ColorToLinearRGB(paperRGBA)

	// =========================================================================
	// 2. CROWNED SOLAR-LUNAR ECLIPSE MEDALLION & STEPPED PYRAMID GEOMETRY
	// =========================================================================
	eclipseBreath := 1.0 + 0.020*math.Sin(phi)
	eclipseCX := 0.500 + 0.0020*math.Sin(phi)
	eclipseCY := 0.255 + 0.0020*math.Cos(phi)
	eclipseCoreR := 0.094 * eclipseBreath
	eclipseCollarR := 0.109 * eclipseBreath
	eclipseOuterR := 0.124 * eclipseBreath
	eclipseAuraR := 0.190 * (1.0 + 0.026*math.Sin(phi-0.4))

	// Monumental Central Stepped Solar Temple Pyramid:
	// Rising along vertical symmetry axis x = 0.50 from base y = 0.860 to exact center of the Eclipse Oculus (y = 0.255)
	pyrApexX := eclipseCX
	pyrApexY := eclipseCY
	pyrBaseY := 0.860
	pyrHalfW := 0.250 // spans x = 0.250 to 0.750 at y = 0.860

	// Precompute tier colors from bottom (tier 0) to top (tier N-1)
	// Ascending Hilma af Klint spectral ladder: Sacred Carmine -> Fiery Vermilion -> Tangerine Amber -> Solar Gold -> Lemon-Gold -> Viridian -> Royal Cobalt
	numTiers := kba.tiers
	tierColors := make([][3]float64, numTiers)
	tierPalette := [7][3]float64{
		{0.78*vermR + 0.22*carmR, 0.78*vermG + 0.22*carmG, 0.78*vermB + 0.22*carmB},
		{vermR, vermG, vermB},
		{ambR, ambG, ambB},
		{goldR, goldG, goldB},
		{0.88*goldR + 0.12*paperR, 0.88*goldG + 0.12*paperG, 0.88*goldB + 0.12*paperB},
		{tealR, tealG, tealB},
		{cobR, cobG, cobB},
	}
	for ti := 0; ti < numTiers; ti++ {
		u := float64(ti) / math.Max(1.0, float64(numTiers-1))
		pos := u * 6.0
		idx0 := common.ConstrainInt(int(math.Floor(pos)), 0, 6)
		idx1 := common.ConstrainInt(idx0+1, 0, 6)
		frac := pos - float64(idx0)
		tierColors[ti] = [3]float64{
			tierPalette[idx0][0]*(1.0-frac) + tierPalette[idx1][0]*frac,
			tierPalette[idx0][1]*(1.0-frac) + tierPalette[idx1][1]*frac,
			tierPalette[idx0][2]*(1.0-frac) + tierPalette[idx1][2]*frac,
		}
	}

	// =========================================================================
	// 3. SWEEPING CURVED BAUHAUS RAINBOW-BANDED QUARTER-ARC BRIDGE
	// =========================================================================
	// Connects lower-left (~0.135, 0.725) sweeping gracefully upward to mid-right (~0.845, 0.420).
	// Circle center at (0.815, 1.327), mid-radius R = 0.908.
	bridgeCX := 0.815 + 0.0025*math.Sin(phi+0.5)
	bridgeCY := 1.327 + 0.0025*math.Cos(phi+0.5)
	bridgeMidR := 0.908
	bridgeBandW := 0.0138 // 4 contiguous bands -> total width 0.0552
	bridgeHalfSpan := 0.435
	bridgeCenterAng := -2.025 // midpoint angle along arc from (0.815, 1.327)
	bridgeOuterR := bridgeMidR + 2.0*bridgeBandW
	bridgeInnerR := bridgeMidR - 2.0*bridgeBandW
	bridgeColors := [4][3]float64{
		{cobR, cobG, cobB},   // Inner/lower band: Royal Ultramarine Cobalt
		{tealR, tealG, tealB}, // Band 2: Mineral Viridian-Teal
		{goldR, goldG, goldB}, // Band 3: Luminous Chrome Gold
		{vermR, vermG, vermB}, // Outer/upper band: Bauhaus Cadmium Vermilion
	}

	// Helper to place geometric pennants & semicircles tangent to the curved Rainbow Bridge
	bridgePoint := func(ang, rad float64) (float64, float64) {
		rEff := rad - 0.0006*math.Sin(ang*10.0-phi)
		return bridgeCX + rEff*math.Cos(ang), bridgeCY + rEff*math.Sin(ang)
	}
	makeBridgePennant := func(angCenter, angSpan, height, r, g, b, ph float64) kbaGouacheShape {
		ax, ay := bridgePoint(angCenter-angSpan*0.5, bridgeOuterR)
		bx, by := bridgePoint(angCenter+angSpan*0.5, bridgeOuterR)
		tx, ty := bridgePoint(angCenter-angSpan*0.10, bridgeOuterR+height)
		minX := math.Min(ax, math.Min(bx, tx)) - 0.012
		maxX := math.Max(ax, math.Max(bx, tx)) + 0.012
		minY := math.Min(ay, math.Min(by, ty)) - 0.012
		maxY := math.Max(ay, math.Max(by, ty)) + 0.012
		return kbaGouacheShape{
			kind: 2,
			ax: ax, ay: ay, bx: bx, by: by, tx: tx, ty: ty,
			cx: (ax + bx + tx) / 3.0, cy: (ay + by + ty) / 3.0,
			r: r, g: g, b: b,
			opacity: 0.86, rimBoost: 0.28, subMix: 0.78, inkBorder: 0.0008,
			noisePhase: ph,
			minX: minX, maxX: maxX, minY: minY, maxY: maxY,
		}
	}

	// =========================================================================
	// 4. INTERLOCKING PRISM TRIANGLES, PENNANTS & PLANETARY GOUACHE ORBS
	// =========================================================================
	makeTri := func(ax, ay, bx, by, tx, ty, r, g, b, op, rim, sub, inkB, ph float64) kbaGouacheShape {
		dX := 0.0025 * math.Sin(phi+ph)
		dY := 0.0025 * math.Cos(phi+ph*1.2)
		ax, ay = ax+dX*0.5, ay+dY*0.5
		bx, by = bx+dX*0.5, by+dY*0.5
		tx, ty = tx+dX, ty+dY
		minX := math.Min(ax, math.Min(bx, tx)) - 0.012
		maxX := math.Max(ax, math.Max(bx, tx)) + 0.012
		minY := math.Min(ay, math.Min(by, ty)) - 0.012
		maxY := math.Max(ay, math.Max(by, ty)) + 0.012
		return kbaGouacheShape{
			kind: 2,
			ax: ax, ay: ay, bx: bx, by: by, tx: tx, ty: ty,
			cx: (ax + bx + tx) / 3.0, cy: (ay + by + ty) / 3.0,
			r: r, g: g, b: b,
			opacity: op, rimBoost: rim, subMix: sub, inkBorder: inkB,
			noisePhase: ph,
			minX: minX, maxX: maxX, minY: minY, maxY: maxY,
		}
	}

	makeDisc := func(kind int, cx, cy, rad, inR, ang, r, g, b, op, rim, sub, inkB, ph float64) kbaGouacheShape {
		dX := 0.0030 * math.Sin(phi+ph)
		dY := 0.0030 * math.Cos(phi+ph*1.3)
		sc := 1.0 + 0.018*math.Sin(phi+ph)
		cx += dX
		cy += dY
		rad *= sc
		inR *= sc
		ang += 0.018 * math.Sin(phi+ph)
		pad := rad + 0.012
		return kbaGouacheShape{
			kind: kind, cx: cx, cy: cy, radius: rad, innerR: inR, angle: ang,
			r: r, g: g, b: b,
			opacity: op, rimBoost: rim, subMix: sub, inkBorder: inkB,
			noisePhase: ph,
			minX: cx - pad, maxX: cx + pad, minY: cy - pad, maxY: cy + pad,
		}
	}

	// Tangent semicircles anchoring the lower-left (doming outward-downward from inner rim) and upper-right (doming outward-upward from outer rim) of the Rainbow Bridge
	semiLeftX, semiLeftY := bridgePoint(bridgeCenterAng-bridgeHalfSpan+0.055, bridgeInnerR)
	semiLeftAng := (bridgeCenterAng - bridgeHalfSpan + 0.055) + 0.5*math.Pi
	semiRightX, semiRightY := bridgePoint(bridgeCenterAng+bridgeHalfSpan-0.055, bridgeOuterR)
	semiRightAng := (bridgeCenterAng + bridgeHalfSpan - 0.055) - 0.5*math.Pi

	shapes := []kbaGouacheShape{
		// 0: Inner Sacred Golden Spire Triangle rising along the center of the Pyramid (x=0.39..0.61 -> apex)
		makeTri(0.395, 0.860, 0.605, 0.860, pyrApexX, pyrApexY, goldR, goldG, goldB, 0.62, 0.28, 0.72, 0.0010, 0.3),

		// 1: Left-Flank Translucent Royal Cobalt Counter-Prism overlapping the Golden Pyramid -> Jewel Viridian-Emerald!
		makeTri(0.205, 0.860, 0.455, 0.860, 0.365, 0.435, cobR, cobG, cobB, 0.54, 0.28, 0.84, 0.0009, 1.1),

		// 2: Right-Flank Translucent Sacred Carmine-Rose Counter-Prism overlapping the Golden Pyramid -> Fiery Tangerine-Scarlet!
		makeTri(0.545, 0.860, 0.795, 0.860, 0.635, 0.460, carmR, carmG, carmB, 0.54, 0.28, 0.78, 0.0009, 1.9),

		// 3: Left Planetary Orb — Luminous Cadmium-Gold Disc poised above the Rainbow Bridge
		makeDisc(0, 0.228, 0.490, 0.056, 0.0, 0.0, goldR, goldG, goldB, 0.84, 0.28, 0.78, 0.0008, 2.4),

		// 4: Left Intersecting Royal Cobalt Disc overlapping #3 -> Viridian-Emerald lens!
		makeDisc(0, 0.268, 0.458, 0.046, 0.0, 0.0, cobR, cobG, cobB, 0.82, 0.30, 0.84, 0.0008, 3.0),

		// 5: Right Planetary Counterweight — Carmine-Rose Disc below the Rainbow Bridge
		makeDisc(0, 0.760, 0.635, 0.058, 0.0, 0.0, carmR, carmG, carmB, 0.80, 0.28, 0.78, 0.0008, 3.6),

		// 6: Right Intersecting Ultramarine Semicircle overlapping #5 -> Royal Plum lens!
		makeDisc(1, 0.724, 0.605, 0.050, 0.0, 0.55, cobR, cobG, cobB, 0.82, 0.30, 0.82, 0.0008, 4.2),

		// 7: Upper-Right Viridian-Teal Concentric Target Ring flanking the Eclipse Medallion
		makeDisc(3, 0.770, 0.265, 0.044, 0.022, 0.0, tealR, tealG, tealB, 0.85, 0.28, 0.76, 0.0008, 4.8),

		// 8: Upper-Left Royal Violet Concentric Target Ring flanking the Eclipse Medallion
		makeDisc(3, 0.230, 0.265, 0.044, 0.022, 0.0, vioR, vioG, vioB, 0.85, 0.28, 0.76, 0.0008, 5.4),

		// 9..11: 3 Precision Tangent Geometric Pennant Triangles (Kandinsky "Transverse Line" sails) locked onto the Rainbow Bridge!
		makeBridgePennant(-2.295, 0.068, 0.068, vermR, vermG, vermB, 0.8),
		makeBridgePennant(-2.065, 0.066, 0.066, cobR, cobG, cobB, 1.6),
		makeBridgePennant(-1.835, 0.064, 0.064, tealR, tealG, tealB, 2.5),

		// 12: Lower-Left Warm Amber Semicircle locked tangent to the inner rim of the Rainbow Bridge
		{
			kind: 1, cx: semiLeftX, cy: semiLeftY, radius: 0.042, angle: semiLeftAng,
			r: ambR, g: ambG, b: ambB, opacity: 0.85, rimBoost: 0.28, subMix: 0.76, inkBorder: 0.0008,
			noisePhase: 3.3,
			minX: semiLeftX - 0.054, maxX: semiLeftX + 0.054, minY: semiLeftY - 0.054, maxY: semiLeftY + 0.054,
		},

		// 13: Mid-Right Luminous Gold Semicircle locked tangent to the outer rim of the Rainbow Bridge
		{
			kind: 1, cx: semiRightX, cy: semiRightY, radius: 0.044, angle: semiRightAng,
			r: goldR, g: goldG, b: goldB, opacity: 0.86, rimBoost: 0.28, subMix: 0.76, inkBorder: 0.0008,
			noisePhase: 4.1,
			minX: semiRightX - 0.056, maxX: semiRightX + 0.056, minY: semiRightY - 0.056, maxY: semiRightY + 0.056,
		},

		// 14: Piercing Royal Violet Acute Needle Shard shooting from lower-left toward the Solar-Lunar Medallion
		makeTri(0.305, 0.760, 0.326, 0.748, 0.452, 0.340, vioR, vioG, vioB, 0.84, 0.26, 0.74, 0.0008, 4.9),
	}

	// =========================================================================
	// 5. WEIMAR INDIA-INK RULING-PEN CHORDS, ALTAR PLINTH & STAFF BUNDLES
	// =========================================================================
	// Compute exact radial end-cap chords for the curved Rainbow Bridge
	bAngStart := bridgeCenterAng - bridgeHalfSpan
	bAngEnd := bridgeCenterAng + bridgeHalfSpan
	cap0X0, cap0Y0 := bridgePoint(bAngStart, bridgeInnerR-0.024)
	cap0X1, cap0Y1 := bridgePoint(bAngStart, bridgeOuterR+0.024)
	cap1X0, cap1Y0 := bridgePoint(bAngEnd, bridgeInnerR-0.024)
	cap1X1, cap1Y1 := bridgePoint(bAngEnd, bridgeOuterR+0.024)

	rawChords := [][7]float64{
		// 0: Sacred Vertical Axis Mundi / Meridian Spine through Pyramid & Dual Eclipse (inverts inside dark hemisphere!)
		{0.500, 0.088, 0.500, 0.898, 0.0024, 0.0014, 1},
		// 1: Primary Monumental Altar Base Plinth Line (horizontally anchoring the temple)
		{0.155, 0.860, 0.845, 0.860, 0.0035, 0.0035, 0},
		// 2: Secondary Stepped Sub-Plinth Baseline
		{0.210, 0.878, 0.790, 0.878, 0.0018, 0.0018, 0},
		// 3: Lower-most Sanctuary Foundation Rule
		{0.280, 0.895, 0.720, 0.895, 0.0012, 0.0012, 0},
		// 4: Kandinsky's Bold Transverse Diagonal Spine (slicing lower-left to upper-right across the bridge & pyramid!)
		{0.105, 0.692, 0.890, 0.362, 0.0036, 0.0015, 0},
		// 5: Secondary Transverse Counter-Chord through the Eclipse Medallion (inverts inside dark core!)
		{0.275, 0.150, 0.725, 0.360, 0.0026, 0.0012, 1},
		// 6: Symmetrical Ascending Left Pyramid Edge Extension (converging to the Solar-Lunar Oculus!)
		{0.234, 0.898, pyrApexX, pyrApexY, 0.0025, 0.0012, 0},
		// 7: Symmetrical Ascending Right Pyramid Edge Extension (converging to the Solar-Lunar Oculus!)
		{0.766, 0.898, pyrApexX, pyrApexY, 0.0025, 0.0012, 0},
		// 8: Horizontal Eclipse Equinox Diameter Axis
		{0.295, eclipseCY, 0.705, eclipseCY, 0.0020, 0.0020, 1},
		// 9..12: Upper-Left Musical Staff Bundle (4 parallel Bauhaus acoustic lines)
		{0.115, 0.382, 0.340, 0.318, 0.0011, 0.0011, 0},
		{0.115, 0.394, 0.340, 0.330, 0.0011, 0.0011, 0},
		{0.115, 0.406, 0.340, 0.342, 0.0011, 0.0011, 0},
		{0.115, 0.418, 0.340, 0.354, 0.0011, 0.0011, 0},
		// 13..16: Lower-Right Musical Staff Bundle (4 parallel Bauhaus acoustic lines)
		{0.640, 0.745, 0.875, 0.655, 0.0011, 0.0011, 0},
		{0.640, 0.757, 0.875, 0.667, 0.0011, 0.0011, 0},
		{0.640, 0.769, 0.875, 0.679, 0.0011, 0.0011, 0},
		{0.640, 0.781, 0.875, 0.691, 0.0011, 0.0011, 0},
		// 17..18: Exact Radial End-Cap Chords terminating the Rainbow Bridge!
		{cap0X0, cap0Y0, cap0X1, cap0Y1, 0.0022, 0.0014, 0},
		{cap1X0, cap1Y0, cap1X1, cap1Y1, 0.0022, 0.0014, 0},
	}

	chords := make([]kbaInkChord, 0, len(rawChords)+numTiers*3)
	for i := range rawChords {
		rc := rawChords[i]
		sway := 0.0016 * math.Sin(phi+float64(i)*0.7)
		if i <= 3 || i == 6 || i == 7 || i == 8 || i >= 17 {
			sway = 0 // keep architectural altar plinth, pyramid slopes, and radial bridge caps locked
		}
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
		chords = append(chords, kbaInkChord{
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

	// Add Stepped Horizontal Temple Elevation Lines across the Pyramid + Architectural Bauhaus Serif End-Ticks!
	for ti := 1; ti < numTiers; ti++ {
		frac := float64(ti) / float64(numTiers)
		yTier := pyrBaseY - (pyrBaseY-pyrApexY)*math.Pow(frac, 0.92)
		if yTier < eclipseCY+eclipseOuterR*0.85 {
			continue // do not clutter inside the Solar-Lunar Medallion
		}
		uFromApex := (yTier - pyrApexY) / (pyrBaseY - pyrApexY)
		halfSpan := pyrHalfW*uFromApex + 0.015 // stepped temple terrace overhang
		x0 := pyrApexX - halfSpan
		x1 := pyrApexX + halfSpan
		thick := 0.0015
		pad := thick + 0.004
		chords = append(chords, kbaInkChord{
			x0: x0, y0: yTier, x1: x1, y1: yTier,
			ux: 1.0, uy: 0.0, length: x1 - x0,
			thick0: thick, thick1: thick,
			r: inkR, g: inkG, b: inkB,
			opacity: 0.90,
			minX:    x0 - pad, maxX: x1 + pad,
			minY:    yTier - pad, maxY: yTier + pad,
		})
		// Vertical stepped terrace riser ticks at x0 and x1
		riserH := 0.0065
		for _, tx := range [2]float64{x0, x1} {
			chords = append(chords, kbaInkChord{
				x0: tx, y0: yTier - riserH, x1: tx, y1: yTier + riserH,
				ux: 0.0, uy: 1.0, length: 2.0 * riserH,
				thick0: 0.0013, thick1: 0.0013,
				r: inkR, g: inkG, b: inkB,
				opacity: 0.88,
				minX:    tx - pad, maxX: tx + pad,
				minY:    yTier - riserH - pad, maxY: yTier + riserH + pad,
			})
		}
	}

	// =========================================================================
	// 6. ASTRONOMICAL ORBIT RINGS & TICK-MARKED MERIDIAN COMPASS ARCS
	// =========================================================================
	baseCompass := []kbaCompassArc{
		// 0: Outer Crown Meridian Scale with Graduated Astronomical Ticks
		{
			cx: eclipseCX, cy: eclipseCY, radius: 0.152,
			angCenter: -0.5*math.Pi + 0.06*math.Sin(phi), angHalf: 1.48,
			thick: 0.0015, r: inkR, g: inkG, b: inkB, opacity: 0.92,
			hasTicks: true, tickFreq: 28.0,
		},
		// 1: Secondary Outer Orbital Arc around the Solar-Lunar Medallion
		{
			cx: eclipseCX, cy: eclipseCY, radius: 0.168,
			angCenter: 0.5*math.Pi - 0.06*math.Cos(phi), angHalf: 1.15,
			thick: 0.0012, r: inkR, g: inkG, b: inkB, opacity: 0.86,
			hasTicks: false,
		},
		// 2: Left Flanking Target Calliper Arc
		{
			cx: 0.230, cy: 0.265, radius: 0.062,
			angCenter: 2.65 + 0.06*math.Sin(phi+1.0), angHalf: 1.25,
			thick: 0.0013, r: inkR, g: inkG, b: inkB, opacity: 0.88,
			hasTicks: true, tickFreq: 16.0,
		},
		// 3: Right Flanking Target Calliper Arc
		{
			cx: 0.770, cy: 0.265, radius: 0.062,
			angCenter: 0.49 - 0.06*math.Sin(phi+1.0), angHalf: 1.25,
			thick: 0.0013, r: inkR, g: inkG, b: inkB, opacity: 0.88,
			hasTicks: true, tickFreq: 16.0,
		},
		// 4: Lower-Left Planetary Orbit Arc
		{
			cx: 0.228, cy: 0.490, radius: 0.078,
			angCenter: 2.35 + 0.05*math.Cos(phi+1.8), angHalf: 1.15,
			thick: 0.0014, r: inkR, g: inkG, b: inkB, opacity: 0.88,
			hasTicks: false,
		},
		// 5: Lower-Right Planetary Orbit Arc with Ticks
		{
			cx: 0.760, cy: 0.635, radius: 0.080,
			angCenter: -0.45 + 0.05*math.Sin(phi+2.2), angHalf: 1.25,
			thick: 0.0014, r: inkR, g: inkG, b: inkB, opacity: 0.88,
			hasTicks: true, tickFreq: 18.0,
		},
	}

	compassArcs := make([]kbaCompassArc, 0, kba.rings)
	for i := 0; i < kba.rings; i++ {
		if i < len(baseCompass) {
			compassArcs = append(compassArcs, baseCompass[i])
		} else {
			extraIdx := i - len(baseCompass)
			rad := 0.136 + 0.011*float64(extraIdx)
			angC := float64(extraIdx)*1.57 + 0.05*math.Sin(phi+float64(extraIdx))
			compassArcs = append(compassArcs, kbaCompassArc{
				cx: eclipseCX, cy: eclipseCY, radius: rad,
				angCenter: angC, angHalf: 0.85,
				thick: 0.0011, r: inkR, g: inkG, b: inkB, opacity: 0.82,
				hasTicks: extraIdx%2 == 0, tickFreq: 20.0,
			})
		}
	}
	for i := range compassArcs {
		pad := compassArcs[i].radius + 0.012
		compassArcs[i].minX = compassArcs[i].cx - pad
		compassArcs[i].maxX = compassArcs[i].cx + pad
		compassArcs[i].minY = compassArcs[i].cy - pad
		compassArcs[i].maxY = compassArcs[i].cy + pad
	}

	// Undulating Acoustic Sine-Ribbon Waves gliding along the transverse bridge
	ribbons := []kbaSineRibbon{
		kbaMakeSineRibbon(0.145, 0.785, 0.545, 0.585, 0.011, 5.0, phi, 0.0018, inkR, inkG, inkB, false),
		kbaMakeSineRibbon(0.545, 0.425, 0.855, 0.295, 0.009, 4.0, -phi+1.1, 0.0016, vermR, vermG, vermB, true),
	}

	// Miniature Tilted Bauhaus Checkerboard Accents (cleanly positioned without overlapping eclipse rings)
	checkers := []kbaCheckerGrid{
		kbaMakeCheckerGrid(0.652, 0.518, -0.42+0.02*math.Sin(phi), 5, 4, 0.0130, 0.14),
		kbaMakeCheckerGrid(0.320, 0.362, 0.28+0.02*math.Cos(phi), 4, 3, 0.0115, -0.12),
	}
	checkerPalette := [4][3]float64{
		{vermR, vermG, vermB},
		{goldR, goldG, goldB},
		{cobR, cobG, cobB},
		{carmR, carmG, carmB},
	}

	// Flanking Planetary Satellites & Sacred Orbs
	satellites := []kbaSatellite{
		{0.500, 0.103, 0.010, false, 0.0, true, goldR, goldG, goldB, vermR, vermG, vermB, 0.95, 0, 0, 0, 0},
		{0.230, 0.265, 0.009, false, 0.0, false, 0, 0, 0, goldR, goldG, goldB, 0.95, 0, 0, 0, 0}, // core of left ring #8
		{0.770, 0.265, 0.009, false, 0.0, false, 0, 0, 0, vermR, vermG, vermB, 0.95, 0, 0, 0, 0}, // core of right ring #7
		{0.145, 0.205, 0.011, false, 0.0, true, goldR, goldG, goldB, cobR, cobG, cobB, 0.92, 0, 0, 0, 0},
		{0.855, 0.205, 0.011, false, 0.0, true, vermR, vermG, vermB, goldR, goldG, goldB, 0.92, 0, 0, 0, 0},
		{0.335, 0.145, 0.013, true, 0.0020, false, 0, 0, 0, inkR, inkG, inkB, 0.90, 0, 0, 0, 0},
		{0.665, 0.145, 0.013, true, 0.0020, false, 0, 0, 0, inkR, inkG, inkB, 0.90, 0, 0, 0, 0},
		{0.140, 0.565, 0.012, true, 0.0019, true, tealR, tealG, tealB, cobR, cobG, cobB, 0.90, 0, 0, 0, 0},
		{0.850, 0.535, 0.011, false, 0.0, true, goldR, goldG, goldB, vermR, vermG, vermB, 0.94, 0, 0, 0, 0},
		{0.180, 0.815, 0.010, false, 0.0, true, tealR, tealG, tealB, cobR, cobG, cobB, 0.92, 0, 0, 0, 0},
		{0.820, 0.815, 0.012, true, 0.0020, false, 0, 0, 0, inkR, inkG, inkB, 0.90, 0, 0, 0, 0},
	}
	for i := range satellites {
		ang := phi + float64(i)*0.78
		satellites[i].cx += 0.0035 * math.Cos(ang)
		satellites[i].cy += 0.0035 * math.Sin(ang)
		pad := satellites[i].radius*2.4 + 0.008
		satellites[i].minX = satellites[i].cx - pad
		satellites[i].maxX = satellites[i].cx + pad
		satellites[i].minY = satellites[i].cy - pad
		satellites[i].maxY = satellites[i].cy + pad
	}

	// =========================================================================
	// 7. PARALLEL 2x2 SUPERSAMPLED ANALYTICAL SDF RENDERING
	// =========================================================================
	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	pxScale := 1.0 / math.Min(fw, fh)
	aa := 0.85 * pxScale
	grainAmt := kba.grain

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

					nLow := ne.Perlin2D(nx*6.5+2.1, ny*6.5+3.7)
					nMed := ne.Perlin2D(nx*26.0+5.3, ny*26.0+8.9)
					nFine := ne.Perlin2D(nx*85.0+17.0, ny*85.0+23.0)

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

					// Subtle atmospheric museum watercolor wash clouds infused into the rag paper
					wSolar := math.Exp(-((nx-0.50)*(nx-0.50)+(ny-0.28)*(ny-0.28))/0.060) * (0.08 + 0.022*nLow)
					wWarm := math.Exp(-((nx-0.50)*(nx-0.50)+(ny-0.68)*(ny-0.68))/0.070) * (0.06 + 0.020*nLow)
					wCool := math.Exp(-((nx-0.28)*(nx-0.28)+(ny-0.54)*(ny-0.54))/0.065) * (0.05 + 0.018*nLow)

					washPaperR := basePaperR*(1.0-wSolar-wWarm-wCool) + carmR*wSolar + goldR*wWarm + cerR*wCool
					washPaperG := basePaperG*(1.0-wSolar-wWarm-wCool) + carmG*wSolar + goldG*wWarm + cerG*wCool
					washPaperB := basePaperB*(1.0-wSolar-wWarm-wCool) + carmB*wSolar + goldB*wWarm + cerB*wCool

					wobbleA := 0.0017 * nLow
					wobbleB := 0.0010 * nMed
					paperTooth := 1.0 + 0.14*grainAmt*(0.6*nMed+0.4*nFine)

					var sumR, sumG, sumB float64

					for sIdx := 0; sIdx < 4; sIdx++ {
						sx := (float64(px) + subOffsets[sIdx][0]) / fw
						sy := (float64(py) + subOffsets[sIdx][1]) / fh

						r, g, b := washPaperR, washPaperG, washPaperB

						// ---------------------------------------------------------
						// LAYER A: MONUMENTAL CENTRAL STEPPED SOLAR PYRAMID
						// ---------------------------------------------------------
						pyrBX0 := pyrApexX - pyrHalfW
						pyrBX1 := pyrApexX + pyrHalfW
						if sx >= pyrBX0-0.02 && sx <= pyrBX1+0.02 && sy >= pyrApexY-0.02 && sy <= pyrBaseY+0.02 {
							dPyr := kbaSdTriangle2D(sx, sy, pyrBX0, pyrBaseY, pyrBX1, pyrBaseY, pyrApexX, pyrApexY) + wobbleA*0.45
							if dPyr < aa {
								cov := common.Smoothstep(aa, -aa, dPyr)
								// Compute normalized elevation u in [0, 1] from base (0) to apex (1)
								uElev := common.Clamp01((pyrBaseY - sy) / (pyrBaseY - pyrApexY))
								uScaled := math.Pow(uElev, 1.0/0.92) * float64(numTiers)
								tIdx := common.ConstrainInt(int(math.Floor(uScaled)), 0, numTiers-1)
								tFrac := uScaled - math.Floor(uScaled)

								// Smooth watercolor wash within each stepped tier + capillary pooling near tier boundaries
								tc := tierColors[tIdx]
								nextIdx := common.ConstrainInt(tIdx+1, 0, numTiers-1)
								tcNext := tierColors[nextIdx]
								blendT := common.Smoothstep(0.65, 1.0, tFrac) * 0.35
								pr := tc[0]*(1.0-blendT) + tcNext[0]*blendT
								pg := tc[1]*(1.0-blendT) + tcNext[1]*blendT
								pb := tc[2]*(1.0-blendT) + tcNext[2]*blendT

								// Bilateral architectural facets: warm sunlit gold boost on right half, deeper coral-amber on left half
								sideShift := common.Clamp01((sx-pyrApexX)*12.0)*0.18 - 0.09
								pr = common.Clamp01(pr + sideShift*goldR)
								pg = common.Clamp01(pg + sideShift*goldG)
								pb = common.Clamp01(pb - sideShift*0.05)

								tierEdgeDist := math.Min(tFrac, 1.0-tFrac)
								tierRim := math.Exp(-(tierEdgeDist * tierEdgeDist) / 0.008)
								outerRim := math.Exp(-math.Pow(dPyr+0.0032, 2.0) / 0.000012)
								wetRim := math.Max(outerRim, 0.65*tierRim)

								// Subtle Hilma af Klint gold-leaf terrace highlight along the upper lip of each tier step
								goldLip := math.Exp(-math.Pow((tFrac-0.05)/0.035, 2.0)) * 0.24
								pr = pr*(1.0-goldLip) + goldR*goldLip
								pg = pg*(1.0-goldLip) + goldG*goldLip
								pb = pb*(1.0-goldLip) + goldB*goldLip

								effAlpha := cov * common.Clamp01((0.76+0.20*wetRim)*paperTooth)
								rimDark := 1.0 - 0.13*wetRim
								r, g, b = kbaApplyGouacheGlaze(r, g, b, pr*rimDark, pg*rimDark, pb*rimDark, effAlpha, 0.74)

								// Crisp India-ink outer pyramid border
								dBorder := math.Abs(dPyr) - 0.0011
								if dBorder < aa {
									bCov := common.Smoothstep(aa, -aa, dBorder) * 0.84
									r = r*(1.0-bCov) + inkR*bCov
									g = g*(1.0-bCov) + inkG*bCov
									b = b*(1.0-bCov) + inkB*bCov
								}
							}
						}

						// ---------------------------------------------------------
						// LAYER B: INTERLOCKING PRISM TRIANGLES, PENNANTS & ORBS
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
							sdf := kbaEvalGouacheSDF(sx, sy, sh) + wob
							if sdf < aa {
								cov := common.Smoothstep(aa, -aa, sdf)
								rimDist := sdf + 0.0030
								wetRim := math.Exp(-(rimDist * rimDist) / 0.000010)
								washVar := 0.94 + 0.10*nLow
								effAlpha := cov * common.Clamp01((sh.opacity*washVar+sh.rimBoost*wetRim)*paperTooth)
								rimDark := 1.0 - 0.14*wetRim
								r, g, b = kbaApplyGouacheGlaze(
									r, g, b,
									sh.r*rimDark, sh.g*rimDark, sh.b*rimDark,
									effAlpha, sh.subMix,
								)
								if sh.inkBorder > 0 {
									dBorder := math.Abs(sdf) - sh.inkBorder
									if dBorder < aa {
										bCov := common.Smoothstep(aa, -aa, dBorder) * 0.68
										r = r*(1.0-bCov) + inkR*bCov
										g = g*(1.0-bCov) + inkG*bCov
										b = b*(1.0-bCov) + inkB*bCov
									}
								}
							}
						}

						// ---------------------------------------------------------
						// LAYER C: CROWNED SPLIT SOLAR-LUNAR BAUHAUS ECLIPSE DISC
						// ---------------------------------------------------------
						edx := sx - eclipseCX
						edy := sy - eclipseCY
						edRaw := math.Hypot(edx, edy)
						inDarkLeftHemisphere := edRaw < eclipseCoreR*0.98 && edx < 0.0

						if math.Abs(edx) < eclipseAuraR && math.Abs(edy) < eclipseAuraR {
							ed := edRaw + wobbleA*0.95

							// 1) Luminous concentric Rose-Carmine & Solar-Gold watercolor corona
							if ed < eclipseAuraR {
								u := ed / eclipseAuraR
								auraMask := common.Smoothstep(1.0, 0.25, u)
								ringWave := 0.5 + 0.5*math.Cos(u*16.0-phi)
								ar := goldR*(1.0-0.65*ringWave) + carmR*(0.65*ringWave)
								ag := goldG*(1.0-0.65*ringWave) + carmG*(0.65*ringWave)
								ab := goldB*(1.0-0.65*ringWave) + carmB*(0.65*ringWave)
								auraRim := math.Exp(-math.Pow((ed-eclipseAuraR*0.84)/0.011, 2.0))
								alpha := common.Clamp01((0.40*auraMask + 0.24*auraRim) * paperTooth)
								r, g, b = kbaApplyGouacheGlaze(r, g, b, ar, ag, ab, alpha, 0.72)
							}

							// 2) Royal Ultramarine Cobalt outer eclipse ring (rich opaque gouache)
							if ed < eclipseOuterR+aa {
								dOut := ed - eclipseOuterR
								cov := common.Smoothstep(aa, -aa, dOut)
								rim := math.Exp(-math.Pow(dOut+0.0035, 2.0) / 0.000014)
								alpha := cov * common.Clamp01((0.93+0.07*rim)*paperTooth)
								r = r*(1.0-alpha) + (cobR*(1.0-0.14*rim))*alpha
								g = g*(1.0-alpha) + (cobG*(1.0-0.14*rim))*alpha
								b = b*(1.0-alpha) + (cobB*(1.0-0.14*rim))*alpha
								dOutRim := math.Abs(edRaw-eclipseOuterR) - 0.0008
								if dOutRim < aa {
									rmCov := common.Smoothstep(aa, -aa, dOutRim) * 0.72
									r = r*(1.0-rmCov) + inkR*rmCov
									g = g*(1.0-rmCov) + inkG*rmCov
									b = b*(1.0-rmCov) + inkB*rmCov
								}
							}

							// 3) Sacred Carmine-Rose inner collar ring
							if ed < eclipseCollarR+aa {
								dCol := ed - eclipseCollarR
								cov := common.Smoothstep(aa, -aa, dCol)
								r = r*(1.0-0.93*cov) + carmR*0.93*cov
								g = g*(1.0-0.93*cov) + carmG*0.93*cov
								b = b*(1.0-0.93*cov) + carmB*0.93*cov
							}

							// 4) Dual-Hemisphere Cosmic Medallion Core (Hilma af Klint "The Swan" & "Altarpiece")
							if ed < eclipseCoreR+aa {
								dCore := ed - eclipseCoreR
								covCore := common.Smoothstep(aa, -aa, dCore)
								coreU := common.Clamp01(ed / eclipseCoreR)

								// Smooth anti-aliased split across the vertical meridian x = eclipseCX
								rightMask := common.Smoothstep(-aa, aa, edx)

								// LEFT HEMISPHERE (Lunar/Nocturnal): Deep Prussian Ultramarine-Carbon + cream-gold orbitals
								lR := prusR*(1.0-coreU*0.68) + inkR*(coreU*0.68)
								lG := prusG*(1.0-coreU*0.68) + inkG*(coreU*0.68)
								lB := prusB*(1.0-coreU*0.68) + inkB*(coreU*0.68)

								// 3 Delicate cream-gold concentric orbital arcs inside Left Hemisphere
								creamGoldR := 0.52*basePaperR + 0.48*goldR
								creamGoldG := 0.52*basePaperG + 0.48*goldG
								creamGoldB := 0.52*basePaperB + 0.48*goldB
								for orbIdx := 1; orbIdx <= 3; orbIdx++ {
									orbR := eclipseCoreR * (0.34 + 0.20*float64(orbIdx))
									dOrb := math.Abs(edRaw-orbR) - 0.0012
									if dOrb < aa {
										oCov := common.Smoothstep(aa, -aa, dOrb) * 0.90
										lR = lR*(1.0-oCov) + creamGoldR*oCov
										lG = lG*(1.0-oCov) + creamGoldG*oCov
										lB = lB*(1.0-oCov) + creamGoldB*oCov
									}
								}

								// Luminous Viridian-Teal & Gold-ringed lunar satellite inside Left Hemisphere
								mAng := 2.42 + 0.12*math.Sin(phi)
								moonX := eclipseCX + eclipseCoreR*0.54*math.Cos(mAng)
								moonY := eclipseCY + eclipseCoreR*0.54*math.Sin(mAng)
								dMoonRaw := math.Hypot(sx-moonX, sy-moonY)
								dMoon := dMoonRaw - eclipseCoreR*0.145
								if dMoon < aa {
									mCov := common.Smoothstep(aa, -aa, dMoon) * 0.95
									lR = lR*(1.0-mCov) + tealR*mCov
									lG = lG*(1.0-mCov) + tealG*mCov
									lB = lB*(1.0-mCov) + tealB*mCov
								}
								dMoonRing := math.Abs(dMoonRaw-eclipseCoreR*0.145) - 0.0009
								if dMoonRing < aa {
									mrCov := common.Smoothstep(aa, -aa, dMoonRing) * 0.88
									lR = lR*(1.0-mrCov) + goldR*mrCov
									lG = lG*(1.0-mrCov) + goldG*mrCov
									lB = lB*(1.0-mrCov) + goldB*mrCov
								}

								// Secondary tiny Golden-Amber nocturnal star inside Left Hemisphere
								sAng := -2.35 - 0.10*math.Cos(phi)
								starX := eclipseCX + eclipseCoreR*0.74*math.Cos(sAng)
								starY := eclipseCY + eclipseCoreR*0.74*math.Sin(sAng)
								dStar := math.Hypot(sx-starX, sy-starY) - eclipseCoreR*0.075
								if dStar < aa {
									sCov := common.Smoothstep(aa, -aa, dStar) * 0.95
									lR = lR*(1.0-sCov) + goldR*sCov
									lG = lG*(1.0-sCov) + goldG*sCov
									lB = lB*(1.0-sCov) + goldB*sCov
								}

								// RIGHT HEMISPHERE (Solar/Diurnal): Radiant Ochre-Gold & Rose-Vermilion Sunburst + compass rays
								ang := math.Atan2(edy, edx)
								fanSector := 0.5 + 0.5*math.Cos(ang*12.0-0.25*math.Sin(phi))
								solarRing := common.Smoothstep(0.56, 0.62, coreU)
								innerSunR := goldR*(1.0-0.28*fanSector) + ambR*(0.28*fanSector)
								innerSunG := goldG*(1.0-0.28*fanSector) + ambG*(0.28*fanSector)
								innerSunB := goldB*(1.0-0.28*fanSector) + ambB*(0.28*fanSector)
								outerSunR := vermR*(1.0-0.25*fanSector) + ambR*(0.25*fanSector)
								outerSunG := vermG*(1.0-0.25*fanSector) + ambG*(0.25*fanSector)
								outerSunB := vermB*(1.0-0.25*fanSector) + ambB*(0.25*fanSector)

								rR := innerSunR*(1.0-0.75*solarRing) + outerSunR*(0.75*solarRing)
								rG := innerSunG*(1.0-0.75*solarRing) + outerSunG*(0.75*solarRing)
								rB := innerSunB*(1.0-0.75*solarRing) + outerSunB*(0.75*solarRing)

								// Crisp radiating solar compass rays in Right Hemisphere
								rayWave := math.Abs(math.Sin(ang*12.0 - 0.25*math.Sin(phi)))
								if rayWave > 0.958 && coreU > 0.30 && coreU < 0.94 {
									rayCov := common.Smoothstep(0.958, 0.996, rayWave) * 0.76
									rR = rR*(1.0-rayCov) + inkR*rayCov
									rG = rG*(1.0-rayCov) + inkG*rayCov
									rB = rB*(1.0-rayCov) + inkB*rayCov
								}

								hemR := lR*(1.0-rightMask) + rR*rightMask
								hemG := lG*(1.0-rightMask) + rG*rightMask
								hemB := lB*(1.0-rightMask) + rB*rightMask

								// Subtle Sacred Golden Chalice glow where the Pyramid Apex ascends into the bottom of the Medallion
								if sy > eclipseCY {
									dPyrInMed := kbaSdTriangle2D(sx, sy, pyrBX0, pyrBaseY, pyrBX1, pyrBaseY, pyrApexX, pyrApexY)
									if dPyrInMed < aa {
										chaliceCov := common.Smoothstep(aa, -aa, dPyrInMed) * 0.26 * (1.0 - rightMask*0.5)
										hemR = hemR*(1.0-chaliceCov) + goldR*chaliceCov
										hemG = hemG*(1.0-chaliceCov) + goldG*chaliceCov
										hemB = hemB*(1.0-chaliceCov) + goldB*chaliceCov
									}
								}

								r = r*(1.0-0.97*covCore) + hemR*0.97*covCore
								g = g*(1.0-0.97*covCore) + hemG*0.97*covCore
								b = b*(1.0-0.97*covCore) + hemB*0.97*covCore

								// Crisp India-ink rim around the dual-hemisphere core
								dCoreRim := math.Abs(edRaw-eclipseCoreR) - 0.0009
								if dCoreRim < aa {
									crCov := common.Smoothstep(aa, -aa, dCoreRim) * 0.82
									r = r*(1.0-crCov) + inkR*crCov
									g = g*(1.0-crCov) + inkG*crCov
									b = b*(1.0-crCov) + inkB*crCov
								}

								// 5) Sacred Central Altar Lotus Oculus at the exact Apex of the Pyramid (eclipseCX, eclipseCY)
								dOculusOut := ed - eclipseCoreR*0.30
								if dOculusOut < aa {
									oCov := common.Smoothstep(aa, -aa, dOculusOut) * 0.95
									r = r*(1.0-oCov) + vermR*oCov
									g = g*(1.0-oCov) + vermG*oCov
									b = b*(1.0-oCov) + vermB*oCov
								}
								dOculusMid := ed - eclipseCoreR*0.21
								if dOculusMid < aa {
									mCov := common.Smoothstep(aa, -aa, dOculusMid) * 0.95
									r = r*(1.0-mCov) + cobR*mCov
									g = g*(1.0-mCov) + cobG*mCov
									b = b*(1.0-mCov) + cobB*mCov
								}
								dOculusIn := ed - eclipseCoreR*0.13
								if dOculusIn < aa {
									iCov := common.Smoothstep(aa, -aa, dOculusIn) * 0.98
									r = r*(1.0-iCov) + goldR*iCov
									g = g*(1.0-iCov) + goldG*iCov
									b = b*(1.0-iCov) + goldB*iCov
								}
								dOculusRim := math.Abs(edRaw-eclipseCoreR*0.30) - 0.0010
								if dOculusRim < aa {
									rmCov := common.Smoothstep(aa, -aa, dOculusRim) * 0.90
									r = r*(1.0-rmCov) + creamGoldR*rmCov
									g = g*(1.0-rmCov) + creamGoldG*rmCov
									b = b*(1.0-rmCov) + creamGoldB*rmCov
								}
							}
						}

						// ---------------------------------------------------------
						// LAYER D: SWEEPING 4-BAND RAINBOW QUARTER-ARC BRIDGE
						// ---------------------------------------------------------
						if sx >= 0.11 && sx <= 0.89 && sy >= 0.36 && sy <= 0.78 {
							bdx := sx - bridgeCX
							bdy := sy - bridgeCY
							bRad := math.Hypot(bdx, bdy)
							bAng := math.Atan2(bdy, bdx)
							dAng := math.Abs(kbaWrapAngleDiff(bAng, bridgeCenterAng)) - bridgeHalfSpan

							// Subtle periodic wave glide along the rainbow arc
							waveGlide := 0.0006 * math.Sin(bAng*10.0-phi)
							relR := (bRad + wobbleA*0.55 + waveGlide) - (bridgeMidR - 2.0*bridgeBandW)
							totalW := 4.0 * bridgeBandW

							if dAng < aa*2.0 && relR >= -aa*2.0 && relR <= totalW+aa*2.0 {
								// Radial SDF for the 4-band ribbon + angular end caps
								dRad := math.Max(-relR, relR-totalW)
								dEnd := dAng * bRad
								dBridge := math.Max(dRad, dEnd)

								if dBridge < aa {
									cov := common.Smoothstep(aa, -aa, dBridge)
									bandPos := common.Clamp01(relR/totalW) * 4.0
									bIdx := common.ConstrainInt(int(math.Floor(bandPos)), 0, 3)
									bFrac := bandPos - math.Floor(bandPos)

									bc := bridgeColors[bIdx]
									edgeDist := math.Min(bFrac, 1.0-bFrac) * bridgeBandW
									wetRim := math.Exp(-(edgeDist * edgeDist) / 0.000008)
									effAlpha := cov * common.Clamp01((0.76+0.24*wetRim)*paperTooth)
									rimDark := 1.0 - 0.14*wetRim

									r, g, b = kbaApplyGouacheGlaze(
										r, g, b,
										bc[0]*rimDark, bc[1]*rimDark, bc[2]*rimDark,
										effAlpha, 0.80,
									)

									// Crisp India-ink ruling-pen boundary lines between the 4 rainbow bands
									dSeam := edgeDist - 0.0008
									if dSeam < aa {
										sCov := cov * common.Smoothstep(aa, -aa, dSeam) * 0.78
										r = r*(1.0-sCov) + inkR*sCov
										g = g*(1.0-sCov) + inkG*sCov
										b = b*(1.0-sCov) + inkB*sCov
									}
								}
							}
						}

						// ---------------------------------------------------------
						// LAYER E: MINIATURE BAUHAUS CHECKERBOARD ACCENTS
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
									r = r*(1.0-0.76*cov) + basePaperR*0.76*cov
									g = g*(1.0-0.76*cov) + basePaperG*0.76*cov
									b = b*(1.0-0.76*cov) + basePaperB*0.76*cov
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
						// LAYER F: UNDULATING SINE-RIBBON WAVES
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
						// LAYER G: ASTRONOMICAL ORBIT RINGS & MERIDIAN TICKS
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
								dAng := math.Abs(kbaWrapAngleDiff(ang, ca.angCenter)) - ca.angHalf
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
						// LAYER H: PRECISION WEIMAR INDIA-INK CHORD LINES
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
								if ch.invertDark && inDarkLeftHemisphere {
									invR := 0.60*basePaperR + 0.40*goldR
									invG := 0.60*basePaperG + 0.40*goldG
									invB := 0.60*basePaperB + 0.40*goldB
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
						// LAYER I: FLOATING PLANETARY SATELLITES & MICRO-HALOS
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
								r, g, b = kbaApplyGouacheGlaze(r, g, b, sat.haloR, sat.haloG, sat.haloB, hMask, 0.70)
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
						// LAYER J: HAIRLINE ARCHIVAL GALLERY FRAMING RULE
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

// kbaApplyGouacheGlaze blends a translucent gouache layer over an existing canvas color (bgR, bgG, bgB)
// using Spectral Kubelka-Munk / RYB subtractive pigment physics:
// Yellow + Cobalt -> Luminous Viridian-Emerald; Carmine + Cobalt -> Royal Plum; Gold + Vermilion -> Tangerine-Scarlet.
func kbaApplyGouacheGlaze(bgR, bgG, bgB, pigR, pigG, pigB, alpha, subMix float64) (float64, float64, float64) {
	bgBlueExcess := common.Clamp01((bgB*1.12 - bgR) * 2.8)
	bgYellowExcess := common.Clamp01((math.Min(bgR, bgG*1.35) - bgB*1.18) * 2.0)
	bgRedExcess := common.Clamp01((bgR - bgG*1.38) * 2.0)

	pigBlueExcess := common.Clamp01((pigB - pigR) * 2.2)
	pigYellowExcess := common.Clamp01((math.Min(pigR, pigG*1.45) - pigB) * 1.8)
	pigRedExcess := common.Clamp01((pigR - pigG*1.4) * 1.8)

	emeraldMix := common.Clamp01(bgBlueExcess*pigYellowExcess + bgYellowExcess*pigBlueExcess)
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

func kbaEvalGouacheSDF(x, y float64, s *kbaGouacheShape) float64 {
	dx := x - s.cx
	dy := y - s.cy
	switch s.kind {
	case 0:
		return math.Hypot(dx, dy) - s.radius
	case 1:
		dCirc := math.Hypot(dx, dy) - s.radius
		nx := -math.Sin(s.angle)
		ny := math.Cos(s.angle)
		dPlane := -(dx*nx + dy*ny)
		return math.Max(dCirc, dPlane)
	case 2:
		return kbaSdTriangle2D(x, y, s.ax, s.ay, s.bx, s.by, s.tx, s.ty)
	case 3:
		r := math.Hypot(dx, dy)
		midR := 0.5 * (s.radius + s.innerR)
		halfThick := 0.5 * (s.radius - s.innerR)
		return math.Abs(r-midR) - halfThick
	default:
		return math.Hypot(dx, dy) - s.radius
	}
}

func kbaSdTriangle2D(px, py, ax, ay, bx, by, cx, cy float64) float64 {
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

func kbaMakeSineRibbon(x0, y0, x1, y1, amp, freq, phaseOff, thick, r, g, b float64, isFilled bool) kbaSineRibbon {
	dx := x1 - x0
	dy := y1 - y0
	l := math.Hypot(dx, dy)
	ux, uy := dx/l, dy/l
	nx, ny := -uy, ux
	pad := amp + thick + 0.01
	return kbaSineRibbon{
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

func kbaMakeCheckerGrid(cx, cy, angle float64, cols, rows int, cellSize, bend float64) kbaCheckerGrid {
	rad := 0.65 * math.Hypot(float64(cols)*cellSize, float64(rows)*cellSize)
	return kbaCheckerGrid{
		cx: cx, cy: cy,
		cosA: math.Cos(angle), sinA: math.Sin(angle),
		cols: cols, rows: rows,
		cellSize: cellSize, bend: bend,
		minX: cx - rad, maxX: cx + rad,
		minY: cy - rad, maxY: cy + rad,
	}
}

func kbaWrapAngleDiff(a, b float64) float64 {
	d := math.Mod(a-b+math.Pi, 2.0*math.Pi)
	if d < 0 {
		d += 2.0 * math.Pi
	}
	return d - math.Pi
}
