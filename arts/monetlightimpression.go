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

type monetLightImpression struct {
	strokes     int
	lightWarmth float64
	impasto     float64
}

// NewMonetLightImpression returns a MonetLightImpression generator that synthesizes
// a museum-grade Claude Monet light-and-shadow abstract oil brushstroke painting
// (莫奈光影油画笔触抽象：日落睡莲池光影、厚涂双载猪鬃笔触与 2.5D 油画肌理):
// a 4-pass wet-into-wet physical hog-bristle oil painting engine inspired by Monet's
// late Giverny Nymphéas and San Giorgio Maggiore at Dusk — uniting deep velvety
// ultramarine, viridian-emerald & twilight-violet colored shadows (zero black paint)
// against a radiant diagonal river of blazing cadmium sun-gold, coral-rose & buttery
// titanium impasto highlights with combed bristle tracks and museum raking-light relief.
func NewMonetLightImpression(strokes int, lightWarmth float64, impasto float64) *monetLightImpression {
	if strokes <= 0 {
		strokes = 3400
	}
	if lightWarmth <= 0 {
		lightWarmth = 1.0
	}
	if impasto <= 0 {
		impasto = 1.0
	}
	return &monetLightImpression{
		strokes:     common.ConstrainInt(strokes, 800, 8000),
		lightWarmth: common.Constrain(lightWarmth, 0.3, 2.0),
		impasto:     common.Constrain(impasto, 0.3, 2.0),
	}
}

// Generative renders the static MonetLightImpression oil painting composition.
func (m *monetLightImpression) Generative(c *generativeart.Canva) {
	m.GenerativeFrame(c, 0, 1, 0.0)
}

