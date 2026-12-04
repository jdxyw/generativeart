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

type kleeMosaicBlocks struct {
	subdivisions int
	archDensity  int
	patina       float64
}

// NewKleeMosaicBlocks returns a KleeMosaicBlocks generator inspired by Paul Klee's
// "Castle and Sun" (1928), "Southern Tunisian Gardens" (1919), and "Polyphony" (1932)
// (保罗·克利水粉建筑色块马赛克：突尼斯花园、暖陶拱门与纸面颜料晕染).
// It partitions the canvas via a golden-ratio & asymmetric architectural BSP tree into
// poetic towers, courtyards, diagonal gables, Tunisian vaulted arches, stepped battlements,
// and an upper-third Vermilion-Gold sun sanctuary, rendered with hand-wobbled gouache edges,
// watercolor pigment pooling, directional brush washes, and raw-linen canvas weave seams.
func NewKleeMosaicBlocks(subdivisions, archDensity int, patina float64) *kleeMosaicBlocks {
	if subdivisions <= 0 {
		subdivisions = 6
	}
	if archDensity <= 0 {
		archDensity = 4
	}
	if patina <= 0 {
		patina = 1.0
	}
	return &kleeMosaicBlocks{
		subdivisions: common.ConstrainInt(subdivisions, 4, 8),
		archDensity:  common.ConstrainInt(archDensity, 1, 8),
		patina:       common.Constrain(patina, 0.0, 2.0),
	}
}

const (
	kleeMotifPlain      = 0
	kleeMotifGablePos   = 1 // Diagonal split bottom-left to top-right
	kleeMotifGableNeg   = 2 // Diagonal split top-left to bottom-right
	kleeMotifArchAlcove = 3 // Tunisian / Roman semicircular arched doorway inside cell
	kleeMotifTwinArch   = 4 // Twin vaulted arcade windows inside cell
	kleeMotifBattlement = 5 // Stepped ziggurat / battlement crown rising in center
	kleeMotifSunDisc    = 6 // Iconic "Castle and Sun" Vermilion-Gold solar disc + corona
	kleeMotifPitched    = 7 // Classic "Castle and Sun" pitched triangular temple gable
)

type kleeCell struct {
	x0, y0, x1, y1 float64
	cx, cy, w, h   float64
	motif          int
	colorPrimary   color.RGBA
	colorSecondary color.RGBA
	colorAccent    color.RGBA
	brushAngle     float64
	washBias       float64
	spatialPhase   float64
	edgeTintDark   float64
	hasInnerFrame  bool
	hash           float64
}

// kleeDetHash returns a deterministic pseudo-random value in [0, 1) from integer/seed inputs.
func kleeDetHash(seed int64, a, b, c int) float64 {
	u := uint64(seed)*0x9E3779B97F4A7C15 +
		uint64(a)*0xBF58476D1CE4E5B9 +
		uint64(b)*0x94D049BB133111EB +
		uint64(c)*0xD6E8FEB86659FD93
	u ^= u >> 30
	u *= 0xBF58476D1CE4E5B9
	u ^= u >> 27
	u *= 0x94D049BB133111EB
	u ^= u >> 31
	return float64(u&0x1FFFFFFFFFFFFF) / float64(0x20000000000000)
}

