package arts

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/jdxyw/generativeart"
	"github.com/jdxyw/generativeart/common"
	"github.com/jdxyw/generativeart/render"
)

type pointillistLandscape struct {
	dabs        int
	dabScale    float64
	divisionMix float64
}

// NewPointillistLandscape returns a PointillistLandscape generator that synthesizes
// an Abstract Swirling Perlin Curl & Spiral-Arabesque Optical Pointillist Tapestry
// (抽象双涡旋与阿拉伯藤蔓分色点彩织锦, inspired by Paul Signac's Opus 217 & Orphism):
// 8,200 directional 3D pillowed oval oil/mosaic dabs chained along evenly-spaced
// streamlines of a coupled 3-vortex Perlin curl field over a deep velvety midnight-indigo
// ground, using juxtaposed pure Klimt/Persian jewel pigments for optical color mixing.
func NewPointillistLandscape(dabs int, dabScale, divisionMix float64) *pointillistLandscape {
	if dabs <= 0 {
		dabs = 8200
	}
	if dabScale <= 0 {
		dabScale = 1.0
	}
	if divisionMix <= 0 {
		divisionMix = 1.0
	}
	return &pointillistLandscape{
		dabs:        common.ConstrainInt(dabs, 3000, 16000),
		dabScale:    common.Constrain(dabScale, 0.6, 1.8),
		divisionMix: common.Constrain(divisionMix, 0.3, 1.8),
	}
}

// Generative renders the static PointillistLandscape composition.
func (pl *pointillistLandscape) Generative(c *generativeart.Canva) {
	pl.GenerativeFrame(c, 0, 1, 0.0)
}

