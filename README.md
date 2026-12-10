# generativeart

[![Go](https://github.com/jdxyw/generativeart/actions/workflows/go.yml/badge.svg)](https://github.com/jdxyw/generativeart/actions/workflows/go.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/jdxyw/generativeart)](https://goreportcard.com/report/github.com/jdxyw/generativeart)
[![GitHub license](https://img.shields.io/badge/license-MIT-blue.svg)](https://raw.githubusercontent.com/jdxyw/generativeart/master/LICENSE)

`generativeart` is a pure-`Go` generative art engine and algorithm collection supporting **205 generative art types** across 1200×1200 Ultra-HD 3D Thin-Lens Raymarched Baroque Fractal Macro-Sculptures (`VelvetGarnetFiligree`, `BaroqueNautilusCinnabar`, `TriplexAmethystCoral`, `JuliabulbMalachiteGilt`, `MandelbulbBaroquePlumes`), Wassily Kandinsky & Hilma af Klint Bauhaus Gouache & Ink Paper Compositions (`KandinskySymphony`, `KandinskyCirclesInCircle`, `BauhausYellowRedBlue`, `KlintBauhausAltarpiece`), Claude Monet Light & Shadow Oil Brushstroke Impressionism (`MonetLightImpression`), 64-Bit Linear HDR Dark-Field Silica Radiolaria & Curl-Flow Silk-Smoke Veils (`HaeckelRadiolaria`, `FluidSmokeVeils`), Organic Turing-Coral Mokuhanga Lithography, Paul Klee Tunisian Gouache Mosaics & 64-Bit HDR Chaotic Silk Caustics (`CoralMeanderLitho`, `KleeMosaicBlocks`, `AttractorSilkCaustics`), Op-Art Silkscreen & Op-Kinetic Abstraction (`SwissGridInterference`, `EscherImpossibleRibbon`, `HyperbolicMoireFan`, `BridgetRileyCurrent`, `OpArtBlazeVortex`, `OpArtChevronLabyrinth`, `KineticMoireLoom`), 3D 4-sub-layer flat-chisel & palette-knife oil impasto (`PaletteKnifeImpasto`, `ImpastoLotusBloom`, `ImpastoAlpineCrest`, `ImpastoPhoenixPlume`), 3D Japanese Kumiko Hinoki woodwork lattices (`KumikoLantern`), Generative Constructivism (`ConstructivistLoom`, `ConstructivistEclipse`, `ConstructivistOrigami`), abstract swirling arabesque Divisionist pointillism, 3D Voronoi Kintsugi fortification-agate plates, true 3D over-under triaxial Kagome silk-brocade weaves, conformal logarithmic-spiral Nautilus chambers, 3D Perlin shadow-box paper-cut scrolls, Taiji dual-sanctuary S-bridges, winding Shanshui river canyons, gilded silk-brocade reliefs & wind-combed dunes (`PaletteKnifeImpasto`, `PointillistLandscape`, `KintsugiGeode`, `KagomeSilkWeave`, `NautilusChamberScroll`, `PerlinYinYangVortex`, `PerlinShanshuiScroll`, `PerlinCanyonArch`, `PerlinBrocadeFan`, `PerlinBraidedRibbons`, `PerlinImpastoSwirl`, `PerlinPlumeTapestry`, `PerlinVelvetDunes`), M.C. Escher isohedral & conformal spiral metamorphosis woodcuts (*Day and Night*, *Path of Life / Whirlpools*, *Metamorphosis*), Descartes-Soddy Apollonian sphere packings, 10-fold Penrose P3 quasicrystal cloisonné medallions, 3D Alhambra Muqarnas honeycomb stalactite domes, Brazilian fortification agate geodes, Imperial Fabergé guilloché enamels, 3D Polar Aurora Borealis draperies, 3D depth-sorted Hopf & Lorenz silk sculptures, 3D laser-cut volcanic reliefs, 3D G-Buffer photonic feather & solar coronal plumes, bioluminescent deep-sea medusae, collision-free Fidenza lacquer looms, cloisonné enamel rose mandalas, flow fields, strange attractors, 3D terrain geomorphology, biological morphogenesis, 3D SDF raymarching, 3D dielectric refraction & caustics, spherical harmonics, general-relativistic gravitational lensing, complex phase portraits, differential topology, non-Euclidean geometry, Jean "Mœbius" Giraud *Ligne Claire* sci-fi printmaking, Piranesi/Dürer/Kepler Weingarten principal-curvature copperplate engraving, quasicrystals, stained-glass mosaics, 3D origami, and traditional printmaking.

- 🌐 **Live Interactive Web Gallery (GitHub Pages)**: **[https://jdxyw.github.io/generativeart/](https://jdxyw.github.io/generativeart/)**
- 🖼️ **Full Code & Image Gallery (`gallery.md`)**: **[./gallery.md](./gallery.md)**
- 📚 **Parameter & API Reference (`docs/doc.md`)**: **[./docs/doc.md](./docs/doc.md)**
- 🗺️ **Engine Architecture & Roadmap (`docs/roadmap.md`)**: **[./docs/roadmap.md](./docs/roadmap.md)**

---

## Featured Gallery Highlights

> Browse all **205 artworks**, full `Go` source snippets, and rendered previews in **[`gallery.md`](./gallery.md)** or on the **[Interactive GitHub Pages Gallery](https://jdxyw.github.io/generativeart/)**.

| [Velvet Garnet Filigree](./gallery.md#velvet-garnet-filigree) | [Baroque Nautilus Cinnabar](./gallery.md#baroque-nautilus-cinnabar) | [Triplex Amethyst Coral](./gallery.md#triplex-amethyst-coral) | [Juliabulb Malachite Gilt](./gallery.md#juliabulb-malachite-gilt) |
| :---: | :---: | :---: | :---: |
| ![Velvet Garnet Filigree](images/velvetgarnetfiligree.png) | ![Baroque Nautilus Cinnabar](images/baroquenautiluscinnabar.png) | ![Triplex Amethyst Coral](images/triplexamethystcoral.png) | ![Juliabulb Malachite Gilt](images/juliabulbmalachitegilt.png) |
| **[Mandelbulb Baroque Plumes](./gallery.md#mandelbulb-baroque-plumes)** | **[Kandinsky Symphony](./gallery.md#kandinsky-symphony)** | **[Circles in a Circle](./gallery.md#kandinsky-circles-in-circle)** | **[Bauhaus Yellow-Red-Blue](./gallery.md#bauhaus-yellow-red-blue)** |
| ![Mandelbulb Baroque Plumes](images/mandelbulbbaroqueplumes.png) | ![Kandinsky Symphony](images/kandinskysymphony.png) | ![Kandinsky Circles in Circle](images/kandinskycirclesincircle.png) | ![Bauhaus Yellow Red Blue](images/bauhausyellowredblue.png) |
| **[Klint Bauhaus Altarpiece](./gallery.md#klint-bauhaus-altarpiece)** | **[Monet Light Impression](./gallery.md#monet-light-impression)** | **[Haeckel Radiolaria](./gallery.md#haeckel-radiolaria)** | **[Fluid Smoke Veils](./gallery.md#fluid-smoke-veils)** |
| ![Klint Bauhaus Altarpiece](images/klintbauhausaltarpiece.png) | ![Monet Light Impression](images/monetlightimpression.png) | ![Haeckel Radiolaria](images/haeckelradiolaria.png) | ![Fluid Smoke Veils](images/fluidsmokeveils.png) |

👉 **[View All 205 Artworks & Code Examples in `gallery.md` →](./gallery.md)**

### 🎞️ Seamless 600×600 HD Looping Animations (`DrawTimelapseFrames` + `ToGIF`)

| Kandinsky Symphony (`kandinskysymphony`) | Circles in a Circle (`kandinskycirclesincircle`) | Bauhaus Yellow-Red-Blue (`bauhausyellowredblue`) | Klint Bauhaus Altarpiece (`klintbauhausaltarpiece`) |
| :---: | :---: | :---: | :---: |
| ![Kandinsky Symphony Loop](images/kandinskysymphony_loop.gif) | ![Kandinsky Circles in Circle Loop](images/kandinskycirclesincircle_loop.gif) | ![Bauhaus Yellow Red Blue Loop](images/bauhausyellowredblue_loop.gif) | ![Klint Bauhaus Altarpiece Loop](images/klintbauhausaltarpiece_loop.gif) |
| **Monet Light Impression (`monetlightimpression`)** | **Haeckel Radiolaria (`haeckelradiolaria`)** | **Fluid Smoke Veils (`fluidsmokeveils`)** | **Attractor Silk Caustics (`attractorsilkcaustics`)** |
| ![Monet Light Impression Loop](images/monetlightimpression_loop.gif) | ![Haeckel Radiolaria Loop](images/haeckelradiolaria_loop.gif) | ![Fluid Smoke Veils Loop](images/fluidsmokeveils_loop.gif) | ![Attractor Silk Caustics Loop](images/attractorsilkcaustics_loop.gif) |
| **Op-Kinetic Loom (`kineticmoireloom`)** | **Murano Glass Nautilus (`muranoglassnautilus`)** | **Relativistic Lens (`relativisticlens`)** | **Weingarten Torus Knot (`weingartentorusknot`)** |
| ![Kinetic Moire Loom Loop](images/kineticmoireloom_loop.gif) | ![Murano Glass Nautilus Loop](images/muranoglassnautilus_loop.gif) | ![Relativistic Lens Loop](images/relativisticlens_loop.gif) | ![Weingarten Torus Knot Loop](images/weingartentorusknot_loop.gif) |

### 🖼️ Museum Exhibition Posters & Multi-Panel Contact Sheets (`genart poster`)

| Curated Multi-Artwork Exhibition (`theme=dark`) | Multi-Seed Variation Study (`theme=light`) |
| :---: | :---: |
| ![Wave 12 Dark Poster](images/poster_wave12_dark.png) | ![Voronoi Light Poster](images/poster_voronoi_light.png) |

---

## Core Engine Capabilities

1. **64-Bit Linear HDR Rendering Engine (`render/`)**:
   - Floating-point linear-RGB accumulation buffer (`render.Canvas`) with `O(1)` 256-entry sRGB lookup (`SRGB8ToLinear`), 9 Porter-Duff & separable blend modes (`BlendOver`, `BlendAdd`, `BlendMultiply`, `BlendScreen`, `BlendSoftLight`, etc.), ACES filmic tone mapping, and multi-core row parallelization (`parallelRows`).
2. **Perceptual Color & Multi-Dimensional Noise (`common/`)**:
   - Exact Oklab, CIE-L\*C\*h° (HCL), and CIELAB interpolation (`MultiStopGradient` with pre-cached stops), Inigo Quilez cosine palettes, 12+ curated palettes (`Cyberpunk`, `Dunhuang`, `UkiyoE`, `Inferno`, `Oceanic`, `Sunset`, `Botanical`, etc.), and seeded 2D/3D/4D Simplex, Ridged multifractal, Worley cellular, and seamless periodic `FBM4DLoop` / `Curl4DLoop` fields.
3. **Computational Geometry, Flow Fields & 2D SDFs (`render/field_engine.go`, `render/sdf2d.go`)**:
   - Jobard-Lefer RK4 evenly-spaced streamline integrator (`TraceEvenStreamlines`), sub-pixel stitched Marching Squares contour extractor (`ExtractMarchingSquares`), analytical 2D Signed Distance Fields (`SDFCircle`, `SDFBox`, `SDFPolygon`, `SDFSmoothUnion`), soft drop shadows (`RenderSDFDropShadow`), and 3D beveled enamel/glass primitives (`DrawCloisonneCell`, `DrawStainedGlassCell`, `DrawMosaicBrick`, `FiberGBuffer`).
4. **Dual Vector (`SVG` / `PDF`), Animated `GIF` & Reproducible PNG Recipes (`platform.go`)**:
   - Export any canvas to lossless **PNG** (with embedded `GenerativeArt-Recipe` `tEXt` JSON metadata), infinite-resolution **SVG** (`c.ToSVG`) and **PDF** (`c.ToPDF`), or looping **GIF** animations (`c.DrawTimelapse` + `c.ToGIF`).

---

## Install

### Library

```bash
go get github.com/jdxyw/generativeart
```

### Standalone CLI (`cmd/genart`)

```bash
go install github.com/jdxyw/generativeart/cmd/genart@latest
```

---

## CLI Tool (`cmd/genart`)

The `cmd/genart` command-line tool lets you list available generators/palettes, render artworks to `.png`, `.svg`, `.pdf`, `.gif`, or `.jpg` at custom resolutions and seeds, and inspect embedded PNG recipe metadata.

### 1. List Supported Generators & Palettes

```bash
go run ./cmd/genart list
```

### 2. Render to PNG, Vector SVG/PDF, or Animated GIF

```bash
# Render a 1200x1200 PNG with a deterministic seed (automatically embeds recipe metadata)
go run ./cmd/genart render -art cloisonneenamel -palette dunhuang -w 1200 -h 1200 -seed 20261021 -out cloisonne.png

# Export infinite-resolution Vector SVG or archival PDF
go run ./cmd/genart render -art stainedrosewindow -w 800 -h 800 -out rose.svg
go run ./cmd/genart render -art artdecosunburst -w 800 -h 800 -out artdeco.pdf

# Render a 16-frame 600x600 HD seamless loop GIF animation
go run ./cmd/genart render -art dunhuangapsara -w 600 -h 600 -frames 16 -delay 7 -out images/dunhuangapsara_loop.gif
```

### 3. Render Museum Exhibition Posters & Multi-Seed Contact Sheets (`genart poster`)

`genart poster` composes either a **multi-seed variation study** for a single generator (`-art`) or a **curated multi-engine exhibition sheet** (`-arts`) with 45° beveled passe-partout mat windows, zero-dependency vector engraver typography, 3D Oklab palette swatches, and a vermilion seal:

```bash
# Curated 2x2 Multi-Engine Exhibition Poster (Obsidian Dark & Gold Mat)
go run ./cmd/genart poster \
  -arts dunhuangapsara,celticknotwork,gyroidsurface,persiantilework \
  -grid 2x2 -panel 360 -theme dark \
  -title "HERITAGE & TPMS SCULPTURE" \
  -out images/poster_wave12_dark.png

# 2x2 Multi-Seed Variation Contact Sheet (Museum Ivory Parchment Mat)
go run ./cmd/genart poster \
  -art voronoicrystal \
  -grid 2x2 -panel 360 -theme light \
  -title "VORONOI AGATE VARIATIONS" \
  -out images/poster_voronoi_light.png
```

| Flag | Default | Description |
| :--- | :--- | :--- |
| `-art` | `dunhuangapsara` | Single generator ID for a multi-seed variation contact sheet |
| `-arts` | `""` | Comma-separated generator IDs for a curated multi-engine exhibition poster |
| `-grid` | `2x2` | Grid dimensions `RowsxCols` (e.g. `1x1`, `2x2`, `3x3`) |
| `-panel` | `420` | Square pixel resolution (`WxH`) of each individual artwork panel |
| `-theme` | `light` | Mat theme: `light` (Museum Ivory Parchment) or `dark` (Obsidian Gallery Gold) |
| `-palette` | *(auto)* | Optional palette name override (e.g. `dunhuang`, `cyberpunk`, `ukiyoe`) |
| `-title` | *(auto)* | Custom main exhibition title |
| `-subtitle`| *(auto)* | Custom secondary subtitle |
| `-seed` | `20261022` | Base deterministic random seed (panel $k$ uses `seed + 137*k`) |
| `-out` | `poster.png` | Output path (`.png`, `.svg`, `.pdf`, `.jpg`) |

### 4. Inspect & Replay Embedded PNG Recipe Metadata

Every PNG saved via `c.ToPNG()` or `genart render` embeds a standard PNG `tEXt` chunk (`GenerativeArt-Recipe`) recording the engine name, dimensions, seed, background color, and struct parameters:

```bash
# Inspect the embedded JSON recipe inside any generated PNG
go run ./cmd/genart inspect cloisonne.png

# Replay a saved PNG recipe at 4K resolution or convert it directly to Vector SVG / PDF
go run ./cmd/genart replay cloisonne.png -w 2400 -h 2400 -out cloisonne_4k.png
go run ./cmd/genart replay cloisonne.png -out cloisonne.svg
```

```json
{
  "engine": "cloisonneEnamel",
  "width": 1200,
  "height": 1200,
  "seed": 20261021,
  "background": [18, 14, 22, 255],
  "params": {
    "petals": 12,
    "rings": 6
  }
}
```

---

## Programmatic Usage

### Basic Rendering, Vector SVG/PDF Export & Recipe Inspection

```go
package main

import (
	"fmt"
	"image/color"

	"github.com/jdxyw/generativeart"
	"github.com/jdxyw/generativeart/arts"
	"github.com/jdxyw/generativeart/common"
)

func main() {
	c := generativeart.NewCanva(600, 600)
	c.SetSeed(20261021)
	c.SetBackground(color.RGBA{R: 18, G: 14, B: 22, A: 255})
	c.FillBackground()
	c.SetColorSchema(common.Dunhuang)

	c.Draw(arts.NewCloisonneEnamel(6, 12))

	// Save PNG (with embedded GenerativeArt-Recipe tEXt metadata), Vector SVG, and PDF
	_ = c.ToPNG("cloisonne.png")
	_ = c.ToSVG("cloisonne.svg")
	_ = c.ToPDF("cloisonne.pdf")

	// Read back the embedded recipe from the saved PNG
	recipe, _ := generativeart.ReadPNGRecipe("cloisonne.png")
	fmt.Printf("Engine=%s Seed=%d Params=%v\n", recipe.Engine, recipe.Seed, recipe.Params)
}
```

### Seamless Loop Animation (`DrawTimelapse` + `ToGIF`)

```go
anim := generativeart.NewAnimatedEngine(func(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	rc := c.NewRenderCanvas()
	ne := c.Noise()
	// Sample 4D curl noise along a closed periodic loop for phase in [0, 1)
	v := ne.Curl4DLoop(2.0, 2.0, phase, 1.2, 1e-3)
	rc.DrawGlowDot(300+v.X*40, 300+v.Y*40, 24, common.Tomato, 0.9, 0.5)
	c.MergeRenderCanvas(rc)
})

c.DrawTimelapseFrames(anim, 24)
_ = c.ToGIF("loop.gif", 6)
```

### Museum Exhibition Poster & Contact Sheet (`RenderPoster` / `ToPosterPNG`)

```go
cfg := generativeart.DefaultPosterConfig()
cfg.Rows, cfg.Cols = 2, 2
cfg.PanelSize = 360
cfg.DarkTheme = true
cfg.Title = "DUNHUANG CAISSON STUDY"
cfg.Palette = common.Dunhuang

poster := generativeart.RenderPoster(arts.NewDunhuangApsara(8, 5), cfg)
_ = poster.ToPNG("poster_dunhuang.png")
```

---

## Supported Art Types & Constructors

All 205 generators implement `generativeart.Engine` under package `github.com/jdxyw/generativeart/arts` (see [gallery.md](./gallery.md) for visual examples and [docs/doc.md](./docs/doc.md) for parameter details):

```go
// Wave 44: 1200×1200 Ultra-HD 3D Volumetric Baroque Fractal Macro Quintet (VelvetGarnetFiligree, BaroqueNautilusCinnabar, TriplexAmethystCoral, JuliabulbMalachiteGilt, MandelbulbBaroquePlumes)
NewVelvetGarnetFiligree(power, iterations int, twistAmp float64)
NewBaroqueNautilusCinnabar(power, iterations int, twistAmp float64)
NewTriplexAmethystCoral(power, iterations int, twistAmp float64)
NewJuliabulbMalachiteGilt(power, iterations int, twistAmp float64)
NewMandelbulbBaroquePlumes(power, iterations int, twistAmp float64)

// Wave 43: Kandinsky & Bauhaus Modernist Paper Quartet (KandinskySymphony, KandinskyCirclesInCircle, BauhausYellowRedBlue, KlintBauhausAltarpiece)
NewKandinskySymphony(orbs, chords int, grain float64)
NewKandinskyCirclesInCircle(orbs, beams int, grain float64)
NewBauhausYellowRedBlue(planes, ribbons int, grain float64)
NewKlintBauhausAltarpiece(tiers, rings int, grain float64)

// Wave 42: Claude Monet Light & Shadow Abstract Oil Brushstroke Impression (MonetLightImpression)
NewMonetLightImpression(strokes int, lightWarmth, impasto float64)

// Wave 41: Dark-Field Silica Radiolaria & 64-Bit HDR Curl-Flow Silk-Smoke Veils Duo (HaeckelRadiolaria, FluidSmokeVeils)
NewHaeckelRadiolaria(shellDepth, spines int, glow float64)
NewFluidSmokeVeils(ribbons, steps int, exposure float64)

// Wave 40: Three-Worlds Exploration Trio (CoralMeanderLitho, KleeMosaicBlocks, AttractorSilkCaustics)
NewCoralMeanderLitho(scale, levels int, warpAmp float64)
NewKleeMosaicBlocks(subdivisions, archDensity int, patina float64)
NewAttractorSilkCaustics(samples, folds int, exposure float64)

// Wave 39: Modernist Op-Art Silkscreen Trio (SwissGridInterference, EscherImpossibleRibbon, HyperbolicMoireFan)
NewSwissGridInterference(gridN, ringsPerTile int, phaseWarp float64)
NewEscherImpossibleRibbon(cells, stripes int, warpAmp float64)
NewHyperbolicMoireFan(rings, rays int, beatShift float64)

// Wave 38: Op-Art Silkscreen Triptych (BridgetRileyCurrent, OpArtBlazeVortex, OpArtChevronLabyrinth)
NewBridgetRileyCurrent(bands, waves int, pinchAmp float64)
NewOpArtBlazeVortex(rings, teeth int, twistAmp float64)
NewOpArtChevronLabyrinth(columns, chevrons int, foldAmp float64)

// Wave 37: Op-Kinetic Physichromie Loom (KineticMoireLoom)
NewKineticMoireLoom(louvers, shapes int, phaseShift float64)

// Wave 36: 3D Flat-Chisel Oil Impasto Trio & Japanese Kumiko Hinoki Lattice Quartet (ImpastoLotusBloom, ImpastoAlpineCrest, ImpastoPhoenixPlume, KumikoLantern)
NewImpastoLotusBloom(slabs, petals int, spiralCurl float64)
NewImpastoAlpineCrest(slabs, ridgeFolds int, ridgeAmp float64)
NewImpastoPhoenixPlume(slabs, plumeArcs int, wingSpan float64)
NewKumikoLantern(cellScale, tiers int, ribWidth float64)

// Wave 35: Generative Constructivist Trio (ConstructivistLoom, ConstructivistEclipse, ConstructivistOrigami)
NewConstructivistLoom(tracks, subBands int, arcScale float64)
NewConstructivistEclipse(discs, faultLines int, shearAmp float64)
NewConstructivistOrigami(subdivDepth, louvers int, tiltAngle float64)

// Wave 34: Physical Brushstroke Duo (PaletteKnifeImpasto, PointillistLandscape)
NewPaletteKnifeImpasto(slabs int, canvasTex, knifeCurl float64)
NewPointillistLandscape(dabs int, dabScale, divisionMix float64)

// Wave 33: 3D Voronoi Kintsugi Geode, Triaxial Over-Under Kagome Silk Weave & Conformal Nautilus Chamber Scroll Trio (KintsugiGeode, KagomeSilkWeave, NautilusChamberScroll)
NewKintsugiGeode(plates, tiers int, warpScale float64)
NewKagomeSilkWeave(bands, filaments int, waveAmp float64)
NewNautilusChamberScroll(chambersPerTurn, terraces int, spiralTightness float64)

// Wave 32: Perlin Taiji Dual-Sanctuary S-Bridge & Winding Shanshui Canyon Duo (PerlinYinYangVortex, PerlinShanshuiScroll)
NewPerlinYinYangVortex(arms, grooves int, spiralAmp float64)
NewPerlinShanshuiScroll(peaks, riverSteps int, canyonScale float64)

// Wave 31: Perlin 3D Shadow-Box Canyon Portal, Scalloped Lotus-Fan Brocade & Twin-Current Braided Silk Trio (PerlinCanyonArch, PerlinBrocadeFan, PerlinBraidedRibbons)
NewPerlinCanyonArch(rings, ripples int, warpScale float64)
NewPerlinBrocadeFan(plumes, filaments int, flareCurl float64)
NewPerlinBraidedRibbons(ribbons, grooves int, braidAmp float64)

// Wave 30: Perlin Gilded Silk-Brocade S-Stream, 3D Shadow-Box Paper-Cut Sun Scroll & Velvet Dune Relief Trio (PerlinImpastoSwirl, PerlinPlumeTapestry, PerlinVelvetDunes)
NewPerlinImpastoSwirl(swaths, bristles int, curlStrength float64)
NewPerlinPlumeTapestry(plumes, barbs int, warpScale float64)
NewPerlinVelvetDunes(strata, grooves int, windShear float64)

// Wave 29: M.C. Escher Metamorphosis & Conformal Whirlpool Print Duo (EscherDayAndNight, EscherImpossibleBelvedere)
NewEscherDayAndNight(cols, rows int, morphStrength float64)
NewEscherImpossibleBelvedere(cols, rows int, morphStrength float64)

// Wave 28: Apollonian, Quasicrystal & Muqarnas Flagship Trio (ApollonianGasketFoam, PenroseWavefrontLoom, LorenzWatercolorSilk)
NewApollonianGasketFoam(depth, symmetry int, filmNm float64)
NewPenroseWavefrontLoom(generations, terraces int, oxideNm float64)
NewLorenzWatercolorSilk(vortices, fiberCount int, filmNm float64)

// Wave 27: Multi-Paradigm Flagship Trio (AgateGeodeCrystal, FabergeGuillocheOrnament, AuroraCurtainFold)
NewAgateGeodeCrystal(bands, druzyRings int, crystalScale float64)
NewFabergeGuillocheOrnament(petals, guillocheWaves int, enamelDepth float64)
NewAuroraCurtainFold(curtains, rays int, foldCurl float64)

// Wave 26: Multi-Paradigm Flagship Quartet (FidenzaVelvetLoom, KuroshioBioluminescence, LorentzStrangeRibbon, CoronalMagneticArcade)
NewFidenzaVelvetLoom(beams, octaves int, turbulence float64)
NewKuroshioBioluminescence(eddies, streamlines int, licLength float64)
NewLorentzStrangeRibbon(strands int, rho, beta float64)
NewCoronalMagneticArcade(dipoles, strokeCount int, flareTwist float64)

// Wave 25: Multi-Paradigm Non-Moebius Flagship Quartet (HopfTorusSilk, VolcanicAtollTerraces, PeacockOcelliPlumes, ByzantineRoseMosaic)
NewHopfTorusSilk(fibers, strands int, cliffordAngle float64)
NewVolcanicAtollTerraces(tiers, islands int, erosionStrength float64)
NewPeacockOcelliPlumes(ocelli, barbCount int, filmNm float64)
NewByzantineRoseMosaic(petals, rings int, ribbonSpiral float64)

// Wave 24: Phase 2–5 Flagship Quartet (MuranoGlassNautilus, RelativisticLens, WeingartenTorusKnot)
NewMuranoGlassNautilus(chambers, facets int, dispersion float64)
NewRelativisticLens(rings, jets int, spinRate float64)
NewWeingartenTorusKnot(pWind, qWind int, tubeScale float64)

// Wave 23: Master Architecture, Celestial Mechanics & Sci-Fi Megastructures Quartet (BabelLibrary, KeplerHarmonices, MoebiusHermeticGarage, CalabiYauManifold)
NewBabelLibrary(galleries, tiers int, shaftScale float64)
NewKeplerHarmonices(shells, rings int, inclination float64)
NewMoebiusHermeticGarage(ribs, spires int, ringTilt float64)
NewCalabiYauManifold(foldOrder, rings int, phaseMorph float64)

// Wave 22: Part VIII Flagship Quartet (PiranesiCarceri, MoebiusLeviathan, DurerPolyhedron, MineralShanShui)
NewPiranesiCarceri(arches, tiers int, vaultDepth float64)
NewMoebiusLeviathan(ribs, crystalCount int, bankAngle float64)
NewDurerPolyhedron(symmetry, rings int, twist float64)
NewMineralShanShui(peaks, mistLayers int, mineralRichness float64)

// Wave 21: Jean "Mœbius" Giraud Ligne Claire Quartet (MoebiusCanyon, MoebiusIncal, MoebiusEdena, MoebiusStarwatcher)
NewMoebiusCanyon(spires, strataLevels int, monolithTilt float64)
NewMoebiusIncal(facets, ringLayers int, crystalScale float64)
NewMoebiusEdena(domes, terraces int, floraScale float64)
NewMoebiusStarwatcher(rings, sails int, orbitTilt float64)

// Wave 20: M.C. Escher Trio (Circle Limit Hyperbolic Tessellation, Print Gallery Droste Spiral & Isohedral Metamorphosis)
NewEscherCircleLimit(p, q, r int)
NewEscherDrosteGallery(branches, archesPerRing int, scaleRatio float64)
NewEscherMetamorphosis(cols, rows int, morphStrength float64)

// Wave 19: Analytical Perlin & Gabor Noise Quartet (Fidenza Flow Blocks, 3D Laser-Cut Topographic Terraces, 3D Perlin Silk Ribbon Sculpture & Celestial Gabor-Curl Astrolabe)
NewPerlinMalachite(bands, octaves int, warpStrength float64)
NewErosionCanyon(octaves int, erosionStrength, strataFreq float64)
NewAnalyticalCurlSilk(streamlines, octaves int, curlScale float64)
NewGaborWaveInterference(vortexPoles int, gaborFreq, bandwidth float64)

// Wave 18: LIC Jovian Magnetosphere, Thin-Film Iridescent Nacre, Kissing-Schottky Kleinian Pearls & 3D Bismuth Hopper Crystals
NewJupiterMagnetosphere(bands, vortices int, licLength float64)
NewIridescentNacre(whorls, fiberCount int, filmThicknessNm float64)
NewSchottkyKleinian(maxDepth int, loxodromicTwist float64)
NewBismuthHopper(terraces, crystals int, oxideNm float64)

// Wave 17: Tactile Bristle & Vortex Impasto Series (Binary Nebula Plumes, Abyssal Kuroshio Currents, Solar Prominence Tondo & Botanical Lotus Whorls)
NewNebulaPlumes(spiralArms, strokeCount int, swirlTightness float64)
NewAbyssalCurrents(jetBands, strokeCount int, meanderAmp float64)
NewSolarProminence(archCount, strokeCount int, magneticTwist float64)
NewBotanicalWhorls(whorlCount, strokeCount int, phylloAngle float64)

// Wave 16: Molnár Order-to-Disorder Concentric Morph, Swirling Vortex Impasto, Mid-Century Sliced Pebbles, Hexagonal Mandala Honeycomb, Richter Squeegee Scrape & Retro Sci-Fi Halftone Panels
NewConcentricMorph(gridCols, gridRows int, disorder float64)
NewVortexImpasto(vortexCount, strokeCount int, curlStrength float64)
NewSlicedPebbles(gridSize, maxCuts int, cornerRadius float64)
NewHexMandala(cols, rows int, colorScale float64)
NewSqueegeeScrape(passes, dropletCount int, scrapePressure float64)
NewHalftonePanels(panelCount int, dotSpacing float64)

// Wave 15: Hydraulic Erosion Alpine Peaks, Isometric Basalt Columns, Aeolian Sand Dunes, Bathymetric Trench Chart & 3D Wireframe Glacier Mesh
NewHydraulicErosion(dropletsN int, erosionStrength float64)
NewBasaltColumns(hexRings int, pillarRelief float64)
NewSandDunes(dunesN int, windShear float64)
NewBathymetricChart(isobaths, seamounts int)
NewWireframeTerrain(gridRes int, reliefScale float64)

// Wave 14: Riemann Zeta Critical Strip, 3D Hopf Fibration, Thomas Labyrinth Attractor, 12-Fold Faraday Quasicrystal Waves, Conformal Möbius Loxodrome & FTLE Lagrangian Coherent Structures
NewRiemannZeta(termsN, phaseRays int)
NewHopfFibration(toriN, fibersPerTorus int)
NewThomasAttractor(pointsN int, dampingB float64)
NewFaradayWaves(symmetry int, harmonicScale float64)
NewMobiusLoxodrome(arms, spheresPerArm int)
NewLagrangianCoherent(advSteps int, ftlScale float64)

// Wave 13: 3D Halvorsen Attractor, Kleinian Fuchsian Pearls, Abelian Sandpile, Kuramoto Phase Defects, Farey Ford Circles & Quantum Chaos Scars (100-Art Milestone)
NewHalvorsenAttractor(pointsN int, alpha float64)
NewHyperbolicFuchsian(maxIter int, zoom float64)
NewAbelianSandpile(grains int)
NewKuramotoWave(defectsN, streamlines int)
NewFordCircles(maxDenom int)
NewQuantumBilliard(modesN int, waveNumber float64)

// Wave 12: Dunhuang Caisson, Celtic Knotwork, 3D Gyroid TPMS, Lichtenberg Plasma, Persian Muqarnas & Warring States Bronze
NewDunhuangApsara(ribbons, haloRings int)
NewCelticKnotwork(gridSize int, ribbonWidth float64)
NewGyroidSurface(scaleFreq, thickness float64)
NewLichtenbergTree(branches int, roughness float64)
NewPersianTilework(symmetry, rings int)
NewChampleveEnamel(symmetry, ringCount int)

// Wave 11: Jovian Vortex Fluid, BZ Spiral Waves, Gilded PCB WFC, Cursive Calligraphy, Buddhabrot & Lyapunov
NewVortexFluid(vorticesN, steps int)
NewCyclicAutomata(states, steps int)
NewCircuitWFC(gridSize, busCount int)
NewAsemicCalligraphy(cols, glyphsPerCol int)
NewBuddhabrot(samplesN, maxIter int)
NewLyapunovFractal(seq string, maxIter int)

// Wave 10: 8-Fold Quasicrystals, Sashiko Embroidery, Electromagnetic Dipoles & Complex Newton Fractals
NewAmmannBeenker(depth int)
NewSashikoWeave(gridSize int)
NewMagneticDipole(polesN, linesPerPole int)
NewNewtonBasin(degree, maxIter int)

// Wave 9: Topological Contours, Streamline Engraving, 3D Origami & Bauhaus SDF Relief
NewEvenStreamlines(dSep, dTest float64)
NewMarchingIsolines(levels int, noiseScale float64)
NewOrigamiTessellation(cols, rows int, foldDepth float64)
NewMondrianSubdivision(depth int, pad float64)

// Wave 8: Decorative Arts, Cloisonné Enamel & Printmaking
NewCloisonneEnamel(rings, petals int)
NewWoodblockWave(ridgeLayers, waveLines int)
NewArtDecoSunburst(rayCount, archTiers int)
NewStainedRoseWindow(petals, rings int)

// Wave 7: Anisotropic Flow Mosaic & Low-Poly Crystal Series
NewMosaicVortex(ringSteps int, brickScale float64)
NewMosaicWave(waveCourses int, brickScale float64)
NewMosaicCanyon(strataSteps int, brickScale float64)
NewMosaicLotus(petals int, brickScale float64)
NewMosaicSun(ringSteps int, brickScale float64)

// Wave 6: G-Buffer Impasto, Voxel Terrain & Geometric Replications
NewImpastoFlow(strokeCount, steps int, fieldScale float64)
NewVoxelTerrain(gridRes int, heightScale, contrast float64)
NewPackedCapsules(capsuleCount int, maxScale, minScale float64)
NewOrphicDiscs(discCount int)
NewNautilusSpiral(turns int, chambersPerTurn int)
NewTangentCones(coneCount int)

// Wave 5: Hyperbolic Geometry, Quasicrystals & 3D DoF Chaos
NewPoincareDisk(p, q, depth int)
NewSuminagashi(dropCount, combPasses int, swirlStrength float64)
NewAizawaAttractor(iterations int, dofStrength float64)
NewPenroseTiling(subdivisions int)
NewIsometricCity(gridSize int, density float64)
NewDLAFrost(particleCount int, stickiness float64)

// Wave 1–4: HDR Flow, Strange Attractors, Morphogenesis & Sacred Geometry
NewCurlFlow(lineNum, stepNum int, noiseScale float64)
NewSandRing(ringNum, grainsPerStep int, noiseScale float64)
NewWatercolor(shapeNum, layers, subdivisions int, roughness float64)
NewGuilloche(curveNum int, majorR, minorR, penOffset float64)
NewCliffordNebula(iterations int, a, b, c, d float64)
NewPhysarum(agentNum, steps int, sensorAngle, turnAngle float64)
NewDifferentialGrowth(steps, maxNodes int, minDist, maxDist, repulsionRadius float64)
NewChladni(particleNum int, m, n, a, b float64)
NewVoronoiCrystal(cellNum, relaxSteps int)
NewInkLandscape(layerNum int, roughness float64)
NewGrayScott(steps int, feed, kill float64)
NewLissajousRibbon(curves int, freqX, freqY, freqZ float64)
NewApollonianGasket(maxDepth int, minRadius float64)
NewSpaceColonization(attractorNum, steps int, stepDist, killDist float64)
NewTruchetFlow(baseGrid, maxDepth int)
NewAuroraWave(curtainNum, ribbonSteps int, turbulence float64)
NewFractalFlame(iterations, symmetry int)
NewJoyDivision(lineNum int, amplitude, frequency float64)
NewBoidsFlock(boidNum, steps int, perceptionRadius float64)
NewIslamicStar(gridSize int, contactAngle, strapWidth float64)
NewDelaunayStained(siteNum int, jitter float64)
NewPhyllotaxis(seedCount int, divergenceAngle, scaleFactor float64)

// Classic Sketchbook Generators
NewCircleLine(step float64, lineNum int, radius, xaixs, yaixs float64)
NewCircleLoop(radius float64)
NewMaze(step int)
NewRandCicle(mc, msp int, minStep, maxStep, minr, maxr float64, isRandColor bool)
NewSilkSky(circleNum int, sunRadius float64)
NewSilkSmoke(mc, msp int, minStep, maxStep, minRadius, maxRadius float64, isRandColor bool)
NewSpiralSquare(squareNum int, rectSide, decay float64, randColor bool)
NewSwirl(a, b, c, d, xaixs, yaixs float64)
NewDotLine(n int, ras, canv float64, randColor bool)
NewPointRibbon(r float64)
NewJanus(n int, decay float64)
NewRandomShape(shapeNum int)
NewColorCircle(circleNum int)
NewColorCircle2(circleNum int)
NewCircleGrid(circleNumMin, circleNumMax int)
NewContourLine(lineNum int)
NewNoiseLine(n int)
NewCircleLoop2(depth int)
NewPixelHole(dotN int)
NewDotsWave(dotsN int)
NewCircleMove(circleNum int)
NewCircleNoise(dotsN, colorMin, colorMax int)
NewYarn(n int)
NewBlackHole(circleN int, density, circleGap float64)
NewColorCanve(seg float64)
NewDomainWrap(scale, scale2, xOffset, yOffset float64, cmap ColorMapping)
NewPerlinPerls(circleN, dotsN, colorMin, colorMax int)
NewOceanFish(fishN, seg int)
NewJulia(fn EvalFunc, maxz float64, x, y float64)
```

---

## Contributing & Acknowledgements

Contributions, issues, and PRs are welcome! Please see [CONTRIBUTING.md](./CONTRIBUTING.md) and the full architectural roadmap in [docs/roadmap.md](./docs/roadmap.md). If you find this package useful, you can also support it via [PayPal](https://www.paypal.me/jdxyw).

Inspired by works and articles from:
- <https://inconvergent.net/>
- <https://fronkonstin.com/>
- <https://www.iquilezles.org/www/articles/warp/warp.htm>
- <https://github.com/aschinchon/cyclic-cellular-automata>
- <https://github.com/armdz/ProcessingSketchs>
- <https://github.com/Mr-Slesser/Generative-Art-And-Fractals>
- <https://github.com/cdr6934/Generative-Processing-Experiments>
- <https://github.com/pkd2512/inktober2017>
- <http://paulbourke.net/fractals/peterdejong/>