// Generative renders the static KleeMosaicBlocks composition.
func (kmb *kleeMosaicBlocks) Generative(c *generativeart.Canva) {
	kmb.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping KleeMosaicBlocks animation.
func (kmb *kleeMosaicBlocks) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	minDim := math.Min(fw, fh)

	// Seamless 360° loop phase wrapping: phase=0.0 and phase=1.0 both map to p=0.0.
	p := phase - math.Floor(phase)
	phi := 2.0 * math.Pi * p

	seed := c.Seed()
	if seed == 0 {
		seed = 20264201
	}
	ne := common.NewNoiseEngine(seed)

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. PAUL KLEE TUNISIAN GOUACHE & BAUHAUS WATERCOLOR PALETTE
	// Supports -palette switching via render.ResolveCyclicGradient
	// =========================================================================
	palGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Canyon,
		color.RGBA{R: 0xC9, G: 0x52, B: 0x38, A: 255}, // 0.000: Warm Burnt Terracotta (#C95238)
		color.RGBA{R: 0xE5, G: 0xA6, B: 0x3C, A: 255}, // 0.143: Sunlit Tunisian Ochre (#E5A63C)
		color.RGBA{R: 0xD8, G: 0x7C, B: 0x72, A: 255}, // 0.286: Dusty Coral-Rose (#D87C72)
		color.RGBA{R: 0xF0, G: 0xE6, B: 0xD2, A: 255}, // 0.429: Chalky Alabaster Cream (#F0E6D2)
		color.RGBA{R: 0x6B, G: 0x8E, B: 0x72, A: 255}, // 0.571: Muted Olive-Sage (#6B8E72)
		color.RGBA{R: 0x3B, G: 0x7B, B: 0x80, A: 255}, // 0.714: Warm Slate-Teal (#3B7B80)
		color.RGBA{R: 0x2B, G: 0x50, B: 0x7A, A: 255}, // 0.857: Deep Mediterranean Cobalt (#2B507A)
		color.RGBA{R: 0xC9, G: 0x52, B: 0x38, A: 255}, // 1.000: Cyclic wrap
	)

	terracotta := palGrad.SampleOklab(0.000)
	tunisianOchre := palGrad.SampleOklab(0.143)
	coralRose := palGrad.SampleOklab(0.286)
	alabasterCream := palGrad.SampleOklab(0.429)
	oliveSage := palGrad.SampleOklab(0.571)
	slateTeal := palGrad.SampleOklab(0.714)
	medCobalt := palGrad.SampleOklab(0.857)

	// Charcoal-Umber Accent (#262228) & Raw Linen Canvas ground (#EAE0CE)
	charcoalUmber := render.LerpOklab(color.RGBA{R: 0x26, G: 0x22, B: 0x28, A: 255}, medCobalt, 0.18)
	rawLinen := color.RGBA{R: 0xEA, G: 0xE0, B: 0xCE, A: 255}
	linenShadow := color.RGBA{R: 0xCE, G: 0xBF, B: 0xA6, A: 255}
	sunGold := render.LerpOklab(tunisianOchre, color.RGBA{R: 0xFA, G: 0xC8, B: 0x46, A: 255}, 0.45)
	sunVermilion := render.LerpOklab(terracotta, color.RGBA{R: 0xE2, G: 0x48, B: 0x2E, A: 255}, 0.42)

	// Rich derived Klee mineral gouache swatches for subtle polyphonic variation
	siennaAmber := render.LerpOklab(terracotta, tunisianOchre, 0.52)
	peachVellum := render.LerpOklab(coralRose, alabasterCream, 0.56)
	celadonJade := render.LerpOklab(oliveSage, slateTeal, 0.48)
	twilightIndigo := render.LerpOklab(medCobalt, charcoalUmber, 0.42)
	ochreCream := render.LerpOklab(tunisianOchre, alabasterCream, 0.46)

	warmSwatches := []color.RGBA{
		terracotta, tunisianOchre, coralRose, siennaAmber,
		peachVellum, ochreCream, alabasterCream, sunVermilion,
	}
	coolSwatches := []color.RGBA{
		oliveSage, slateTeal, medCobalt, celadonJade,
		twilightIndigo, alabasterCream, tunisianOchre, coralRose,
	}

	// Harmonized spatial color selector: warmer ochre/terracotta/rose rising toward the
	// upper sunlit towers and central citadel; cooler slate-teal/cobalt/olive grounding
	// the lower courtyard foundations and nocturnal flanks, without washing out chroma.
	pickKleeColor := func(cx, cy, hVal, offset float64) color.RGBA {
		// Citadel warmth peaks toward upper-middle towers (x ~ 0.52, y ~ 0.36)
		dxCitadel := (cx - 0.52) / 0.42
		dyCitadel := (cy - 0.36) / 0.44
		citadelProx := math.Exp(-0.70 * (dxCitadel*dxCitadel + dyCitadel*dyCitadel))
		warmBias := common.Constrain(0.68*(1.0-cy)+0.46*citadelProx-0.10, 0.12, 0.90)

		u := math.Mod(hVal+offset, 1.0)
		idxWarm := int(u*float64(len(warmSwatches))) % len(warmSwatches)
		idxCool := int(u*float64(len(coolSwatches))) % len(coolSwatches)

		var baseCol color.RGBA
		if math.Mod(hVal*3.7+offset, 1.0) < warmBias {
			baseCol = warmSwatches[idxWarm]
		} else {
			baseCol = coolSwatches[idxCool]
		}
		// Gentle Oklab harmonic nuance preserving mineral pigment saturation
		gradPos := math.Mod(0.16*cx+0.22*(1.0-cy)+0.62*u, 1.0)
		nuanceCol := palGrad.SampleOklab(gradPos)
		return render.LerpOklab(baseCol, nuanceCol, 0.14)
	}

	// =========================================================================
	// 2. STAGGERED ARCHITECTURAL REGISTERS & GOLDEN-RATIO BSP PARTITION
	// Avoids any full-canvas guillotine cut and prevents cramped tiny cells.
	// =========================================================================
	const (
		canvasMin = 0.04
		canvasMax = 0.96
	)
	maxDepth := kmb.subdivisions
	motifProb := common.Constrain(0.18+0.055*float64(kmb.archDensity), 0.22, 0.62)
	patinaAmt := kmb.patina

	var rawRects [][4]float64
	var splitBSP func(x0, y0, x1, y1 float64, depth, nodeID int)
	splitBSP = func(x0, y0, x1, y1 float64, depth, nodeID int) {
		cw := x1 - x0
		ch := y1 - y0
		minSpan := 0.064
		if depth >= maxDepth || (cw < minSpan*1.85 && ch < minSpan*1.85) {
			rawRects = append(rawRects, [4]float64{x0, y0, x1, y1})
			return
		}

		h1 := kleeDetHash(seed, depth, nodeID, 11)
		h2 := kleeDetHash(seed, depth, nodeID, 29)
		h3 := kleeDetHash(seed, depth, nodeID, 47)

		// Preserve monumental Klee citadel plazas and towers when already well-proportioned
		if depth >= maxDepth-1 && h3 < 0.28 && cw < 0.22 && ch < 0.22 {
			rawRects = append(rawRects, [4]float64{x0, y0, x1, y1})
			return
		}

		// Decide split orientation: strongly favor aspect-balancing splits so cells stay
		// architectural (towers, plazas, lintels) rather than narrow slivers.
		cy := 0.5 * (y0 + y1)
		towerZone := cy > 0.24 && cy < 0.78
		splitVert := cw > ch*1.15
		if !splitVert && ch > cw*1.18 {
			splitVert = false
		} else if towerZone {
			splitVert = h1 < 0.58
		} else {
			splitVert = h1 < 0.46
		}

		if splitVert && cw < minSpan*1.85 {
			splitVert = false
		}
		if !splitVert && ch < minSpan*1.85 {
			splitVert = true
		}

		// Golden-ratio & musical harmonic proportions (0.382, 0.500, 0.618, plus gentle jitter)
		var ratio float64
		switch {
		case h2 < 0.36:
			ratio = 0.381966 + (h3-0.5)*0.06
		case h2 < 0.68:
			ratio = 0.618034 + (h3-0.5)*0.06
		default:
			ratio = 0.500000 + (h3-0.5)*0.08
		}
		ratio = common.Constrain(ratio, 0.33, 0.67)

		if splitVert {
			xm := x0 + cw*ratio
			if xm-x0 < minSpan || x1-xm < minSpan {
				rawRects = append(rawRects, [4]float64{x0, y0, x1, y1})
				return
			}
			splitBSP(x0, y0, xm, y1, depth+1, nodeID*2+1)
			splitBSP(xm, y0, x1, y1, depth+1, nodeID*2+2)
		} else {
			ym := y0 + ch*ratio
			if ym-y0 < minSpan || y1-ym < minSpan {
				rawRects = append(rawRects, [4]float64{x0, y0, x1, y1})
				return
			}
			splitBSP(x0, y0, x1, ym, depth+1, nodeID*2+1)
			splitBSP(x0, ym, x1, y1, depth+1, nodeID*2+2)
		}
	}

	// Seed 3 staggered architectural macro-registers (Upper Sky & Sun Sanctuary,
	// Central Citadel Towers, Lower Tunisian Garden Foundations) with offset vertical
	// piers so no single guillotine line slices uninterrupted across the entire canvas.
	span := canvasMax - canvasMin
	yReg1 := canvasMin + span*(0.31+0.03*(kleeDetHash(seed, 0, 1, 3)-0.5))
	yReg2 := canvasMin + span*(0.68+0.03*(kleeDetHash(seed, 0, 2, 5)-0.5))

	// Upper register: 3 asymmetric sky & tower bays
	xUp1 := canvasMin + span*(0.34+0.04*(kleeDetHash(seed, 1, 1, 7)-0.5))
	xUp2 := canvasMin + span*(0.71+0.04*(kleeDetHash(seed, 1, 2, 9)-0.5))
	splitBSP(canvasMin, canvasMin, xUp1, yReg1, 2, 10)
	splitBSP(xUp1, canvasMin, xUp2, yReg1, 2, 11)
	splitBSP(xUp2, canvasMin, canvasMax, yReg1, 2, 12)

	// Middle citadel register: 3 staggered bays offset from the upper bays
	xMid1 := canvasMin + span*(0.26+0.04*(kleeDetHash(seed, 2, 1, 13)-0.5))
	xMid2 := canvasMin + span*(0.61+0.04*(kleeDetHash(seed, 2, 2, 15)-0.5))
	splitBSP(canvasMin, yReg1, xMid1, yReg2, 2, 20)
	splitBSP(xMid1, yReg1, xMid2, yReg2, 2, 21)
	splitBSP(xMid2, yReg1, canvasMax, yReg2, 2, 22)

	// Lower courtyard foundation register: 3 staggered bays offset from middle bays
	xLow1 := canvasMin + span*(0.39+0.04*(kleeDetHash(seed, 3, 1, 19)-0.5))
	xLow2 := canvasMin + span*(0.74+0.04*(kleeDetHash(seed, 3, 2, 23)-0.5))
	splitBSP(canvasMin, yReg2, xLow1, canvasMax, 2, 30)
	splitBSP(xLow1, yReg2, xLow2, canvasMax, 2, 31)
	splitBSP(xLow2, yReg2, canvasMax, canvasMax, 2, 32)

	// Pick the best cell in the upper register to host the iconic "Castle and Sun" solar sanctuary
	sunCellIdx := -1
	bestSunScore := -1e9
	targetSunX := 0.56 + 0.08*(kleeDetHash(seed, 99, 1, 7)-0.5)
	targetSunY := 0.20 + 0.04*(kleeDetHash(seed, 99, 2, 13)-0.5)

	for i, r := range rawRects {
		cx := 0.5 * (r[0] + r[2])
		cy := 0.5 * (r[1] + r[3])
		cw := r[2] - r[0]
		ch := r[3] - r[1]
		minSide := math.Min(cw, ch)
		maxSide := math.Max(cw, ch)
		aspect := minSide / math.Max(maxSide, 1e-5)
		if cy > 0.10 && cy < 0.36 && cx > 0.25 && cx < 0.80 && minSide >= 0.080 {
			dist := math.Hypot(cx-targetSunX, cy-targetSunY)
			score := minSide*3.6 + aspect*1.10 - dist*1.8
			if score > bestSunScore {
				bestSunScore = score
				sunCellIdx = i
			}
		}
	}
	// Fallback if upper cells were narrower: pick the largest well-proportioned cell in the upper half
	if sunCellIdx < 0 {
		for i, r := range rawRects {
			cx := 0.5 * (r[0] + r[2])
			cy := 0.5 * (r[1] + r[3])
			cw := r[2] - r[0]
			ch := r[3] - r[1]
			minSide := math.Min(cw, ch)
			if cy < 0.45 {
				score := minSide*4.2 - math.Hypot(cx-0.56, cy-0.22)
				if score > bestSunScore {
					bestSunScore = score
					sunCellIdx = i
				}
			}
		}
	}

	cells := make([]kleeCell, len(rawRects))
	for i, r := range rawRects {
		x0, y0, x1, y1 := r[0], r[1], r[2], r[3]
		cx := 0.5 * (x0 + x1)
		cy := 0.5 * (y0 + y1)
		cw := x1 - x0
		ch := y1 - y0
		minSide := math.Min(cw, ch)
		aspect := cw / math.Max(ch, 1e-5)

		hcol := kleeDetHash(seed, i, 101, 17)
		hmot := kleeDetHash(seed, i, 203, 31)
		hsub := kleeDetHash(seed, i, 307, 43)
		hang := kleeDetHash(seed, i, 409, 59)

		// Neighbor-aware spatial hash offset so adjacent cells in a bay contrast poetically
		spatialSalt := math.Mod(float64(i)*0.381966+0.73*hcol, 1.0)
		cPrimary := pickKleeColor(cx, cy, spatialSalt, 0.0)
		cSecondary := pickKleeColor(cx, cy, spatialSalt, 0.381966+0.14*hsub)
		cAccent := pickKleeColor(cx, cy, spatialSalt, 0.618034+0.14*hang)

		// Ensure warm/luminous contrast between primary ground and architectural sub-motif
		if hsub < 0.28 {
			cSecondary = render.LerpOklab(cSecondary, ochreCream, 0.44)
		} else if hsub > 0.76 {
			cSecondary = render.LerpOklab(cSecondary, sunVermilion, 0.36)
		}

		motif := kleeMotifPlain
		if i == sunCellIdx {
			motif = kleeMotifSunDisc
			// Iconic Klee "Castle and Sun" sanctuary: deep nocturnal cobalt/umber sky frame
			// housing a radiant Vermilion-Gold solar orb
			cPrimary = render.LerpOklab(medCobalt, charcoalUmber, 0.28)
			cSecondary = sunGold
			cAccent = sunVermilion
		} else if hmot < motifProb && minSide >= 0.068 {
			switch {
			case ch >= cw*0.92 && cw >= 0.072 && ch >= 0.088 && hsub < 0.46:
				// Upright tower or doorway cell -> Tunisian arched doorway alcove
				motif = kleeMotifArchAlcove
			case cw >= ch*1.28 && ch >= 0.082 && cw >= 0.115 && hsub < 0.42:
				// Generous wide courtyard cell -> Twin vaulted arcade windows (guaranteed unclipped)
				motif = kleeMotifTwinArch
			case cw >= 0.080 && ch >= 0.072 && aspect > 0.75 && aspect < 1.65 && hsub < 0.38:
				// Classic Klee pitched triangular citadel temple roof
				motif = kleeMotifPitched
			case aspect > 0.58 && aspect < 1.80 && hsub < 0.78:
				// Poetic diagonal gable/roof triangles
				if hang < 0.5 {
					motif = kleeMotifGablePos
				} else {
					motif = kleeMotifGableNeg
				}
			default:
				// Stepped ziggurat / battlement turret crown rising in center
				if cw >= 0.082 && ch >= 0.072 {
					motif = kleeMotifBattlement
				}
			}
		}

		cells[i] = kleeCell{
			x0:             x0,
			y0:             y0,
			x1:             x1,
			y1:             y1,
			cx:             cx,
			cy:             cy,
			w:              cw,
			h:              ch,
			motif:          motif,
			colorPrimary:   cPrimary,
			colorSecondary: cSecondary,
			colorAccent:    cAccent,
			brushAngle:     (hang - 0.5) * math.Pi * 0.85,
			washBias:       0.65 + 0.65*kleeDetHash(seed, i, 503, 71),
			spatialPhase:   2.0*math.Pi*(0.85*cx+0.65*cy) + 1.35*hcol,
			edgeTintDark:   0.24 + 0.14*kleeDetHash(seed, i, 607, 83),
			hasInnerFrame:  motif == kleeMotifPlain && minSide > 0.105 && hsub > 0.66,
			hash:           hcol,
		}
	}

	// =========================================================================
	// 3. FAST 32x32 SPATIAL BUCKET ACCELERATION GRID
	// =========================================================================
	const gridRes = 32
	var gridBuckets [gridRes * gridRes][]int
	pad := 0.015 // Exceeds maximum hand-wobble displacement
	for idx, cell := range cells {
		gx0 := common.ConstrainInt(int(math.Floor((cell.x0-pad)*gridRes)), 0, gridRes-1)
		gx1 := common.ConstrainInt(int(math.Floor((cell.x1+pad)*gridRes)), 0, gridRes-1)
		gy0 := common.ConstrainInt(int(math.Floor((cell.y0-pad)*gridRes)), 0, gridRes-1)
		gy1 := common.ConstrainInt(int(math.Floor((cell.y1+pad)*gridRes)), 0, gridRes-1)
		for gy := gy0; gy <= gy1; gy++ {
			rowOff := gy * gridRes
			for gx := gx0; gx <= gx1; gx++ {
				gridBuckets[rowOff+gx] = append(gridBuckets[rowOff+gx], idx)
			}
		}
	}

	// =========================================================================
	// 4. PARALLEL 2x2 SUPERSAMPLED GOUACHE & RAW-LINEN RENDERING
	// =========================================================================
	subOffsets := [2]float64{0.25, 0.75}
	wobbleAmp := (1.55 / minDim) * (0.65 + 0.35*patinaAmt)

	numWorkers := runtime.NumCPU()
	if numWorkers < 1 {
		numWorkers = 1
	}
	if numWorkers > h {
		numWorkers = h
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

			for py := y0; py < y1; py++ {
				fy := float64(py)
				for px := 0; px < w; px++ {
					fx := float64(px)

					// Raw-linen woven thread & cold-pressed cotton paper tooth at pixel level
					uxCenter := (fx + 0.5) / fw
					uyCenter := (fy + 0.5) / fh
					weaveX := math.Sin(fx * 1.45)
					weaveY := math.Cos(fy * 1.45)
					linenWeave := 0.5 * (weaveX*weaveX + weaveY*weaveY - 1.0)
					cottonGran := ne.Perlin2D(uxCenter*85.0+3.1, uyCenter*85.0+7.4)*0.65 +
						ne.Perlin2D(uxCenter*210.0+19.3, uyCenter*210.0+11.7)*0.35

					var accR, accG, accB float64

					for _, sy := range subOffsets {
						uy := (fy + sy) / fh
						for _, sx := range subOffsets {
							ux := (fx + sx) / fw

							// Hand-wobbled organic coordinates (1.5px low-frequency Perlin + secondary micro-hand tremor)
							nWx := ne.Perlin2D(ux*15.5+4.2, uy*15.5+9.7) + 0.35*ne.Perlin2D(ux*38.0+21.4, uy*38.0+14.8)
							nWy := ne.Perlin2D(ux*15.5+31.8, uy*15.5+18.3) + 0.35*ne.Perlin2D(ux*38.0+53.1, uy*38.0+41.9)
							wx := ux + wobbleAmp*nWx
							wy := uy + wobbleAmp*nWy

							// Outer canvas margin check ([0.04, 0.96]^2 with hand-wobbled Deckle edge)
							dMargin := math.Min(
								math.Min(wx-canvasMin, canvasMax-wx),
								math.Min(wy-canvasMin, canvasMax-wy),
							)
							dMarginPx := dMargin * minDim

							var sampleCol color.RGBA
							if dMarginPx < 0.0 {
								// Outer museum raw-linen border with warm gouache ground wash near the painting edge
								borderFade := common.Smoothstep(-14.0, 0.0, dMarginPx)
								sampleCol = render.LerpOklab(rawLinen, linenShadow, 0.25*borderFade)
							} else {
								// Locate containing cell in the 32x32 acceleration grid
								gx := common.ConstrainInt(int(wx*gridRes), 0, gridRes-1)
								gy := common.ConstrainInt(int(wy*gridRes), 0, gridRes-1)
								bucket := gridBuckets[gy*gridRes+gx]

								cellIdx := -1
								for _, candIdx := range bucket {
									cCell := &cells[candIdx]
									if wx >= cCell.x0 && wx <= cCell.x1 && wy >= cCell.y0 && wy <= cCell.y1 {
										cellIdx = candIdx
										break
									}
								}
								// Fallback linear scan only if right on the outer boundary
								if cellIdx < 0 {
									bestDist := 1e9
									for idx := range cells {
										cCell := &cells[idx]
										dx := math.Max(cCell.x0-wx, math.Max(0.0, wx-cCell.x1))
										dy := math.Max(cCell.y0-wy, math.Max(0.0, wy-cCell.y1))
										d := dx + dy
										if d < bestDist {
											bestDist = d
											cellIdx = idx
										}
									}
								}

								cell := &cells[cellIdx]

								// Normalized local coordinates inside the cell: lx, ly in [0, 1]
								lx := common.Constrain((wx-cell.x0)/cell.w, 0.0, 1.0)
								ly := common.Constrain((wy-cell.y0)/cell.h, 0.0, 1.0)

								// Distance to the 4 outer walls of the block in pixels
								dRectNorm := math.Min(
									math.Min(wx-cell.x0, cell.x1-wx),
									math.Min(wy-cell.y0, cell.y1-wy),
								)
								dBlockPx := dRectNorm * minDim
								dInternalPx := 1e9

								tileCol := cell.colorPrimary
								subPart := 0.0

								// Evaluate Paul Klee Architectural Sub-Motifs & Internal SDF seams
								switch cell.motif {
								case kleeMotifGablePos:
									// Diagonal roof split: bottom-left (0,1) to top-right (1,0) -> lx + ly = 1
									diagRaw := (lx + ly - 1.0) / math.Sqrt2
									scaleDiag := (cell.w * cell.h) / math.Hypot(cell.w, cell.h)
									dDiagPx := math.Abs(diagRaw) * scaleDiag * minDim
									if dDiagPx < dInternalPx {
										dInternalPx = dDiagPx
									}
									if lx+ly > 1.0 {
										tileCol = cell.colorSecondary
										subPart = 1.0
									}

								case kleeMotifGableNeg:
									// Diagonal roof split: top-left (0,0) to bottom-right (1,1) -> lx - ly = 0
									diagRaw := (lx - ly) / math.Sqrt2
									scaleDiag := (cell.w * cell.h) / math.Hypot(cell.w, cell.h)
									dDiagPx := math.Abs(diagRaw) * scaleDiag * minDim
									if dDiagPx < dInternalPx {
										dInternalPx = dDiagPx
									}
									if lx > ly {
										tileCol = cell.colorSecondary
										subPart = 1.0
									}

								case kleeMotifPitched:
									// Classic "Castle and Sun" symmetric pitched temple gable roof
									roofY := 0.20 + 0.64*math.Abs(lx-0.5)*2.0
									scalePitch := (cell.w * cell.h) / math.Hypot(cell.w, 1.28*cell.h)
									dPitchPx := math.Abs(ly-roofY) * scalePitch * minDim
									if dPitchPx < dInternalPx {
										dInternalPx = dPitchPx
									}
									if ly > roofY {
										tileCol = cell.colorSecondary
										subPart = 1.0
									}

								case kleeMotifArchAlcove:
									// Tunisian / Roman vaulted arch doorway guaranteed never to clip the top wall
									archHalfW := math.Min(0.31*cell.w, 0.30*cell.h)
									archCrownY := cell.y0 + math.Max(0.46*cell.h, archHalfW+0.15*cell.h)
									dxArch := math.Abs(wx - cell.cx)

									var sdArch float64
									if wy < archCrownY {
										// Semicircular vault crown
										sdArch = math.Hypot(dxArch, wy-archCrownY) - archHalfW
									} else {
										// Vertical doorway jambs down to bottom threshold
										sdArch = math.Max(dxArch-archHalfW, archCrownY-wy)
									}
									dArchPx := math.Abs(sdArch) * minDim
									if dArchPx < dInternalPx {
										dInternalPx = dArchPx
									}
									if sdArch < 0.0 {
										tileCol = cell.colorSecondary
										subPart = 1.0
										// Subtle tympanum transom bar across the arch springing line
										dSpringPx := math.Abs(wy-archCrownY) * minDim
										if dSpringPx < dInternalPx {
											dInternalPx = dSpringPx
										}
										if wy < archCrownY {
											tileCol = render.LerpOklab(cell.colorSecondary, cell.colorAccent, 0.48)
											subPart = 1.5
										}
									}

								case kleeMotifTwinArch:
									// Twin Tunisian arcade windows guaranteed unclipped inside wide courtyard blocks
									subCx := cell.x0 + 0.27*cell.w
									if lx >= 0.5 {
										subCx = cell.x0 + 0.73*cell.w
									}
									winHalfW := math.Min(0.14*cell.w, 0.24*cell.h)
									winTopY := cell.y0 + math.Max(0.42*cell.h, winHalfW+0.16*cell.h)
									winBotY := cell.y0 + 0.85*cell.h
									dxWin := math.Abs(wx - subCx)

									var sdWin float64
									if wy < winTopY {
										sdWin = math.Hypot(dxWin, wy-winTopY) - winHalfW
									} else {
										sdWin = math.Max(dxWin-winHalfW, wy-winBotY)
									}
									dWinPx := math.Abs(sdWin) * minDim
									if dWinPx < dInternalPx {
										dInternalPx = dWinPx
									}
									if sdWin < 0.0 {
										tileCol = cell.colorSecondary
										subPart = 1.0
									}

								case kleeMotifBattlement:
									// Stepped ziggurat turret crown rising upward in the center (ly smaller at top)
									stepY := 0.50
									if lx > 0.28 && lx < 0.72 {
										stepY = 0.28
									}
									dHoriz := math.Abs(ly-stepY) * cell.h
									dVert1 := 1e9
									if ly >= 0.28 && ly <= 0.50 {
										dVert1 = math.Min(math.Abs(lx-0.28), math.Abs(lx-0.72)) * cell.w
									}
									dStepPx := math.Min(dHoriz, dVert1) * minDim
									if dStepPx < dInternalPx {
										dInternalPx = dStepPx
									}
									if ly > stepY {
										// Stepped citadel masonry rising from the bottom into the sky ground
										tileCol = cell.colorSecondary
										subPart = 1.0
									}

								case kleeMotifSunDisc:
									// Paul Klee's iconic "Castle and Sun" solar orb & luminous corona
									minCellSide := math.Min(cell.w, cell.h)
									sunR := 0.33 * minCellSide
									sunCy := cell.cy - 0.02*cell.h
									distCenter := math.Hypot(wx-cell.cx, wy-sunCy)
									distSun := distCenter - sunR
									dSunPx := math.Abs(distSun) * minDim
									if dSunPx < dInternalPx {
										dInternalPx = dSunPx
									}
									if distSun < 0.0 {
										// Soft glowing gouache transition from radiant gold core to vermilion corona
										rNorm := distCenter / math.Max(sunR, 1e-5)
										coronaBlend := common.Smoothstep(0.45, 0.88, rNorm)
										tileCol = render.LerpOklab(cell.colorSecondary, cell.colorAccent, coronaBlend)
										subPart = 2.0 - coronaBlend
									}
								}

								// Optional inner glazed colour-square on monumental plain blocks (homage to Klee's Magic Squares)
								if cell.hasInnerFrame {
									inPad := 0.23 * math.Min(cell.w, cell.h)
									dFrame := math.Min(
										math.Min(wx-(cell.x0+inPad), (cell.x1-inPad)-wx),
										math.Min(wy-(cell.y0+inPad), (cell.y1-inPad)-wy),
									)
									dFramePx := math.Abs(dFrame) * minDim
									if dFramePx < dInternalPx {
										dInternalPx = dFramePx
									}
									if dFrame > 0.0 {
										tileCol = render.LerpOklab(cell.colorPrimary, cell.colorSecondary, 0.52)
										subPart = 0.8
									}
								}

								// =====================================================================
								// 5. SEAMLESS 360° TRAVELLING MEDITERRANEAN SUNLIGHT & WASH SHADING
								// =====================================================================
								// Travelling golden-hour light wave gliding diagonally across the canvas
								waveArg := phi - (2.1*cell.cx + 1.6*cell.cy) + 0.45*cell.spatialPhase
								sunWave := 0.5 + 0.5*math.Sin(waveArg)
								breathWave := math.Cos(phi + cell.spatialPhase + subPart*1.1)

								// Warm-to-cool internal brush wash along the cell's hand-painted stroke angle
								cosA, sinA := math.Cos(cell.brushAngle), math.Sin(cell.brushAngle)
								uBrush := (lx-0.5)*cosA + (ly-0.5)*sinA
								vBrush := -(lx-0.5)*sinA + (ly-0.5)*cosA

								// Organic brush-stroke bristle streaks & pigment wash pooling inside the tile
								brushNoise := ne.Perlin2D(
									(ux*cosA+uy*sinA)*42.0+cell.hash*19.0,
									(-ux*sinA+uy*cosA)*14.0+subPart*7.3,
								)
								// Signed wash modulation in [-1, 1] so the tile center preserves pure gouache chroma
								washDelta := common.Constrain((uBrush*cell.washBias+0.24*brushNoise+0.12*vBrush)*1.55, -1.0, 1.0)

								var washedCol color.RGBA
								if washDelta >= 0.0 {
									// Sunlit gouache glaze toward warm ochre-cream
									warmTarget := render.LerpOklab(tileCol, ochreCream, 0.34+0.12*sunWave)
									washedCol = render.LerpOklab(tileCol, warmTarget, washDelta)
								} else {
									// Rich mineral pigment concentration toward warm sienna/indigo shadow
									deepTarget := render.LerpOklab(tileCol, charcoalUmber, 0.28+0.08*(1.0-sunWave))
									deepTarget = render.LerpOklab(deepTarget, terracotta, 0.14)
									washedCol = render.LerpOklab(tileCol, deepTarget, -washDelta)
								}

								// Subtle chromatic breathing driven by the seamless 360° phase
								if breathWave > 0.0 {
									washedCol = render.LerpOklab(washedCol, sunGold, 0.08*breathWave)
								} else {
									washedCol = render.LerpOklab(washedCol, slateTeal, -0.07*breathWave)
								}

								// Cold-pressed watercolor granulation (mineral pigment settling into paper valleys)
								granAmt := (0.07 + 0.05*patinaAmt) * cottonGran
								if granAmt >= 0.0 {
									washedCol = render.LerpOklab(washedCol, alabasterCream, granAmt)
								} else {
									washedCol = render.LerpOklab(washedCol, charcoalUmber, -granAmt*1.10)
								}

								// =====================================================================
								// 6. WATERCOLOR EDGE-DARKENING (PIGMENT POOLING) & MASONRY JOINTS
								// =====================================================================
								dMinEdgePx := math.Min(dBlockPx, dInternalPx)

								// Wet-on-dry watercolor pigment pooling ring around both block & motif boundaries
								if dMinEdgePx < 6.0 {
									rise := common.Smoothstep(0.60, 1.85, dMinEdgePx)
									fall := 1.0 - common.Smoothstep(1.85, 5.8, dMinEdgePx)
									poolRing := rise * fall * (0.62 + 0.34*patinaAmt)

									pooledPigment := render.LerpOklab(washedCol, charcoalUmber, cell.edgeTintDark)
									pooledPigment = render.LerpOklab(pooledPigment, terracotta, 0.18)
									washedCol = render.LerpOklab(washedCol, pooledPigment, poolRing*0.72)
								}

								// Delicate incised warm-umber brush line along internal motif boundaries
								if dInternalPx < 1.15 {
									incisedMask := 1.0 - common.Smoothstep(0.35, 1.10, dInternalPx)
									incisedTone := render.LerpOklab(washedCol, charcoalUmber, 0.48)
									incisedTone = render.LerpOklab(incisedTone, linenShadow, 0.25)
									washedCol = render.LerpOklab(washedCol, incisedTone, incisedMask*0.76)
								}

								// Thin organic Raw-Linen & Warm-Umber Masonry Seam along outer block boundaries
								if dBlockPx < 1.30 {
									seamMask := 1.0 - common.Smoothstep(0.45, 1.22, dBlockPx)
									// Vary seam tone between warm linen ground and deep umber underpainting
									seamWarmth := 0.42 + 0.30*cottonGran
									seamTone := render.LerpOklab(rawLinen, linenShadow, seamWarmth)
									seamTone = render.LerpOklab(seamTone, charcoalUmber, 0.28)
									washedCol = render.LerpOklab(washedCol, seamTone, seamMask*0.86)
								}

								// Soft outer painting edge transition into the raw linen margin
								if dMarginPx < 2.2 {
									outerRim := 1.0 - common.Smoothstep(0.0, 2.2, dMarginPx)
									washedCol = render.LerpOklab(washedCol, linenShadow, outerRim*0.65)
								}

								sampleCol = washedCol
							}

							rL, gL, bL, _ := render.ColorToLinearRGB(sampleCol)
							accR += rL
							accG += gL
							accB += bL
						}
					}

					// Combine 2x2 supersamples with subtle raw-linen weave & cotton tooth micro-relief
					invSamples := 0.25
					texMod := (0.014*linenWeave + 0.016*cottonGran) * (0.6 + 0.4*patinaAmt)
					rFinal := common.Constrain(accR*invSamples+texMod*1.05, 0.0, 1.0)
					gFinal := common.Constrain(accG*invSamples+texMod*0.98, 0.0, 1.0)
					bFinal := common.Constrain(accB*invSamples+texMod*0.88, 0.0, 1.0)
					rc.SetPixelLinear(px, py, rFinal, gFinal, bFinal, 1.0)
				}
			}
		}(yStart, yEnd)
	}
	wg.Wait()

	c.MergeRenderCanvas(rc)
}