// monetHash64 computes a fast, deterministic SplitMix64 hash for per-stroke seeding.
func monetHash64(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// monetRand01 returns a deterministic uniform float64 in [0, 1) from a state word.
func monetRand01(state *uint64) float64 {
	*state = monetHash64(*state)
	return float64(*state>>11) * (1.0 / float64(uint64(1)<<53))
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping MonetLightImpression animation.
func (m *monetLightImpression) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	_ = frameIdx
	_ = totalFrames

	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	minDim := math.Min(fw, fh)
	scale := minDim / 600.0

	seed := c.Seed()
	if seed == 0 {
		seed = 20260818
	}
	ne := common.NewNoiseEngine(seed)

	// Strict periodicity invariant: phase=0.0 and phase=1.0 produce bit-for-bit identical sin/cos.
	p := phase - math.Floor(phase)
	phi := 2.0 * math.Pi * p
	cosPhi := math.Cos(phi)
	sinPhi := math.Sin(phi)

	// =========================================================================
	// 1. RICH MUSÉE DE L'ORANGERIE MONET TWILIGHT & GOLDEN-HOUR PALETTE
	// Deep velvety colored shadows (NO BLACK) vs blazing sunlit gold & coral-rose
	// =========================================================================
	palGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Monet,
		color.RGBA{R: 13, G: 29, B: 82, A: 255},   // 0.000: Deep Giverny Ultramarine-Indigo (#0D1D52)
		color.RGBA{R: 24, G: 88, B: 168, A: 255},  // 0.167: Rich Cobalt-Cerulean Water (#1858A8)
		color.RGBA{R: 20, G: 132, B: 118, A: 255}, // 0.333: Deep Giverny Viridian-Emerald (#148476)
		color.RGBA{R: 108, G: 66, B: 166, A: 255}, // 0.500: Twilight Wisteria-Violet (#6C42A6)
		color.RGBA{R: 232, G: 74, B: 94, A: 255},  // 0.667: Radiant Sunset Coral-Crimson (#E84A5E)
		color.RGBA{R: 255, G: 184, B: 42, A: 255}, // 0.833: Blazing Cadmium Sun-Gold (#FFB82A)
		color.RGBA{R: 13, G: 29, B: 82, A: 255},   // 1.000: Wrap (#0D1D52)
	)

	deepIndigo := palGrad.SampleOklab(0.000)
	cobaltWater := palGrad.SampleOklab(0.167)
	viridianJade := palGrad.SampleOklab(0.333)
	twilightViolet := palGrad.SampleOklab(0.500)
	sunsetCoral := palGrad.SampleOklab(0.667)
	cadmiumGold := palGrad.SampleOklab(0.833)

	// Derived jewel-rich Impressionist accents via adjacent Oklab blends (zero muddy cross-axis grey!)
	deepAubergine := render.LerpOklab(deepIndigo, twilightViolet, 0.44)
	deepPondTeal := render.LerpOklab(deepIndigo, viridianJade, 0.48)
	glacierTurquoise := render.LerpOklab(cobaltWater, color.RGBA{R: 92, G: 220, B: 235, A: 255}, 0.56)
	luminousLilac := render.LerpOklab(twilightViolet, color.RGBA{R: 208, G: 174, B: 244, A: 255}, 0.44)
	apricotFlame := render.LerpOklab(sunsetCoral, cadmiumGold, 0.50)
	sunlitPeach := render.LerpOklab(apricotFlame, color.RGBA{R: 255, G: 214, B: 162, A: 255}, 0.42)
	titaniumSunCream := render.LerpOklab(cadmiumGold, color.RGBA{R: 255, G: 249, B: 228, A: 255}, 0.72)

	warmth := m.lightWarmth
	impastoStrength := m.impasto

	// =========================================================================
	// 2. CONTINUOUS ABSTRACT IMPRESSIONIST LIGHT, COLOR & CURVILINEAR FLOW FIELD
	// =========================================================================
	// Returns:
	//   lightVal in [0, 1]: 0 = deep velvety indigo/viridian/aubergine shadow bank,
	//                       0.5 = luminous cobalt/wisteria/emerald twilight reflection,
	//                       1.0 = blazing sunlit cadmium-gold/coral-rose/cream reflection river
	//   tempBias in [-1, 1]: -1 = viridian/cobalt cool zone, +1 = twilight violet/rose zone
	//   flowAngle: sweeping curvilinear oil-brushstroke flow angle (NOT rigid horizontal plaid!)
	evalLightField := func(ux, uy float64) (lightVal, tempBias, flowAngle float64) {
		breathX := 0.012 * cosPhi
		breathY := 0.010 * sinPhi

		// Organic domain-warped atmospheric coordinates
		wx := ux + breathX + 0.14*ne.Perlin2D(ux*2.1+0.7, uy*2.1-1.1)
		wy := uy + breathY + 0.13*ne.Perlin2D(ux*2.1-1.8, uy*2.1+0.6)

		// Sweeping S-curved sunlit shimmer river descending diagonally from upper-right (0.76, 0.16)
		// through a radiant heart (0.52, 0.46) toward lower-left (0.28, 0.84)
		spineX := 0.52 - 0.36*(wy-0.46) + 0.11*math.Sin(wy*4.6+0.35+0.20*sinPhi) +
			0.055*ne.Perlin2D(wx*2.8+2.1, wy*2.8-0.7)
		distToSun := math.Abs(wx - spineX)

		// Radiant blazing sunlit focal heart (upper-center-right, Monet "Soleil Levant" glow!)
		dxSun := (wx - (0.62 + 0.014*cosPhi)) / 0.28
		dySun := (wy - (0.31 + 0.011*sinPhi)) / 0.22
		sunCore := math.Exp(-0.5 * (dxSun*dxSun + dySun*dySun))

		// Secondary warm reflection burst in the lower-left water shimmer
		dxRef := (wx - (0.36 - 0.012*sinPhi)) / 0.28
		dyRef := (wy - (0.69 + 0.010*cosPhi)) / 0.22
		lowerRef := math.Exp(-0.5 * (dxRef*dxRef + dyRef*dyRef))

		riverWidth := 0.22 + 0.07*ne.Perlin2D(ux*3.0-1.2, uy*3.0+2.3)
		riverCore := math.Exp(-math.Pow(distToSun/riverWidth, 1.80))
		rippleMod := 0.5 + 0.5*math.Sin(uy*18.0+ux*5.0+2.8*ne.Perlin2D(ux*3.6, uy*3.6)+phi)

		// Deep dramatic Monet colored-shadow framing (upper-left emerald-indigo & lower-right royal indigo-violet)
		dxUL := (wx - 0.12) / 0.34
		dyUL := (wy - 0.20) / 0.34
		shadowUL := math.Exp(-0.5 * (dxUL*dxUL + dyUL*dyUL))

		dxLR := (wx - 0.88) / 0.34
		dyLR := (wy - 0.80) / 0.34
		shadowLR := math.Exp(-0.5 * (dxLR*dxLR + dyLR*dyLR))

		dxBL := (wx - 0.08) / 0.28
		dyBL := (wy - 0.90) / 0.25
		shadowBL := math.Exp(-0.5 * (dxBL*dxBL + dyBL*dyBL))

		rawLight := 0.24 +
			0.50*riverCore*(0.78+0.22*rippleMod) +
			0.42*sunCore +
			0.26*lowerRef -
			0.38*shadowUL -
			0.36*shadowLR -
			0.20*shadowBL +
			0.11*ne.Perlin2D(ux*3.6+1.1+0.14*cosPhi, uy*3.6-0.9+0.14*sinPhi)

		rawLight = common.Clamp01(rawLight)
		// Gentle luminous Monet atmospheric transition curve (broad dreamy rose-lavender transition halo!)
		rawLight = math.Pow(rawLight, 1.0/common.Constrain(warmth, 0.55, 1.65))
		lightVal = 0.35*rawLight + 0.65*common.Smoothstep(0.04, 0.94, rawLight)

		// Chromatic temperature split: upper-left & mid-left lean viridian-cobalt; right & lower-mid lean twilight violet-rose
		tempBias = common.Constrain(
			(ux-0.46)*1.05+(uy-0.44)*0.40+0.55*ne.Perlin2D(ux*2.4+3.3, uy*2.4-1.9),
			-1.0, 1.0,
		)

		// Serene, lyrical Monet Impressionist water-and-sky brushwork flow field:
		// Graceful gentle horizontal-diagonal sweeping currents (NOT wriggly worms, NOT rigid 0° plaid!)
		eps := 0.015
		nYp := ne.Perlin2D(ux*1.85+1.4, (uy+eps)*1.85-0.7)
		nYm := ne.Perlin2D(ux*1.85+1.4, (uy-eps)*1.85-0.7)
		nXp := ne.Perlin2D((ux+eps)*1.85+1.4, uy*1.85-0.7)
		nXm := ne.Perlin2D((ux-eps)*1.85+1.4, uy*1.85-0.7)
		curlX := (nYp - nYm) / (2.0 * eps)
		curlY := -(nXp - nXm) / (2.0 * eps)

		// Broad graceful sweeping Impressionist current biased along gentle water reflections & sunlight diagonal
		vx := 1.45 + 0.24*curlX + 0.08*math.Cos(uy*4.2+0.5*sinPhi)
		vy := -0.26*math.Sin(ux*2.8-uy*2.2+0.5) + 0.22*curlY + 0.06*math.Sin(ux*3.8+0.5*cosPhi)
		flowAngle = math.Atan2(vy, vx)
		return lightVal, tempBias, flowAngle
	}

	// =========================================================================
	// 3. STEP 0: RICH WET-ON-WET OIL UNDERPAINTING OVER RAW LINEN CANVAS TOOTH
	// (Eliminates washed-out beige gaps so deep shadows glow with museum oil depth!)
	// =========================================================================
	nPix := w * h
	bufR := make([]float64, nPix)
	bufG := make([]float64, nPix)
	bufB := make([]float64, nPix)
	bufH := make([]float64, nPix)
	linenTooth := make([]float64, nPix)

	nWorkers := runtime.NumCPU()
	if nWorkers < 1 {
		nWorkers = 1
	}

	var wg sync.WaitGroup
	rowsPerWorker := (h + nWorkers - 1) / nWorkers
	for wid := 0; wid < nWorkers; wid++ {
		y0 := wid * rowsPerWorker
		y1 := y0 + rowsPerWorker
		if y1 > h {
			y1 = h
		}
		if y0 >= y1 {
			continue
		}
		wg.Add(1)
		go func(yStart, yEnd int) {
			defer wg.Done()
			invScale := 1.0 / math.Max(scale, 0.25)
			for py := yStart; py < yEnd; py++ {
				fy := float64(py) * invScale
				uy := float64(py) / fh
				rowIdx := py * w
				for px := 0; px < w; px++ {
					fx := float64(px) * invScale
					ux := float64(px) / fw

					// Fine authentic woven raw linen canvas tooth
					slubX := 0.32 * ne.Perlin2D(ux*14.0+1.7, uy*2.2-0.8)
					slubY := 0.32 * ne.Perlin2D(ux*2.2-1.3, uy*14.0+2.1)
					warp := math.Sin(fx*1.35 + slubX)
					weft := math.Sin(fy*1.35 + slubY)
					weave := 0.5 + 0.25*warp + 0.25*weft
					grain := ne.Perlin2D(fx*0.24+3.1, fy*0.24-2.4)
					tooth := common.Clamp01(weave + 0.14*grain)

					idx := rowIdx + px
					linenTooth[idx] = tooth
					bufH[idx] = 0.06 * tooth

					// Rich atmospheric oil wash underpainting with dreamy rose-lavender transition halo
					lightVal, tempBias, _ := evalLightField(ux, uy)
					var underCol color.RGBA
					if lightVal < 0.32 {
						u := common.Smoothstep(0.0, 0.32, lightVal)
						coolBase := render.LerpOklab(deepPondTeal, deepAubergine, 0.5+0.45*tempBias)
						midCool := render.LerpOklab(cobaltWater, twilightViolet, 0.5+0.45*tempBias)
						underCol = render.LerpOklab(render.LerpOklab(deepIndigo, coolBase, 0.55), midCool, u)
					} else if lightVal < 0.62 {
						u := common.Smoothstep(0.32, 0.62, lightVal)
						midCool := render.LerpOklab(viridianJade, twilightViolet, 0.5+0.45*tempBias)
						roseHalo := render.LerpOklab(luminousLilac, sunsetCoral, 0.55)
						underCol = render.LerpOklab(midCool, roseHalo, u)
					} else if lightVal < 0.84 {
						u := common.Smoothstep(0.62, 0.84, lightVal)
						roseHalo := render.LerpOklab(sunsetCoral, sunlitPeach, 0.45)
						underCol = render.LerpOklab(roseHalo, cadmiumGold, u)
					} else {
						u := common.Smoothstep(0.84, 1.0, lightVal)
						underCol = render.LerpOklab(cadmiumGold, titaniumSunCream, u*0.65)
					}

					r0, g0, b0, _ := render.ColorToLinearRGB(underCol)
					// Subtle linen weave luminance modulation through the thin initial turpentine glaze
					weaveMod := 0.90 + 0.18*tooth
					bufR[idx] = r0 * weaveMod
					bufG[idx] = g0 * weaveMod
					bufB[idx] = b0 * weaveMod
				}
			}
		}(y0, y1)
	}
	wg.Wait()

	// Pick jewel-rich double-loaded primary & secondary Impressionist oil pigments (ZERO muddy grey!)
	sampleImpressionistPigments := func(ux, uy, lightVal, tempBias float64, layer int, rngState *uint64) (r1, g1, b1, r2, g2, b2 float64) {
		j1 := monetRand01(rngState)
		j2 := monetRand01(rngState)
		j3 := monetRand01(rngState)

		var colPrimary, colSecondary color.RGBA

		switch layer {
		case 1:
			// Layer 1: Lush Broad Sweeping Atmospheric Oil Under-Glazes
			if lightVal < 0.34 {
				// Deep velvety ultramarine, pond teal & twilight aubergine shadows
				if j1 < 0.45 {
					colPrimary = render.LerpOklab(deepIndigo, deepPondTeal, 0.35+0.45*j2)
					colSecondary = render.LerpOklab(cobaltWater, viridianJade, 0.40+0.40*j3)
				} else if j1 < 0.80 {
					colPrimary = render.LerpOklab(deepIndigo, deepAubergine, 0.45+0.45*j2)
					colSecondary = render.LerpOklab(cobaltWater, twilightViolet, 0.55*j3)
				} else {
					colPrimary = render.LerpOklab(deepPondTeal, viridianJade, 0.55+0.35*j2)
					colSecondary = render.LerpOklab(cobaltWater, glacierTurquoise, 0.45*j3)
				}
			} else if lightVal < 0.68 {
				// Luminous twilight transition: cobalt, viridian, wisteria-violet & sunset coral
				if tempBias < -0.10 && j1 < 0.55 {
					colPrimary = render.LerpOklab(cobaltWater, viridianJade, 0.30+0.55*j2)
					colSecondary = render.LerpOklab(glacierTurquoise, luminousLilac, 0.45*j3)
				} else if j1 < 0.62 {
					colPrimary = render.LerpOklab(twilightViolet, luminousLilac, 0.25+0.50*j2)
					colSecondary = render.LerpOklab(sunsetCoral, apricotFlame, 0.40+0.40*j3)
				} else {
					colPrimary = render.LerpOklab(sunsetCoral, apricotFlame, 0.35+0.45*j2)
					colSecondary = render.LerpOklab(twilightViolet, cadmiumGold, 0.55*j3)
				}
			} else {
				// Radiant golden-hour focal river: sunset coral-crimson, fiery apricot & cadmium gold
				if j1 < 0.52 {
					colPrimary = render.LerpOklab(apricotFlame, cadmiumGold, 0.35+0.55*j2)
					colSecondary = render.LerpOklab(sunsetCoral, sunlitPeach, 0.45*j3)
				} else {
					colPrimary = render.LerpOklab(sunsetCoral, sunlitPeach, 0.30+0.50*j2)
					colSecondary = render.LerpOklab(cadmiumGold, titaniumSunCream, 0.45*j3)
				}
			}

		case 2:
			// Layer 2: Expressive Lyrical Broken-Color Hog-Bristle Oil Strokes (4 smooth Monet zones!)
			if lightVal < 0.30 {
				// Zone 1: Deep Giverny shadow water (ultramarine, viridian, deep cobalt, aubergine — NO stray bright orange!)
				if j1 < 0.42 {
					colPrimary = render.LerpOklab(deepIndigo, cobaltWater, 0.20+0.48*j2)
					colSecondary = render.LerpOklab(deepPondTeal, viridianJade, 0.52*j3)
				} else if j1 < 0.76 {
					colPrimary = render.LerpOklab(deepPondTeal, viridianJade, 0.32+0.55*j2)
					colSecondary = render.LerpOklab(cobaltWater, glacierTurquoise, 0.38*j3)
				} else {
					colPrimary = render.LerpOklab(deepAubergine, twilightViolet, 0.30+0.55*j2)
					colSecondary = render.LerpOklab(cobaltWater, luminousLilac, 0.40*j3)
				}
			} else if lightVal < 0.56 {
				// Zone 2: Luminous twilight-reflection halo (cerulean-turquoise, wisteria-lilac & misty coral-rose!)
				if j1 < 0.36 {
					colPrimary = render.LerpOklab(cobaltWater, glacierTurquoise, 0.30+0.58*j2)
					colSecondary = render.LerpOklab(viridianJade, luminousLilac, 0.48*j3)
				} else if j1 < 0.72 {
					colPrimary = render.LerpOklab(twilightViolet, luminousLilac, 0.28+0.56*j2)
					colSecondary = render.LerpOklab(luminousLilac, sunsetCoral, 0.48*j3)
				} else {
					colPrimary = render.LerpOklab(twilightViolet, sunsetCoral, 0.45+0.42*j2)
					colSecondary = render.LerpOklab(luminousLilac, sunlitPeach, 0.45*j3)
				}
			} else if lightVal < 0.78 {
				// Zone 3: Glowing Sunset Rose-Coral, Peach & Wisteria-Gold Atmospheric Halo!
				if j1 < 0.46 {
					colPrimary = render.LerpOklab(sunsetCoral, sunlitPeach, 0.22+0.58*j2)
					colSecondary = render.LerpOklab(apricotFlame, cadmiumGold, 0.55*j3)
				} else if j1 < 0.78 {
					colPrimary = render.LerpOklab(apricotFlame, cadmiumGold, 0.25+0.55*j2)
					colSecondary = render.LerpOklab(sunsetCoral, titaniumSunCream, 0.40*j3)
				} else {
					// Delicate wisteria-rose & pale sky-cyan optical vibration in the twilight border
					colPrimary = render.LerpOklab(luminousLilac, sunsetCoral, 0.50+0.35*j2)
					colSecondary = render.LerpOklab(glacierTurquoise, sunlitPeach, 0.55*j3)
				}
			} else {
				// Zone 4: Blazing Incandescent Sunlit Core (Cadmium Gold, Titanium Sun-Cream & Soft Peach-Rose!)
				if j1 < 0.54 {
					colPrimary = render.LerpOklab(cadmiumGold, titaniumSunCream, 0.28+0.58*j2)
					colSecondary = render.LerpOklab(apricotFlame, cadmiumGold, 0.65*j3)
				} else if j1 < 0.86 {
					colPrimary = render.LerpOklab(sunlitPeach, titaniumSunCream, 0.30+0.55*j2)
					colSecondary = cadmiumGold
				} else {
					// Pale luminous ice-periwinkle water sparkle inside the blazing sunlight!
					colPrimary = render.LerpOklab(glacierTurquoise, titaniumSunCream, 0.68+0.20*j2)
					colSecondary = titaniumSunCream
				}
			}

		case 3:
			// Layer 3: Sweeping Atmospheric Sunbeam & Cascading Willow-Reflection Glazes
			if lightVal > 0.64 {
				colPrimary = render.LerpOklab(sunlitPeach, titaniumSunCream, 0.25+0.55*j2)
				colSecondary = render.LerpOklab(sunsetCoral, cadmiumGold, 0.52*j3)
			} else if lightVal > 0.40 {
				colPrimary = render.LerpOklab(twilightViolet, luminousLilac, 0.35+0.45*j2)
				colSecondary = render.LerpOklab(sunsetCoral, glacierTurquoise, 0.45*j3)
			} else if j1 < 0.55 {
				colPrimary = render.LerpOklab(deepPondTeal, viridianJade, 0.35+0.48*j2)
				colSecondary = render.LerpOklab(cobaltWater, glacierTurquoise, 0.42*j3)
			} else {
				colPrimary = render.LerpOklab(deepIndigo, twilightViolet, 0.42+0.45*j2)
				colSecondary = render.LerpOklab(cobaltWater, luminousLilac, 0.45*j3)
			}

		default:
			// Layer 4: Thick Buttery Sunlit Impasto Highlights (STRICTLY harmonized with local light — ZERO stray orange confetti!)
			if lightVal > 0.72 {
				if j1 < 0.62 {
					// Incandescent creamy Titanium Sun-White & Cadmium Lemon-Gold crest!
					colPrimary = render.LerpOklab(cadmiumGold, titaniumSunCream, 0.55+0.42*j2)
					colSecondary = render.LerpOklab(sunlitPeach, titaniumSunCream, 0.58*j3)
				} else {
					// Warm sunlit coral-peach & pure cream impasto stroke
					colPrimary = render.LerpOklab(sunlitPeach, titaniumSunCream, 0.40+0.45*j2)
					colSecondary = cadmiumGold
				}
			} else if lightVal > 0.48 {
				// Soft glowing sunset rose-coral, sunlit apricot & pale lavender-pink shimmer along the halo
				if j1 < 0.55 {
					colPrimary = render.LerpOklab(sunsetCoral, sunlitPeach, 0.30+0.50*j2)
					colSecondary = render.LerpOklab(apricotFlame, titaniumSunCream, 0.42*j3)
				} else {
					colPrimary = render.LerpOklab(luminousLilac, sunlitPeach, 0.35+0.45*j2)
					colSecondary = render.LerpOklab(glacierTurquoise, titaniumSunCream, 0.45*j3)
				}
			} else {
				// Harmonized cool twilight water-shimmer glints in deep shadow pools (soft cobalt-cyan & misty orchid, NEVER loud orange!)
				if j1 < 0.56 {
					colPrimary = render.LerpOklab(cobaltWater, glacierTurquoise, 0.32+0.48*j2)
					colSecondary = render.LerpOklab(viridianJade, glacierTurquoise, 0.55*j3)
				} else {
					colPrimary = render.LerpOklab(twilightViolet, luminousLilac, 0.35+0.48*j2)
					colSecondary = render.LerpOklab(cobaltWater, luminousLilac, 0.52*j3)
				}
			}
		}

		r1, g1, b1, _ = render.ColorToLinearRGB(colPrimary)
		r2, g2, b2, _ = render.ColorToLinearRGB(colSecondary)
		return r1, g1, b1, r2, g2, b2
	}

	// =========================================================================
	// 4. PHYSICAL HOG-BRISTLE OIL BRUSHSTROKE RASTERIZER (drawOilStroke)
	// Rich chunky bristle tracks, organic feathered tips, double-loaded marbling & 2.5D relief
	// =========================================================================
	drawOilStroke := func(
		cx, cy, length, halfWidth, theta, curvature, opacity, heightScale, dryBrush, wetPickup float64,
		r1, g1, b1, r2, g2, b2 float64,
		strokeSeed uint64,
	) {
		halfLen := 0.5 * length
		if halfLen < 1.5 || halfWidth < 0.9 {
			return
		}

		cosT := math.Cos(theta)
		sinT := math.Sin(theta)
		nx := -sinT
		ny := cosT

		arcMargin := math.Abs(curvature)*halfLen*0.85 + 2.5
		extX := math.Abs(cosT)*halfLen + math.Abs(nx)*(halfWidth+arcMargin) + 2.5
		extY := math.Abs(sinT)*halfLen + math.Abs(ny)*(halfWidth+arcMargin) + 2.5

		minX := common.ConstrainInt(int(math.Floor(cx-extX)), 0, w-1)
		maxX := common.ConstrainInt(int(math.Ceil(cx+extX)), 0, w-1)
		minY := common.ConstrainInt(int(math.Floor(cy-extY)), 0, h-1)
		maxY := common.ConstrainInt(int(math.Ceil(cy+extY)), 0, h-1)
		if minX >= maxX || minY >= maxY {
			return
		}

		// Subtle wet-into-wet color harmony with underlying paint
		if wetPickup > 0.005 {
			centerPx := common.ConstrainInt(int(cx), 0, w-1)
			centerPy := common.ConstrainInt(int(cy), 0, h-1)
			cIdx := centerPy*w + centerPx
			underR := bufR[cIdx]
			underG := bufG[cIdx]
			underB := bufB[cIdx]
			r1 = r1*(1.0-wetPickup) + underR*wetPickup
			g1 = g1*(1.0-wetPickup) + underG*wetPickup
			b1 = b1*(1.0-wetPickup) + underB*wetPickup
			wp2 := wetPickup * 0.65
			r2 = r2*(1.0-wp2) + underR*wp2
			g2 = g2*(1.0-wp2) + underG*wp2
			b2 = b2*(1.0-wp2) + underB*wp2
		}

		// Expressive chunky hog-bristle frequency (visible combed oil ridges at 600x600!)
		sState := strokeSeed
		phaseFine1 := monetRand01(&sState) * 2.0 * math.Pi
		phaseFine2 := monetRand01(&sState) * 2.0 * math.Pi
		phaseBundle := monetRand01(&sState) * 2.0 * math.Pi
		streakBias := -0.30 + 0.60*monetRand01(&sState)
		freqFine := 8.5 + 5.5*monetRand01(&sState) // 8.5..14 tactile visible hog-bristle tracks

		invHalfLen := 1.0 / halfLen
		invHalfWidth := 1.0 / halfWidth

		for py := minY; py <= maxY; py++ {
			dy := float64(py) - cy
			rowIdx := py * w
			for px := minX; px <= maxX; px++ {
				dx := float64(px) - cx

				s := dx*cosT + dy*sinT
				u := s * invHalfLen
				if u < -1.06 || u > 1.08 {
					continue
				}

				// Sweeping organic curved centerline
				arcOffset := curvature * halfLen * (u*u - 0.33)
				d := dx*nx + dy*ny - arcOffset

				// Painterly brush pressure swell & slight taper at entry/exit
				widthTaper := 1.0 - 0.24*common.Smoothstep(-0.35, -1.0, u) + 0.12*common.Smoothstep(0.25, 0.92, u)
				v := d * invHalfWidth / math.Max(widthTaper, 0.35)
				absV := math.Abs(v)
				if absV > 1.08 {
					continue
				}

				// Multi-frequency hog-bristle hair tracks with gentle flow drift
				vDrift := v + 0.055*math.Sin(u*2.6+phaseBundle)
				bristleFine := 0.5 + 0.34*math.Sin(vDrift*freqFine*math.Pi+phaseFine1) +
					0.16*math.Cos(vDrift*(freqFine*1.58)*math.Pi+phaseFine2+u*1.4)
				bristleBundle := 0.5 + 0.36*math.Sin(vDrift*3.2*math.Pi+phaseBundle) +
					0.14*math.Sin(vDrift*6.4*math.Pi-phaseFine1)
				bristleProfile := 0.56*bristleFine + 0.44*bristleBundle

				// Organic rounded filbert tip & feathered split-bristle dry tail (zero geometric pills!)
				tipLimit := -1.0 + 0.26*absV*absV + 0.08*(1.0-bristleBundle)
				tailSplit := 1.02 - (0.44*dryBrush+0.14)*(1.0-bristleProfile) - 0.16*absV*absV
				if u < tipLimit || u > tailSplit {
					continue
				}

				envU := common.Smoothstep(tipLimit, tipLimit+0.22, u) *
					(1.0 - common.Smoothstep(tailSplit-0.30, tailSplit, u))

				edgeLimit := 0.96 + 0.10*(bristleBundle-0.5)
				if absV > edgeLimit {
					continue
				}
				envV := 1.0 - common.Smoothstep(edgeLimit-0.26, edgeLimit, absV)

				idx := rowIdx + px

				// Dry-brush canvas-tooth grazing toward tail and bristle fringes
				tailDryZone := common.Smoothstep(0.22, 0.92, u)
				edgeDryZone := common.Smoothstep(0.62, 0.96, absV)
				dryFactor := dryBrush * math.Max(tailDryZone, 0.72*edgeDryZone)
				toothGate := 1.0
				if dryFactor > 0.01 {
					toothVal := linenTooth[idx]
					thresh := 0.44 * dryFactor
					toothGate = common.Smoothstep(thresh-0.12, thresh+0.25, toothVal+0.26*(bristleProfile-0.5))
				}

				alpha := opacity * envU * envV * toothGate * (0.72 + 0.28*bristleProfile)
				if alpha <= 0.004 {
					continue
				}
				if alpha > 0.98 {
					alpha = 0.98
				}

				// Double-loaded brush chromatic streaking across bristle bundles
				streakMix := common.Clamp01(0.5 + 0.46*math.Sin(vDrift*2.4*math.Pi+streakBias*4.2) +
					0.26*(bristleBundle-0.5) + 0.14*u)
				sr := r1 + (r2-r1)*streakMix
				sg := g1 + (g2-g1)*streakMix
				sb := b1 + (b2-b1)*streakMix

				// Subtle ridge-crest vs groove richness
				ridgeBoost := 1.0 + 0.09*(bristleFine-0.5)*heightScale
				sr *= ridgeBoost
				sg *= ridgeBoost
				sb *= ridgeBoost

				invA := 1.0 - alpha
				bufR[idx] = bufR[idx]*invA + sr*alpha
				bufG[idx] = bufG[idx]*invA + sg*alpha
				bufB[idx] = bufB[idx]*invA + sb*alpha

				// Physical 2.5D Impasto Heightfield Accumulation:
				// Push-out lateral paint bead lip + buttery start crest + combed bristle grooves
				edgeLipDelta := (absV - 0.78) / 0.16
				edgeLip := 0.56 * math.Exp(-edgeLipDelta*edgeLipDelta)
				dabCrest := 0.42 * math.Exp(-math.Pow((u+0.22)/0.56, 2.0))
				bristleRelief := 0.65*bristleFine + 0.35*bristleBundle

				dh := heightScale * envU * toothGate * (0.48*bristleRelief*envV + edgeLip + dabCrest*envV)
				bufH[idx] = bufH[idx]*0.78 + dh
			}
		}
	}

	// =========================================================================
	// 5. FOUR EXPRESSIVE IMPRESSIONIST PAINTING PASSES (BACK-TO-FRONT BUILD-UP)
	// =========================================================================
	totalStrokes := m.strokes
	nLayer1 := int(float64(totalStrokes) * 0.16)          // ~16%: Broad Sweeping Atmospheric Oil Under-Glazes
	nLayer2 := int(float64(totalStrokes) * 0.50)          // ~50%: Expressive Curvilinear Broken-Color Oil Brushwork
	nLayer3 := int(float64(totalStrokes) * 0.14)          // ~14%: Sweeping Diagonal Sunbeam & Willow-Mist Reflections
	nLayer4 := totalStrokes - nLayer1 - nLayer2 - nLayer3 // ~20%: Thick Buttery Sunlit Impasto Highlights & Jewel Accents

	baseSeed := uint64(seed)

	// -------------------------------------------------------------------------
	// LAYER 1: Broad Sweeping Atmospheric Oil Glazes (Full lush coverage)
	// -------------------------------------------------------------------------
	grid1 := int(math.Sqrt(float64(nLayer1)) + 0.5)
	if grid1 < 6 {
		grid1 = 6
	}
	for i := 0; i < nLayer1; i++ {
		st := monetHash64(baseSeed ^ uint64(100000+i*17))
		gx := i % grid1
		gy := i / grid1
		ux := common.Clamp01((float64(gx) + 0.12 + 0.76*monetRand01(&st)) / float64(grid1))
		uy := common.Clamp01((float64(gy) + 0.12 + 0.76*monetRand01(&st)) / float64(grid1))

		lightVal, tempBias, flowAngle := evalLightField(ux, uy)
		r1, g1, b1, r2, g2, b2 := sampleImpressionistPigments(ux, uy, lightVal, tempBias, 1, &st)

		length := (68.0 + 78.0*monetRand01(&st)) * scale
		halfWidth := (12.0 + 13.0*monetRand01(&st)) * scale
		theta := flowAngle + (-0.38 + 0.76*monetRand01(&st))
		curvature := -0.32 + 0.64*monetRand01(&st)
		opacity := 0.58 + 0.24*monetRand01(&st)
		heightScale := 0.30 * impastoStrength
		dryBrush := 0.28 + 0.28*monetRand01(&st)

		drawOilStroke(
			ux*fw, uy*fh, length, halfWidth, theta, curvature, opacity, heightScale, dryBrush, 0.18,
			r1, g1, b1, r2, g2, b2, st,
		)
	}

	// -------------------------------------------------------------------------
	// LAYER 2: Expressive Curvilinear Broken-Color Oil Brushstrokes (Monet Taches)
	// Varied gestures, lengths, and swirling light currents (zero plaid grid!)
	// -------------------------------------------------------------------------
	for i := 0; i < nLayer2; i++ {
		st := monetHash64(baseSeed ^ uint64(200000+i*31))
		ux := monetRand01(&st)
		uy := monetRand01(&st)

		phaseOff := 2.0 * math.Pi * monetRand01(&st)
		shimmerDx := 3.6 * scale * math.Cos(phi+phaseOff)
		shimmerDy := 2.2 * scale * math.Sin(phi+phaseOff)

		lightVal, tempBias, flowAngle := evalLightField(ux, uy)
		r1, g1, b1, r2, g2, b2 := sampleImpressionistPigments(ux, uy, lightVal, tempBias, 2, &st)

		// Dynamic painterly gesture variety: mix lyrical sweeping oil strokes with expressive broken-color taches
		gestureMix := monetRand01(&st)
		var length, halfWidth float64
		if gestureMix < 0.32 {
			length = (48.0 + 44.0*monetRand01(&st)) * scale
			halfWidth = (7.2 + 6.2*monetRand01(&st)) * scale
		} else {
			length = (24.0 + 30.0*monetRand01(&st)) * scale
			halfWidth = (4.6 + 5.0*monetRand01(&st)) * scale
		}
		theta := flowAngle + (-0.22 + 0.44*monetRand01(&st)) + 0.04*math.Sin(phi+phaseOff)
		curvature := -0.18 + 0.36*monetRand01(&st)
		opacity := 0.74 + 0.20*monetRand01(&st)
		heightScale := (0.58 + 0.34*lightVal) * impastoStrength
		dryBrush := 0.24 + 0.28*monetRand01(&st)

		drawOilStroke(
			ux*fw+shimmerDx, uy*fh+shimmerDy, length, halfWidth, theta, curvature, opacity, heightScale, dryBrush, 0.12,
			r1, g1, b1, r2, g2, b2, st,
		)
	}

	// -------------------------------------------------------------------------
	// LAYER 3: Sweeping Diagonal Sunbeam & Cascading Willow-Reflection Veils
	// -------------------------------------------------------------------------
	for i := 0; i < nLayer3; i++ {
		st := monetHash64(baseSeed ^ uint64(300000+i*43))
		ux := monetRand01(&st)
		uy := monetRand01(&st)
		lightVal, tempBias, _ := evalLightField(ux, uy)

		r1, g1, b1, r2, g2, b2 := sampleImpressionistPigments(ux, uy, lightVal, tempBias, 3, &st)

		phaseOff := 2.0 * math.Pi * monetRand01(&st)
		swayDx := 2.8 * scale * math.Sin(phi+phaseOff)
		swayDy := 1.8 * scale * math.Cos(phi+phaseOff)

		length := (52.0 + 60.0*monetRand01(&st)) * scale
		halfWidth := (4.2 + 4.8*monetRand01(&st)) * scale
		baseDiag := 1.88 + 0.16*ne.Perlin2D(ux*2.2, uy*2.2)
		theta := baseDiag + (-0.18 + 0.36*monetRand01(&st)) + 0.04*math.Cos(phi+phaseOff)
		curvature := -0.16 + 0.32*monetRand01(&st)
		opacity := 0.32 + 0.22*monetRand01(&st)
		heightScale := 0.38 * impastoStrength
		dryBrush := 0.45 + 0.30*monetRand01(&st)

		drawOilStroke(
			ux*fw+swayDx, uy*fh+swayDy, length, halfWidth, theta, curvature, opacity, heightScale, dryBrush, 0.16,
			r1, g1, b1, r2, g2, b2, st,
		)
	}

	// -------------------------------------------------------------------------
	// LAYER 4: Thick Buttery Sunlit Impasto Highlights & Luminous Water-Shimmer Dabs
	// -------------------------------------------------------------------------
	for i := 0; i < nLayer4; i++ {
		st := monetHash64(baseSeed ^ uint64(400000+i*59))

		// 84% concentrated along the radiant golden-rose sunlight corridor; 16% cool twilight water glints
		var bestUx, bestUy, bestLight, bestTemp, bestFlow float64
		if monetRand01(&st) < 0.84 {
			bestUx, bestUy = monetRand01(&st), monetRand01(&st)
			bestLight, bestTemp, bestFlow = evalLightField(bestUx, bestUy)
			for try := 0; try < 4; try++ {
				candUx := monetRand01(&st)
				candUy := monetRand01(&st)
				cLight, cTemp, cFlow := evalLightField(candUx, candUy)
				if cLight > bestLight {
					bestUx, bestUy = candUx, candUy
					bestLight, bestTemp, bestFlow = cLight, cTemp, cFlow
				}
			}
		} else {
			bestUx, bestUy = monetRand01(&st), monetRand01(&st)
			bestLight, bestTemp, bestFlow = evalLightField(bestUx, bestUy)
		}

		r1, g1, b1, r2, g2, b2 := sampleImpressionistPigments(bestUx, bestUy, bestLight, bestTemp, 4, &st)

		phaseOff := 2.0 * math.Pi * monetRand01(&st)
		shimmerDx := 4.0 * scale * math.Cos(phi+phaseOff)
		shimmerDy := 2.2 * scale * math.Sin(phi+phaseOff)
		sparkleWave := 0.5 + 0.5*math.Cos(phi+phaseOff)

		// Expressive creamy loaded-brush highlights flowing harmoniously with the water shimmer
		length := (18.0 + 28.0*monetRand01(&st)) * scale
		halfWidth := (4.0 + 5.2*monetRand01(&st)) * scale
		theta := bestFlow + (-0.22 + 0.44*monetRand01(&st)) + 0.05*math.Sin(phi+phaseOff)
		curvature := -0.18 + 0.36*monetRand01(&st)
		opacity := 0.82 + 0.14*sparkleWave
		heightScale := (1.08 + 0.52*sparkleWave) * impastoStrength
		dryBrush := 0.18 + 0.22*monetRand01(&st)

		drawOilStroke(
			bestUx*fw+shimmerDx, bestUy*fh+shimmerDy, length, halfWidth, theta, curvature, opacity, heightScale, dryBrush, 0.08,
			r1, g1, b1, r2, g2, b2, st,
		)
	}

	// =========================================================================
	// 6. MUSEUM GALLERY RAKING-LIGHT 2.5D OIL SURFACE SHADING & GOLDEN GLOW
	// =========================================================================
	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// Upper-left warm museum spotlight direction
	lx, ly, lz := -0.58, -0.62, 0.52877
	hx, hy, hz := -0.34, -0.36, 0.86856

	coolShadowR, coolShadowG, coolShadowB, _ := render.ColorToLinearRGB(deepAubergine)
	warmSpecR, warmSpecG, warmSpecB, _ := render.ColorToLinearRGB(titaniumSunCream)
	sunHaloR, sunHaloG, sunHaloB, _ := render.ColorToLinearRGB(cadmiumGold)

	for wid := 0; wid < nWorkers; wid++ {
		y0 := wid * rowsPerWorker
		y1 := y0 + rowsPerWorker
		if y1 > h {
			y1 = h
		}
		if y0 >= y1 {
			continue
		}
		wg.Add(1)
		go func(yStart, yEnd int) {
			defer wg.Done()
			bumpScale := 2.65 * impastoStrength / math.Max(scale, 0.5)
			for py := yStart; py < yEnd; py++ {
				pyUp := py - 1
				if pyUp < 0 {
					pyUp = 0
				}
				pyDn := py + 1
				if pyDn >= h {
					pyDn = h - 1
				}
				uy := float64(py) / fh
				rowIdx := py * w
				for px := 0; px < w; px++ {
					pxLt := px - 1
					if pxLt < 0 {
						pxLt = 0
					}
					pxRt := px + 1
					if pxRt >= w {
						pxRt = w - 1
					}
					ux := float64(px) / fw
					idx := rowIdx + px

					dhdx := (bufH[py*w+pxRt] - bufH[py*w+pxLt]) * 0.5 * bumpScale
					dhdy := (bufH[pyDn*w+px] - bufH[pyUp*w+px]) * 0.5 * bumpScale

					nx := -dhdx
					ny := -dhdy
					nz := 1.0
					invNorm := 1.0 / math.Sqrt(nx*nx+ny*ny+nz*nz)
					nx *= invNorm
					ny *= invNorm
					nz *= invNorm

					ndotl := nx*lx + ny*ly + nz*lz
					slopeDiff := ndotl - lz

					r := bufR[idx]
					g := bufG[idx]
					b := bufB[idx]

					if slopeDiff >= 0 {
						// Creamy sun-facing impasto ridge catchlight + subtle linseed-oil sheen
						ndoth := math.Max(0.0, nx*hx+ny*hy+nz*hz)
						oilSheen := math.Pow(ndoth, 20.0) * common.Clamp01(bufH[idx]*1.35)
						warmLift := 1.0 + 0.42*slopeDiff
						r = r*warmLift + warmSpecR*oilSheen*0.24
						g = g*warmLift + warmSpecG*oilSheen*0.22
						b = b*warmLift + warmSpecB*oilSheen*0.18
					} else {
						// Deep violet-indigo micro-shadow tucked into bristle valleys (never black!)
						coolShade := common.Clamp01(-slopeDiff * 0.58)
						r = r*(1.0-coolShade*0.48) + coolShadowR*coolShade*0.16
						g = g*(1.0-coolShade*0.46) + coolShadowG*coolShade*0.16
						b = b*(1.0-coolShade*0.36) + coolShadowB*coolShade*0.22
					}

					// Gentle Impressionist sunlit atmospheric bloom emanating from the golden-hour focal heart
					dxGlow := (ux - (0.60 + 0.012*cosPhi)) / 0.36
					dyGlow := (uy - (0.32 + 0.010*sinPhi)) / 0.30
					atmoGlow := 0.065 * math.Exp(-0.5*(dxGlow*dxGlow+dyGlow*dyGlow)) * common.Constrain(warmth, 0.5, 1.5)
					r += sunHaloR * atmoGlow
					g += sunHaloG * atmoGlow
					b += sunHaloB * atmoGlow

					// Rich museum gallery edge framing + gentle chromatic depth lift
					dxC := (ux - 0.5) * 1.40
					dyC := (uy - 0.5) * 1.40
					vig := 1.0 - 0.14*common.Smoothstep(0.40, 1.25, dxC*dxC+dyC*dyC)

					r *= vig
					g *= vig
					b *= vig

					// Soft highlight shoulder roll-off preserving lush saturated Impressionist color
					r = r / (1.0 + 0.10*r) * 1.08
					g = g / (1.0 + 0.10*g) * 1.08
					b = b / (1.0 + 0.10*b) * 1.08

					rc.SetPixelLinear(
						px, py,
						common.Clamp01(r),
						common.Clamp01(g),
						common.Clamp01(b),
						1.0,
					)
				}
			}
		}(y0, y1)
	}
	wg.Wait()

	c.MergeRenderCanvas(rc)
}