type pointDab struct {
	cx, cy     float64
	cosA, sinA float64
	rx, ry     float64
	colCore    color.RGBA
	colRim     color.RGBA
	colGlint   color.RGBA
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping PointillistLandscape animation.
func (pl *pointillistLandscape) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	minDim := math.Min(fw, fh)
	scale := (minDim / 600.0) * pl.dabScale
	phi := 2.0 * math.Pi * phase

	seed := c.Seed()
	if seed == 0 {
		seed = 20263402
	}
	rng := rand.New(rand.NewSource(seed))
	ne := common.NewNoiseEngine(seed)

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. DEEP VELVETY NOCTURNE INDIGO-OBSIDIAN GROUND (MAKES JEWEL DABS GLOW!)
	// =========================================================================
	for y := 0; y < h; y++ {
		uy := float64(y) / fh
		for x := 0; x < w; x++ {
			ux := float64(x) / fw
			rDist := math.Hypot(ux-0.5, uy-0.5) * 1.35
			bg := render.LerpOklab(
				color.RGBA{R: 20, G: 26, B: 52, A: 255},
				color.RGBA{R: 9, G: 12, B: 26, A: 255},
				common.Clamp01(rDist),
			)
			grain := 0.015 * ne.Perlin2D(float64(x)*0.4, float64(y)*0.4)
			rL, gL, bL, _ := render.ColorToLinearRGB(bg)
			rc.SetPixelLinear(x, y, common.Clamp01(rL+grain), common.Clamp01(gL+grain), common.Clamp01(bL+grain), 1.0)
		}
	}

	// =========================================================================
	// 2. KLIMT / SIGNAC OPUS-217 JEWEL-TONE DIVISIONIST PALETTE
	// =========================================================================
	palGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Dunhuang,
		color.RGBA{R: 255, G: 214, B: 64, A: 255},  // 0.00: Imperial 24K Gold Leaf
		color.RGBA{R: 246, G: 122, B: 48, A: 255},  // 0.14: Sunset Amber-Tangerine
		color.RGBA{R: 222, G: 48, B: 68, A: 255},   // 0.28: Venetian Cinnabar-Rose
		color.RGBA{R: 158, G: 42, B: 138, A: 255},  // 0.42: Byzantium Orchid-Amethyst
		color.RGBA{R: 48, G: 78, B: 178, A: 255},   // 0.56: Royal Cobalt-Sapphire
		color.RGBA{R: 22, G: 158, B: 168, A: 255},  // 0.70: Kingfisher Cyan-Turquoise
		color.RGBA{R: 48, G: 186, B: 132, A: 255},  // 0.85: Celadon Emerald-Malachite
		color.RGBA{R: 255, G: 238, B: 148, A: 255}, // 0.94: Champagne Starlight Gold
		color.RGBA{R: 255, G: 214, B: 64, A: 255},
	)

	// 3 Coupled Harmonic Spiral Vortex Centers (Golden-Ratio Triangle Layout)
	vortices := [3]struct {
		cx, cy float64
		rad    float64
		spin   float64
		hue0   float64
	}{
		{0.28, 0.32, 0.34, +1.0, 0.08}, // Upper-Left: Solar Gold, Tangerine & Cinnabar Vortex
		{0.72, 0.68, 0.36, -1.0, 0.68}, // Lower-Right: Kingfisher Turquoise, Emerald & Cobalt Vortex
		{0.70, 0.25, 0.26, +1.0, 0.36}, // Upper-Right: Amethyst, Rose & Champagne Vortex
	}

	loopX := 0.28 * (math.Cos(phi) - 1.0)
	loopY := 0.28 * math.Sin(phi)

	// Smooth Abstract Arabesque Vector Field & Color Potential
	evalArabesqueField := func(px, py float64) (vx, vy, hue, vortexProx float64) {
		ux, uy := px/fw, py/fh
		curl := ne.Curl2DAnalytical(ux*1.25+1.4+loopX*0.35, uy*1.25-0.9+loopY*0.35, 3)
		vx = 0.38*curl.X + 0.22*math.Cos((ux-uy)*math.Pi*1.5)
		vy = 0.38*curl.Y + 0.22*math.Sin((ux+uy)*math.Pi*1.5)

		w1 := ne.Perlin2D(ux*1.6-1.1+loopX*0.25, uy*1.6+1.7+loopY*0.25)
		hue = math.Mod(0.48*ux+0.42*(1.0-uy)+0.24*w1+10.0, 1.0)
		bestProx := 0.0

		for _, vt := range vortices {
			dx := ux - vt.cx
			dy := uy - vt.cy
			r := math.Hypot(dx, dy)
			wV := math.Exp(-(r * r) / (vt.rad * vt.rad))
			if wV > bestProx {
				bestProx = wV
			}
			// Logarithmic spiral tangent vector around vortex (vt.cx, vt.cy)
			th := math.Atan2(dy, dx)
			// Spiral inward/outward angle (76 degrees from radial = graceful spiral arms!)
			spiralAng := th + vt.spin*1.32
			vx += math.Cos(spiralAng) * wV * 1.65
			vy += math.Sin(spiralAng) * wV * 1.65

			// Spiral wave hue modulation around each vortex
			spiralHue := math.Mod(vt.hue0+0.38*(r/vt.rad)+0.08*math.Sin(3.0*th-vt.spin*phi)+10.0, 1.0)
			hue = hue*(1.0-wV*0.75) + spiralHue*(wV*0.75)
		}

		vLen := math.Hypot(vx, vy)
		if vLen > 1e-6 {
			vx, vy = vx/vLen, vy/vLen
		} else {
			vx, vy = 1.0, 0.0
		}
		return vx, vy, math.Mod(hue+10.0, 1.0), bestProx
	}

	// =========================================================================
	// 3. TRACE STREAMLINE-CHAINED POINTILLIST DABS (SIGNAC / MOSAIC COURSES!)
	// =========================================================================
	// Instead of a rigid square grid, we trace non-colliding streamline chains
	// and place oval dabs end-to-end along each curving streamline course!
	cellSize := 3.5 * scale
	if cellSize < 2.0 {
		cellSize = 2.0
	}
	gw := int(math.Ceil(fw/cellSize)) + 2
	gh := int(math.Ceil(fh/cellSize)) + 2
	occupied := make([]bool, gw*gh)

	isClear := func(x, y, rad float64) bool {
		if x < -rad || x > fw+rad || y < -rad || y > fh+rad {
			return false
		}
		gx0 := common.MaxInt(0, int((x-rad)/cellSize))
		gx1 := common.MinInt(gw-1, int((x+rad)/cellSize))
		gy0 := common.MaxInt(0, int((y-rad)/cellSize))
		gy1 := common.MinInt(gh-1, int((y+rad)/cellSize))
		r2 := rad * rad
		for gy := gy0; gy <= gy1; gy++ {
			cy := (float64(gy) + 0.5) * cellSize
			for gx := gx0; gx <= gx1; gx++ {
				cx := (float64(gx) + 0.5) * cellSize
				if (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r2 && occupied[gy*gw+gx] {
					return false
				}
			}
		}
		return true
	}

	markOccupied := func(x, y, rad float64) {
		gx0 := common.MaxInt(0, int((x-rad)/cellSize))
		gx1 := common.MinInt(gw-1, int((x+rad)/cellSize))
		gy0 := common.MaxInt(0, int((y-rad)/cellSize))
		gy1 := common.MinInt(gh-1, int((y+rad)/cellSize))
		r2 := rad * rad
		for gy := gy0; gy <= gy1; gy++ {
			cy := (float64(gy) + 0.5) * cellSize
			for gx := gx0; gx <= gx1; gx++ {
				cx := (float64(gx) + 0.5) * cellSize
				if (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r2 {
					occupied[gy*gw+gx] = true
				}
			}
		}
	}

	divSpread := 0.085 * pl.divisionMix
	dabs := make([]pointDab, 0, pl.dabs)

	// Seed streamline chains on a jittered grid so the entire canvas is evenly & densely tiled
	seedCols := 48
	seedRows := 48
	for sr := 0; sr < seedRows; sr++ {
		for sc := 0; sc < seedCols; sc++ {
			sx := (float64(sc) + 0.15 + 0.70*rng.Float64()) * (fw / float64(seedCols))
			sy := (float64(sr) + 0.15 + 0.70*rng.Float64()) * (fh / float64(seedRows))

			chainID := sr*seedCols + sc
			curX, curY := sx, sy

			// Trace up to 14 dabs end-to-end along this streamline chain!
			for step := 0; step < 14; step++ {
				vx, vy, baseHue, vProx := evalArabesqueField(curX, curY)

				// Slightly smaller, tighter jewel dabs inside vortex eyes; bold expressive dabs in outer streams
				sizeMod := 1.12 - 0.28*vProx
				rx := (4.8 + 1.2*rng.Float64()) * sizeMod * scale
				ry := (2.8 + 0.65*rng.Float64()) * sizeMod * scale
				clearance := ry * 1.32

				if !isClear(curX, curY, clearance) {
					break
				}
				markOccupied(curX, curY, clearance)

				// Optical Divisionism: alternate pure complementary/analogous jewel pigments along & across chains!
				divShift := 0.0
				rem := (chainID + step) % 3
				if rem == 1 {
					divShift = divSpread
				} else if rem == 2 {
					divShift = -divSpread
				}
				finalHue := math.Mod(baseHue+divShift+(rng.Float64()-0.5)*0.03+10.0, 1.0)
				colCore := palGrad.SampleOklab(finalHue)
				if vProx > 0.68 && step%2 == 0 {
					// Luminous champagne-gold & pearl accents swirling into the vortex cores!
					colCore = render.LerpOklab(colCore, color.RGBA{R: 255, G: 248, B: 204, A: 255}, (vProx-0.68)*1.6)
				}
				colRim := render.LerpOklab(colCore, color.RGBA{R: 8, G: 10, B: 26, A: 255}, 0.52)
				colGlint := render.LerpOklab(colCore, color.RGBA{R: 255, G: 250, B: 228, A: 255}, 0.58)

				// Seamless 360-degree travelling wave motion along the streamline chain (0 at phi=0!)
				phaseDab := float64(step)*0.55 + float64(chainID%7)*0.9
				motionPx := 3.8 * scale * (math.Sin(phi-phaseDab) - math.Sin(-phaseDab))
				drawX := curX + vx*motionPx
				drawY := curY + vy*motionPx

				dabs = append(dabs, pointDab{
					cx:       drawX,
					cy:       drawY,
					cosA:     vx,
					sinA:     vy,
					rx:       rx,
					ry:       ry,
					colCore:  colCore,
					colRim:   colRim,
					colGlint: colGlint,
				})

				// Advance to the next dab position along the streamline course
				stepDist := rx*2.15 + 1.2*scale
				midX := curX + 0.5*stepDist*vx
				midY := curY + 0.5*stepDist*vy
				mvx, mvy, _, _ := evalArabesqueField(midX, midY)
				curX += stepDist * mvx
				curY += stepDist * mvy
			}
		}
	}

	// =========================================================================
	// 4. RASTERIZE 3D PILLOWED POINTILLIST JEWEL DABS WITH DROP SHADOWS
	// =========================================================================
	shadowCol := color.RGBA{R: 5, G: 7, B: 18, A: 255}
	for _, db := range dabs {
		radMax := math.Max(db.rx, db.ry) + 2.5*scale
		minX := common.ConstrainInt(int(math.Floor(db.cx-radMax)), 0, w-1)
		maxX := common.ConstrainInt(int(math.Ceil(db.cx+radMax)), 0, w-1)
		minY := common.ConstrainInt(int(math.Floor(db.cy-radMax)), 0, h-1)
		maxY := common.ConstrainInt(int(math.Ceil(db.cy+radMax)), 0, h-1)

		for py := minY; py <= maxY; py++ {
			fy := float64(py) + 0.5
			dy := fy - db.cy
			for px := minX; px <= maxX; px++ {
				fx := float64(px) + 0.5
				dx := fx - db.cx

				// Soft 3D drop shadow offset (+1.1, +1.3) onto the midnight-indigo ground
				sdx, sdy := dx-1.1*scale, dy-1.3*scale
				su := (sdx*db.cosA + sdy*db.sinA) / db.rx
				sv := (-sdx*db.sinA + sdy*db.cosA) / db.ry
				sNorm := math.Pow(math.Abs(su), 2.3) + math.Pow(math.Abs(sv), 2.3)
				if sNorm < 1.20 {
					sCov := common.Smoothstep(1.20, 0.65, sNorm)
					rc.BlendPixel(px, py, shadowCol, sCov*0.42)
				}

				u := (dx*db.cosA + dy*db.sinA) / db.rx
				v := (-dx*db.sinA + dy*db.cosA) / db.ry
				dNorm := math.Pow(math.Abs(u), 2.3) + math.Pow(math.Abs(v), 2.3)
				if dNorm > 1.12 {
					continue
				}
				cov := common.Smoothstep(1.12, 0.70, dNorm)

				// 3D domed impasto cushion normal + fine brush-tuft ridge inside each dab
				domeH := math.Sqrt(math.Max(0.0, 1.0-0.75*dNorm))
				lightDot := (-0.52*dx - 0.62*dy) / math.Max(1.0, db.rx)
				tuft := 0.14 * math.Sin(v*math.Pi*4.5)
				shade := lightDot + tuft + 0.22*(domeH-0.5)

				var dabCol color.RGBA
				if shade > 0.05 {
					dabCol = render.LerpOklab(db.colCore, db.colGlint, common.Clamp01(shade*1.15))
				} else {
					dabCol = render.LerpOklab(db.colCore, db.colRim, common.Clamp01(-shade*1.15))
				}
				rc.BlendPixel(px, py, dabCol, cov*0.96)
			}
		}
	}

	c.MergeRenderCanvas(rc)
}
