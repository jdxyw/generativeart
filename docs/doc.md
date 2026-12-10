# Table of Contents

- [CLI Tool (`cmd/genart`) & Exhibition Poster Reference](#cli-tool-cmdgenart--exhibition-poster-reference)
	- [`genart list`](#1-genart-list)
	- [`genart render`](#2-genart-render)
	- [`genart poster`](#3-genart-poster)
	- [`genart inspect` & `genart replay`](#4-genart-inspect--genart-replay)
- [Table of Contents](#table-of-contents)
	- [Color Circle 2](#color-circle-2)
		- [parameters](#parameters)
	- [Dot Line](#dot-line)
		- [parameters](#parameters-1)
	- [Random Shape](#random-shape)
		- [parameters](#parameters-2)
	- [Janus](#janus)
		- [TODO](#todo)
		- [parameters](#parameters-3)
	- [Contour Line](#contour-line)
		- [parameters](#parameters-4)
	- [Silk Sky](#silk-sky)
		- [parameters](#parameters-5)
	- [Julia](#julia)
		- [parameters](#parameters-6)
	- [Noise Line](#noise-line)
		- [parameters](#parameters-7)
	- [Ocean Fish](#ocean-fish)
		- [parameters](#parameters-8)
	- [Circle Loop2](#circle-loop2)
		- [parameters](#parameters-9)
	- [Pixel Hole](#pixel-hole)
		- [parameters](#parameters-10)
	- [Dots Wave](#dots-wave)
		- [parameters](#parameters-11)
	- [Circle Move](#circle-move)
		- [parameters](#parameters-12)
	- [Circle Noise](#circle-noise)
		- [parameters](#parameters-13)
	- [Yarn](#yarn)
		- [parameters](#parameters-14)
	- [Black Hole](#black-hole)
		- [parameters](#parameters-15)
	- [Color Canva](#color-canva)
		- [parameters](#parameters-16)
	- [Domain Warping](#domain-warping)
		- [parameters](#parameters-17)
	- [Perlin Perls](#perlin-perls)
		- [parameters](#parameters-18)
	- [Curl Flow](#curl-flow)
		- [parameters](#parameters-19)
	- [Sand Ring](#sand-ring)
		- [parameters](#parameters-20)
	- [Watercolor](#watercolor)
		- [parameters](#parameters-21)
	- [Guilloche](#guilloche)
		- [parameters](#parameters-22)
	- [Clifford Nebula](#clifford-nebula)
		- [parameters](#parameters-23)
	- [Physarum](#physarum)
		- [parameters](#parameters-24)
	- [Differential Growth](#differential-growth)
		- [parameters](#parameters-25)
	- [Chladni](#chladni)
		- [parameters](#parameters-26)
	- [Voronoi Crystal](#voronoi-crystal)
		- [parameters](#parameters-27)
	- [Ink Landscape](#ink-landscape)
		- [parameters](#parameters-28)
	- [Gray Scott](#gray-scott)
		- [parameters](#parameters-29)
	- [Lissajous Ribbon](#lissajous-ribbon)
		- [parameters](#parameters-30)
	- [Apollonian Gasket](#apollonian-gasket)
		- [parameters](#parameters-31)
	- [Space Colonization](#space-colonization)
		- [parameters](#parameters-32)
	- [Truchet Flow](#truchet-flow)
		- [parameters](#parameters-33)
	- [Aurora Wave](#aurora-wave)
		- [parameters](#parameters-34)
	- [Fractal Flame](#fractal-flame)
		- [parameters](#parameters-35)
	- [Joy Division](#joy-division)
		- [parameters](#parameters-36)
	- [Boids Flock](#boids-flock)
		- [parameters](#parameters-37)
	- [Islamic Star](#islamic-star)
		- [parameters](#parameters-38)
	- [Delaunay Stained](#delaunay-stained)
		- [parameters](#parameters-39)
	- [Phyllotaxis](#phyllotaxis)
		- [parameters](#parameters-40)
	- [Poincare Disk](#poincare-disk)
		- [parameters](#parameters-41)
	- [Suminagashi](#suminagashi)
		- [parameters](#parameters-42)
	- [Aizawa Attractor](#aizawa-attractor)
		- [parameters](#parameters-43)
	- [Penrose Tiling](#penrose-tiling)
		- [parameters](#parameters-44)
	- [Isometric City](#isometric-city)
		- [parameters](#parameters-45)
	- [DLA Frost](#dla-frost)
		- [parameters](#parameters-46)
	- [Impasto Flow](#impasto-flow)
		- [parameters](#parameters-47)
	- [Voxel Terrain](#voxel-terrain)
		- [parameters](#parameters-48)
	- [Packed Capsules](#packed-capsules)
		- [parameters](#parameters-49)
	- [Orphic Discs](#orphic-discs)
		- [parameters](#parameters-50)
	- [Nautilus Spiral](#nautilus-spiral)
		- [parameters](#parameters-51)
	- [Mosaic Sun](#mosaic-sun)
		- [parameters](#parameters-52)
	- [Tangent Cones](#tangent-cones)
		- [parameters](#parameters-53)
	- [Jupiter Magnetosphere](#jupiter-magnetosphere)
	- [Iridescent Nacre](#iridescent-nacre)
	- [Schottky Kleinian](#schottky-kleinian)
	- [Bismuth Hopper](#bismuth-hopper)
	- [Perlin Malachite](#perlin-malachite)
	- [Erosion Canyon](#erosion-canyon)
	- [Analytical Curl Silk](#analytical-curl-silk)
	- [Gabor Wave Interference](#gabor-wave-interference)
	- [Escher Circle Limit](#escher-circle-limit)
	- [Escher Droste Gallery](#escher-droste-gallery)
	- [Escher Metamorphosis](#escher-metamorphosis)
	- [Moebius Canyon](#moebius-canyon)
	- [Moebius Incal](#moebius-incal)
	- [Moebius Edena](#moebius-edena)
	- [Moebius Starwatcher](#moebius-starwatcher)
	- [Piranesi Carceri](#piranesi-carceri)
	- [Moebius Leviathan](#moebius-leviathan)
	- [Durer Polyhedron](#durer-polyhedron)
	- [Mineral Shan Shui](#mineral-shan-shui)
	- [Babel Library](#babel-library)
	- [Kepler Harmonices](#kepler-harmonices)
	- [Moebius Hermetic Garage](#moebius-hermetic-garage)
	- [Calabi Yau Manifold](#calabi-yau-manifold)
	- [Murano Glass Nautilus](#murano-glass-nautilus)
	- [Haeckel Radiolaria](#haeckel-radiolaria)
	- [Relativistic Lens](#relativistic-lens)
	- [Weingarten Torus Knot](#weingarten-torus-knot)
	- [Hopf Torus Silk](#hopf-torus-silk)
	- [Volcanic Atoll Terraces](#volcanic-atoll-terraces)
	- [Peacock Ocelli Plumes](#peacock-ocelli-plumes)
	- [Byzantine Rose Mosaic](#byzantine-rose-mosaic)
	- [Fidenza Velvet Loom](#fidenza-velvet-loom)
	- [Kuroshio Bioluminescence](#kuroshio-bioluminescence)
	- [Lorentz Strange Ribbon](#lorentz-strange-ribbon)
	- [Coronal Magnetic Arcade](#coronal-magnetic-arcade)
	- [Agate Geode Crystal](#agate-geode-crystal)
	- [Faberge Guilloche Ornament](#faberge-guilloche-ornament)
	- [Aurora Curtain Fold](#aurora-curtain-fold)
	- [Apollonian Gasket Foam](#apollonian-gasket-foam)
	- [Penrose Wavefront Loom](#penrose-wavefront-loom)
	- [Lorenz Watercolor Silk](#lorenz-watercolor-silk)
	- [Escher Day and Night](#escher-day-and-night)
	- [Escher Impossible Belvedere](#escher-impossible-belvedere)
	- [Perlin Impasto Swirl](#perlin-impasto-swirl)
	- [Perlin Plume Tapestry](#perlin-plume-tapestry)
	- [Perlin Velvet Dunes](#perlin-velvet-dunes)
	- [Perlin Canyon Arch](#perlin-canyon-arch)
	- [Perlin Brocade Fan](#perlin-brocade-fan)
	- [Perlin Braided Ribbons](#perlin-braided-ribbons)
	- [Perlin Yin Yang Vortex](#perlin-yin-yang-vortex)
	- [Perlin Shanshui Scroll](#perlin-shanshui-scroll)
	- [Kintsugi Geode](#kintsugi-geode)
	- [Kagome Silk Weave](#kagome-silk-weave)
	- [Nautilus Chamber Scroll](#nautilus-chamber-scroll)
	- [Palette Knife Impasto](#palette-knife-impasto)
	- [Pointillist Landscape](#pointillist-landscape)
	- [Constructivist Loom](#constructivist-loom)
	- [Constructivist Eclipse](#constructivist-eclipse)
	- [Constructivist Origami](#constructivist-origami)
	- [Mandelbulb Baroque Plumes](#mandelbulb-baroque-plumes)
	- [Juliabulb Malachite Gilt](#juliabulb-malachite-gilt)
	- [Triplex Amethyst Coral](#triplex-amethyst-coral)
	- [Baroque Nautilus Cinnabar](#baroque-nautilus-cinnabar)
	- [Velvet Garnet Filigree](#velvet-garnet-filigree)

## CLI Tool (`cmd/genart`) & Exhibition Poster Reference

The standalone CLI (`cmd/genart`) provides 5 subcommands for listing generators, rendering single works or seamless loop GIFs, composing museum exhibition posters, and inspecting/replaying PNG recipes:

### 1. `genart list`

Lists all 100 registered art generators (with category and default palette) and all 12+ built-in color palettes:

```bash
go run ./cmd/genart list
```

### 2. `genart render`

Renders a single generator to `.png` (with embedded `GenerativeArt-Recipe` `tEXt` metadata), `.svg`, `.pdf`, `.gif`, or `.jpg`:

```bash
go run ./cmd/genart render -art <name> [-palette <name>] [-w 600] [-h 600] [-seed 20261022] [-frames 16] [-delay 7] -out <output.(png|svg|pdf|gif|jpg)>
```

### 3. `genart poster`

Composes a museum-framed `1x1` print, an `RxC` multi-seed variation contact sheet (`-art`), or a curated multi-engine exhibition poster (`-arts`) with 45° beveled mat openings, zero-dependency vector engraver typography, 3D Oklab palette swatches, and a vermilion seal:

```bash
# Curated 2x2 Multi-Engine Exhibition Poster (Obsidian Dark & Gold Mat)
go run ./cmd/genart poster -arts dunhuangapsara,celticknotwork,gyroidsurface,persiantilework -grid 2x2 -panel 360 -theme dark -title "HERITAGE & TPMS SCULPTURE" -out images/poster_wave12_dark.png

# 2x2 Multi-Seed Variation Contact Sheet (Museum Ivory Parchment Mat)
go run ./cmd/genart poster -art voronoicrystal -grid 2x2 -panel 360 -theme light -title "VORONOI AGATE VARIATIONS" -out images/poster_voronoi_light.png
```

- `-art <name>`: Single generator ID for a multi-seed variation study.
- `-arts <a,b,c,d>`: Comma-separated generator IDs for a curated multi-artwork poster.
- `-grid <RxC>`: Grid layout such as `1x1`, `2x2`, or `3x3` (default `2x2`).
- `-panel <px>`: Pixel width and height of each square artwork panel (default `420`).
- `-theme <light|dark>`: `light` (Museum Ivory Parchment) or `dark` (Obsidian Gallery Gold).
- `-palette <name>`: Optional palette override.
- `-title <text>` / `-subtitle <text>`: Custom engraved header/footer text.
- `-seed <int64>`: Base deterministic random seed (default `20261022`).
- `-out <path>`: Output file path (`.png`, `.svg`, `.pdf`, `.jpg`).

### 4. `genart inspect` & `genart replay`

Inspects the `GenerativeArt-Recipe` JSON chunk embedded in any PNG or replays it at any target resolution/vector format:

```bash
go run ./cmd/genart inspect images/dunhuangapsara.png
go run ./cmd/genart replay images/dunhuangapsara.png -w 2400 -h 2400 -out dunhuang_4k.png
```

---

## Color Circle 2

`Color Circle2` is version 2 of `Color Circle`. It still draws the circle and point cloud.

### parameters

- circleNum: The number of the circle in this drawing.

```go
cc := arts.NewColorCircle2(30)
```

![](../images/colorcircle2.png)

## Dot Line

`dot line` would draw images with the short dot and short. The short lines would compose as a big circle.

### parameters

- n: The number of elements in this image.
- ras/canv: Control the appearance of this image.
- randColor: Use the specified color or random colors.

```go
dl := arts.NewDotLine(100, 20, 50, false)
```

![](../images/dotline.png)

## Random Shape

`random shape` would draw images with random shapes. The whole image would rotate with some degree.

### parameters

- shapeNum: It indicates how many shapes you want to draw.

```go
rs := NewRandomShape(150)
```

![](../images/randomshape.png)

## Janus

`Janus` would draw an image with multiple circles split at its center with random noise in the horizontal direction.

### TODO

### parameters

## Contour Line

`Contour Line` uses the `perlin noise` to do some flow field.

### parameters

- lineNum: It indicates how many lines.

![](../images/contourline.png)

## Silk Sky

`Silk Sky` would draw an image with multiple circles converge to one point or one circle.

### parameters

- circleNum: The number of the circles in this drawing.
- sunRadius: The radius of the sun. The sun is a point/circle where other circles meet.

```go
silkSky := NewSilkSky(circleNum int, sunRadius float64)
```

![](../images/silksky.png)

## Julia

`Julia` is to draw a `Julia Set`. [Julia Set](https://en.wikipedia.org/wiki/Julia_set) is a math concept. You can define your own formula in this package.

### parameters

- fn: The custom julia set function.
- maxz: The maximum modulus length of a complex number.
- xaixs, yaixs: The range for the X-Y coordination used to mapping the julia set number to the real pixel of the image. These should be positive. It only indicates the first quadrant range.

```go
func julia1(z complex128) complex128 {
 c := complex(-0.1, 0.651)
 z = z*z + c
 return z
}
julia := arts.NewJulia(julia1, 40, 1.5, 1.5)
```

![](../images/julia.png)

## Noise Line

`Noise Line` draws some random line and circles based on `perlin noise`.

### parameters

- n: The number of random line.

```go
nl := arts.NewNoiseLine(1000)
```

![](../images/noiseline.png)

## Ocean Fish

`Ocean Fish` draws an ocean and some fishes in the center.

### parameters

- lineNum: The number of the line used to simulate the ocean wave.
- fishNum: The number of fish.

```go
o := arts.NewOceanFish(100, 8)
```

![](../images/oceanfish.png)

## Circle Loop2

`Circle loop2` draws a circle composed by colored circles.

### parameters

- depth: Control the number of circles.

```go
cl := arts.NewCircleLoop2(7)
```

![](../images/colorloop2.png)

## Pixel Hole

`Pixel Hole` draws a hole with colored dots.

### parameters

- dotN: The number of point in each iteration.

```go
ph := arts.NewPixelHole(60)
```

![](../images/pixelhole.png)

## Dots Wave

### parameters

- dotsN: The number of dots wave in the image.

```go
d := arts.NewDotsWave(300)
```

![](../images/dotswave.png)

## Circle Move

### parameters

- circleNum: The number of the circle in the image.

```go
cm := arts.NewCircleMove(1000)
```

![](../images/circlemove.png)

## Circle Noise

### parameters

- dotsN: The number of dot.
- colorMin: The minimum color.
- colorMax: The maximum color.

![](../images/circlenoise.png)

## Yarn

### parameters

- n: The number of the curve.

```go
y := arts.NewYarn(2000)
```

![](../images/yarn.png)

## Black Hole

### parameters

- circleN: The number of the circle.
- density: Control the density of the circle.
- circleGap: Identify the gap between two circles.

```go
b := arts.NewBlackHole(200, 400, 0.01)
```

![](../images/blackhole.png)

## Color Canva

### parameters

- seg:

```go
cc := arts.NewColorCanve(5)
```

![](../images/colorcanva.png)

## Domain Warping

Warping, or domain distortion is a very common technique in computer graphics for generating procedural textures and geometry. It's often used to pinch an object, stretch it, twist it, bend it, make it thicker or apply any deformation you want.

### parameters

- scale: Control the noise generator.
- xOffset: Control the noise generator.
- yOffset: Control the noise generator.
- fn: A function to mapping the `noise` to color.

```go
d := arts.NewDomainWrap(0.01, 4, 8, cmap)
```

![](../images/domainwarp.png)

## Perlin Perls

### parameters

- circleN: The number of circle on this image.
- dotsN: The number of dots in each circle. 
- colorMin: The minimum color.
- colorMax: The maximum color.

```go
pp := arts.NewPerlinPerls(10, 200, 40, 80
```

![](../images/perlinperls.png)

## Curl Flow

`Curl Flow` traces divergence-free curl-noise streamlines across the canvas with smooth organic ribbons and variable stroke widths.

### parameters

- lineNum: The number of streamlines to trace.
- stepNum: The number of integration steps along each streamline.
- noiseScale: The spatial frequency scale of the multi-octave curl noise field.

```go
cf := arts.NewCurlFlow(110, 36, 0.0045)
```

![](../images/curlflow.png)

## Sand Ring

`Sand Ring` renders concentric noisy rings using stochastic sand-spline grain deposition and additive luminous blending.

### parameters

- ringNum: The number of concentric deformed rings.
- grainsPerStep: The density of sand grains deposited per interpolation step.
- noiseScale: The amplitude of the radial Perlin noise deformation.

```go
sr := arts.NewSandRing(22, 22, 1.3)
```

![](../images/sandring.png)

## Watercolor

`Watercolor` simulates organic translucent watercolor washes by recursively subdividing and jittering polygons across multiple pigment layers.

### parameters

- shapeNum: The number of watercolor blotch shapes on the canvas.
- layers: The number of translucent pigment layers stacked per shape.
- subdivisions: The number of recursive edge subdivisions per polygon layer.
- roughness: Controls the edge displacement variance during subdivision.

```go
wc := arts.NewWatercolor(9, 22, 5, 0.32)
```

![](../images/watercolor.png)

## Guilloche

`Guilloche` generates intricate spirographic hypotrochoid and epitrochoid rosette patterns with phase-shifted harmonic envelopes and luminous interference.

### parameters

- curveNum: The number of phase-shifted guilloche curves in the family.
- majorR: The radius of the fixed outer circle.
- minorR: The radius of the rolling circle.
- penOffset: The distance of the drawing pen from the rolling circle center.

```go
g := arts.NewGuilloche(28, 175, 65, 115)
```

![](../images/guilloche.png)

## Clifford Nebula

`Clifford Nebula` renders a strange attractor density cloud (nebula/flam3 histogram rendering) using the Clifford strange attractor equations with log-density tone mapping and velocity-dependent chromaticity.

### parameters

- iterations: The number of strange attractor trajectory steps to accumulate.
- a, b, c, d: The four Clifford attractor control coefficients.

```go
cn := arts.NewCliffordNebula(1500000, -1.7, 1.8, -1.9, -0.4)
```

![](../images/cliffordnebula.png)

## Physarum

`Physarum` simulates a bioluminescent slime mold transport network with chemotaxis-driven agents, trail deposition, and 3x3 Gaussian diffusion and decay.

### parameters

- agentNum: The number of chemotaxis agents in the simulation.
- steps: The number of simulation steps.
- sensorAngle: The angle offset (in radians) of the left/right chemical sensors.
- turnAngle: The steering angle (in radians) when turning toward higher trail concentrations.

```go
p := arts.NewPhysarum(45000, 110, 0, 0)
```

![](../images/physarum.png)

## Differential Growth

`Differential Growth` simulates organic coral and lichen-like folding loops via spring attraction, local repulsion, and dynamic edge subdivision, rendering history trails as luminous strata.

### parameters

- steps: The number of growth simulation iterations.
- maxNodes: The maximum number of vertices allowed in the closed loop.
- minDist: The target equilibrium spring length between adjacent nodes.
- maxDist: The edge length threshold above which a new midpoint node is inserted.
- repulsionRadius: The spatial radius within which non-adjacent nodes repel each other.

```go
dg := arts.NewDifferentialGrowth(220, 1600, 3.5, 7.5, 18.0)
```

![](../images/differentialgrowth.png)

## Chladni

`Chladni` simulates cymatic standing-wave resonance plates where stochastic particles migrate toward zero-amplitude nodal lines of 2D Chladni eigenmodes.

### parameters

- particleNum: The number of acoustic sand particles to simulate.
- m, n: The harmonic mode numbers of the standing wave.
- a, b: The superposition weights of the two orthogonal eigenmodes.

```go
ch := arts.NewChladni(90000, 7, 3, 1.0, -1.0)
```

![](../images/chladni.png)

## Voronoi Crystal

`Voronoi Crystal` generates Lloyd-relaxed Voronoi cellular stained-glass crystals with directional facet shading, inner sub-facets, and glowing mineral veins.

### parameters

- cellNum: The number of Voronoi seed sites.
- relaxSteps: The number of Lloyd centroidal relaxation iterations.

```go
vc := arts.NewVoronoiCrystal(85, 4)
```

![](../images/voronoicrystal.png)

## Ink Landscape

`Ink Landscape` generates traditional East Asian *Shan Shui* ink-wash mountain landscapes with atmospheric fog perspective, FBM ridgelines, vertical *cunfa* texture strokes, and a glowing sun/moon disc.

### parameters

- layerNum: The number of receding mountain ridgeline layers.
- roughness: Controls the fractal Brownian motion terrain relief amplitude.

```go
il := arts.NewInkLandscape(8, 0.45)
```

![](../images/inklandscape.png)

## Gray Scott

`Gray Scott` simulates reaction-diffusion morphogenesis (Turing patterns) on a 2D chemical grid with spatial parameter gradients and 3D normal-mapped specular lighting.

### parameters

- steps: The number of reaction-diffusion PDE integration steps.
- feed: The base chemical feed rate `F`.
- kill: The base chemical kill rate `k`.

```go
gs := arts.NewGrayScott(3200, 0.037, 0.060)
```

![](../images/grayscott.png)

## Lissajous Ribbon

`Lissajous Ribbon` renders 3D phase-evolving harmonic Lissajous silk ribbons with perspective projection, depth-modulated stroke weights, and additive interference glow.

### parameters

- curves: The number of phase-shifted harmonic ribbon layers.
- freqX, freqY, freqZ: The 3D harmonic oscillation frequencies along X, Y, and Z axes.

```go
lr := arts.NewLissajousRibbon(140, 3.0, 4.0, 5.0)
```

![](../images/lissajousribbon.png)

## Apollonian Gasket

`Apollonian Gasket` generates recursive fractal circle packings using Descartes' Circle Theorem and complex Descartes centers with glowing nested rings and jewel-like shading.

### parameters

- maxDepth: The maximum recursion depth for Soddy circle subdivision.
- minRadius: The minimum pixel radius threshold for packed circles.

```go
ag := arts.NewApollonianGasket(7, 2.5)
```

![](../images/apolloniangasket.png)

## Space Colonization

`Space Colonization` grows organic bioluminescent mycelial and vascular branching networks toward nutrient attractors, with Strahler-like branch thickness tapering and glowing spore tips.

### parameters

- attractorNum: The number of nutrient attractor points distributed across the canvas.
- steps: The number of network growth iterations.
- stepDist: The branch extension step length per iteration.
- killDist: The attraction radius within which attractors influence growing nodes.

```go
sc := arts.NewSpaceColonization(1800, 160, 6.0, 55.0)
```

![](../images/spacecolonization.png)

## Truchet Flow

`Truchet Flow` constructs multi-scale quadtree Smith-Truchet quarter-circle tilings with interlocking multi-band ribbons and under/over weave shadows.

### parameters

- baseGrid: The initial coarse grid resolution along each axis.
- maxDepth: The maximum quadtree subdivision depth.

```go
tf := arts.NewTruchetFlow(6, 3)
```

![](../images/truchetflow.png)

## Aurora Wave

`Aurora Wave` renders boreal geomagnetic light curtains and starfields using FBM-warped vertical ray deposition, altitude-based spectral transitions, and water reflections.

### parameters

- curtainNum: The number of overlapping aurora ribbon curtains.
- ribbonSteps: The horizontal sampling density along each aurora curtain.
- turbulence: Controls the FBM fold amplitude and curtain undulation.

```go
aw := arts.NewAuroraWave(4, 220, 1.0)
```

![](../images/aurorawave.png)

## Fractal Flame

`Fractal Flame` implements Scott Draves' Iterated Function System (IFS) cosmic flame algorithm with non-linear variations (sinusoidal, spherical, swirl, horseshoe, handkerchief), dihedral rotational symmetry, and log-density tone mapping.

### parameters

- iterations: The number of chaos-game IFS trajectory iterations to accumulate.
- symmetry: The dihedral rotational symmetry order.

```go
ff := arts.NewFractalFlame(1800000, 5)
```

![](../images/fractalflame.png)

## Joy Division

`Joy Division` renders pulsar elevation ridgelines inspired by CP 1919 (*Unknown Pleasures*) with painter's algorithm horizon occlusion, FBM ridge synthesis, and luminous crest strokes.

### parameters

- lineNum: The number of horizontal pulsar scanlines stacked vertically.
- amplitude: Controls the vertical ridge peak elevation multiplier.
- frequency: Controls the horizontal FBM spatial frequency of the ridges.

```go
jd := arts.NewJoyDivision(72, 1.0, 1.0)
```

![](../images/joydivision.png)

## Boids Flock

`Boids Flock` simulates Craig Reynolds' emergent flocking choreography (separation, alignment, cohesion, and vortex attractors) and renders tapered calligraphic silk ribbon trails with glowing heads.

### parameters

- boidNum: The number of autonomous boid agents in the flock.
- steps: The number of simulation steps recorded along each trajectory.
- perceptionRadius: The neighborhood radius within which boids align, cohere, and separate.

```go
bf := arts.NewBoidsFlock(240, 140, 52.0)
```

![](../images/boidsflock.png)

## Islamic Star

`Islamic Star` generates Moroccan *Zellige* and Persian *Girih* rosettes using Hankin's polygons-in-contact method on an octagonal/square tessellation with over-under woven gold-leaf strapwork.

### parameters

- gridSize: The number of tiling cells along each axis of the tessellation.
- contactAngle: The Hankin ray contact angle (in degrees) controlling star point geometry.
- strapWidth: The pixel width of the woven interlacing ribbon straps.

```go
is := arts.NewIslamicStar(4, 67.5, 4.5)
```

![](../images/islamicstar.png)

## Delaunay Stained

`Delaunay Stained` constructs a Bowyer-Watson Delaunay triangulation stained-glass mosaic with 3D normal-mapped facet illumination, inner jewel sub-facets, and leaded gold-vein borders.

### parameters

- siteNum: The number of seed vertices in the triangulation.
- jitter: Controls vertex displacement from a stratified radial/grid distribution.

```go
ds := arts.NewDelaunayStained(220, 0.65)
```

![](../images/delaunaystained.png)

## Phyllotaxis

`Phyllotaxis` generates golden-angle botanical spiral primordia (Vogel's model) with Fibonacci parastichy veins, shaded 3D botanical scales/florets, and bioluminescent pollen highlights.

### parameters

- seedCount: The number of botanical primordia florets arranged along the spiral.
- divergenceAngle: The divergence angle in degrees between successive florets (typically the golden angle `137.50776405`).
- scaleFactor: The radial spacing constant scaling the square-root spiral radius.

```go
pt := arts.NewPhyllotaxis(420, 137.50776405, 11.5)
```

![](../images/phyllotaxis.png)

## Poincare Disk

`Poincare Disk` generates Escher-inspired hyperbolic `{p, q}` tessellations inside the Poincaré disk using Möbius gyrovector transformations, geodesic circular arcs, and jewel-like cell shading.

### parameters

- p: The number of sides of each hyperbolic polygon (`(p-2)*(q-2) > 4`).
- q: The number of polygons meeting at each vertex.
- depth: The recursion depth of Möbius edge reflections across geodesic arcs.

```go
pd := arts.NewPoincareDisk(7, 3, 5)
```

![](../images/poincaredisk.png)

## Suminagashi

`Suminagashi` simulates Japanese floating-ink marbling using area-preserving radial fluid lens deformations, comb-tine rake advection, and curl-noise micro-turbulence on Washi paper.

### parameters

- dropCount: The number of concentric ink drops deposited into the water bath.
- combPasses: The number of directional comb-rake advection passes across the surface.
- swirlStrength: Controls the curl-noise vortex and tine displacement intensity.

```go
sm := arts.NewSuminagashi(48, 7, 1.0)
```

![](../images/suminagashi.png)

## Aizawa Attractor

`Aizawa Attractor` integrates the 3D Aizawa chaotic strange attractor and projects millions of trajectory samples through a thin-lens camera with Depth-of-Field (DoF) circle-of-confusion bokeh splatting.

### parameters

- iterations: The number of 4th-order Runge-Kutta trajectory steps to accumulate.
- dofStrength: Controls the camera aperture and Depth-of-Field bokeh blur radius.

```go
aa := arts.NewAizawaAttractor(900000, 1.0)
```

![](../images/aizawaattractor.png)

## Penrose Tiling

`Penrose Tiling` constructs 5-fold aperiodic quasicrystal P2/P3 tilings via recursive Robinson golden-triangle deflation, decorated with De Bruijn Ammann bars, shaded facets, and golden vertices.

### parameters

- subdivisions: The number of golden-ratio Robinson triangle deflation generations.

```go
pt := arts.NewPenroseTiling(6)
```

![](../images/penrosetiling.png)

## Isometric City

`Isometric City` generates a *Monument Valley*-inspired 2.5D axonometric architectural citadel with tiered towers, courtyards, arched colonnades, sky-bridges, staircases, and directional sun/shadow illumination.

### parameters

- gridSize: The number of axonometric city blocks along each horizontal axis.
- density: Controls structural height variation, bridge connectivity, and architectural density.

```go
ic := arts.NewIsometricCity(11, 1.0)
```

![](../images/isometriccity.png)

## DLA Frost

`DLA Frost` simulates anisotropic 6-fold Diffusion-Limited Aggregation (DLA) crystal dendrite growth with age-stratified Oklab ice gradients, specular crystal facets, and bioluminescent frost tips.

### parameters

- particleCount: The target number of aggregated crystal particles in the cluster.
- stickiness: Controls the 6-fold hexagonal dendritic anisotropy and sticking probability.

```go
df := arts.NewDLAFrost(18000, 0.55)
```

![](../images/dlafrost.png)

## Impasto Flow

`Impasto Flow` renders multi-vortex fluid dynamics with dense fibrous impasto brushstrokes, 3D specular ridge highlights, and dark ambient troughs.

### parameters

- strokeCount: The number of layered fibrous impasto brush ribbons to trace.
- steps: The number of advection integration steps per stroke.
- fieldScale: Controls the spatial frequency of the curl-noise and vortex velocity field.

```go
iflow := arts.NewImpastoFlow(3200, 520, 0.0032)
```

![](../images/impastoflow.png)

## Voxel Terrain

`Voxel Terrain` generates an isometric micro-voxel stepped topographic canyon with stratified thermal/oceanic contour bands and directional sun-cast shadows.

### parameters

- gridRes: The horizontal resolution of the isometric voxel heightfield grid.
- heightScale: Controls the vertical terrace extrusion multiplier and cliff relief.
- contrast: Controls the shadow depth and top/side facet illumination contrast.

```go
vt := arts.NewVoxelTerrain(340, 2.6, 1.0)
```

![](../images/voxelterrain.png)

## Packed Capsules

`Packed Capsules` generates a multi-scale collision-free packing of oriented flow-aligned capsules, target rings, and micro-dots with crisp ink outlines and elevation drop shadows.

### parameters

- capsuleCount: The number of candidate capsules and circles to pack into the flow field.
- maxScale: The maximum size multiplier for primary focal capsules.
- minScale: The minimum size multiplier for interstitial micro-capsules and dots.

```go
pc := arts.NewPackedCapsules(2200, 7.2, 3.6)
```

![](../images/packedcapsules.png)

## Orphic Discs

`Orphic Discs` creates Robert & Sonia Delaunay-inspired Orphic Cubism compositions with interlocking eccentric target discs, quadrant chord splits, and stippled gouache paper grain.

### parameters

- discCount: The number of nested eccentric disc assemblies distributed across the canvas.

```go
od := arts.NewOrphicDiscs(34)
```

![](../images/orphicdiscs.png)

## Nautilus Spiral

`Nautilus Spiral` constructs a golden logarithmic nautilus shell cross-section with curved hydrostatic septa, stippled biomineral chambers, and a warm Voronoi mosaic backdrop.

### parameters

- turns: The number of full logarithmic spiral revolutions.
- chambersPerTurn: The number of subdivided shell chambers per revolution.

```go
ns := arts.NewNautilusSpiral(5, 68)
```

![](../images/nautilusspiral.png)

## Mosaic Sun

`Mosaic Sun` renders a stained-glass mosaic solar mandala with radiating alternating warm/cool rays, concentric ring tesserae, and swirling starry sky corona arcs.

### parameters

- ringCount: The number of concentric mosaic tile rings radiating from the solar core.
- rayDensity: Controls the angular subdivision density of the radiating solar beams.

```go
ms := arts.NewMosaicSun(32, 1.0)
```

![](../images/mosaicsun.png)

## Tangent Cones

`Tangent Cones` renders 3D conical relief discs with eccentric apexes, tangent-wrap angular shading, cast drop shadows, and fine radial/concentric engraving rings.

### parameters

- coneCount: The number of non-overlapping and nested 3D conical discs.

```go
tc := arts.NewTangentCones(26)
```

![](../images/tangentcones.png)

## Mosaic Vortex

`Mosaic Vortex` renders a Starry-Night-inspired swirling sky vortex of anisotropic mosaic tesserae, a low-poly crystal crescent moon, a pinwheel star eye, rolling twilight hills, and a faceted cypress spire.

### parameters

- ringSteps: The number of concentric warped mosaic courses in the primary sky vortex.
- brickScale: Controls the size multiplier of the mosaic bricks and grout insets.

```go
mv := arts.NewMosaicVortex(34, 1.0)
```

![](../images/mosaicvortex.png)

## Mosaic Wave

`Mosaic Wave` renders a Ukiyo-e-inspired Great Cresting Wave of flow-aligned mosaic courses, geometric low-poly sea-foam claws, a faceted crimson sun disc, and a snow-capped Mount Fuji peak.

### parameters

- waveCourses: The number of flow-aligned mosaic wave courses from crest to foreground trough.
- brickScale: Controls the size multiplier of the mosaic bricks and grout insets.

```go
mw := arts.NewMosaicWave(32, 1.0)
```

![](../images/mosaicwave.png)

## Mosaic Canyon

`Mosaic Canyon` renders stratified terracotta and ochre canyon cliffs framing a winding turquoise and gold river beneath a blazing low-poly eclipse sun.

### parameters

- strataSteps: The number of geological stratum courses across the canyon walls.
- brickScale: Controls the size multiplier of the mosaic bricks and grout insets.

```go
mc := arts.NewMosaicCanyon(32, 1.0)
```

![](../images/mosaiccanyon.png)

## Mosaic Lotus

`Mosaic Lotus` renders a monumental low-poly stained-glass lotus mandala over concentric jade-and-turquoise pond ripples, sinuous golden koi flow ribbons, and faceted emerald lily pads.

### parameters

- petals: The number of lotus petals per mandala ring.
- brickScale: Controls the size multiplier of the mosaic bricks and grout insets.

```go
ml := arts.NewMosaicLotus(12, 1.0)
```

![](../images/mosaiclotus.png)

## Cloisonne Enamel

`Cloisonne Enamel` renders an Imperial Jingtai-Blue (景泰蓝) cloisonné enamel medallion with double-stroked gilded brass wire filigree, vitreous enamel meniscus shading, auspicious Ruyi cloud scales, and lotus petals.

### parameters

- rings: The number of concentric enamel and Ruyi cloud rings.
- petals: The number of lotus petals per medallion ring.

```go
ce := arts.NewCloisonneEnamel(6, 12)
```

![](../images/cloisonneenamel.png)

## Woodblock Wave

`Woodblock Wave` renders a polychrome Ukiyo-e woodblock print (锦绘版画) with bokashi ink gradation, carved woodgrain hatch lines, a vermilion sun with drifting clouds, Mount Fuji, a wooden sail ship, and rolling engraved sea swells.

### parameters

- ridgeLayers: The number of foreground wood-engraved wave swell layers.
- waveLines: The total density of carved woodblock engraving lines across the swells.

```go
ww := arts.NewWoodblockWave(5, 42)
```

![](../images/woodblockwave.png)

## Art Deco Sunburst

`Art Deco Sunburst` renders a 1920s Chrysler-and-Metropolis-inspired Art Deco poster with brushed brass sunburst sectors, scalloped arch crowns, bilateral stepped ziggurat skyscrapers, and fountain fans.

### parameters

- rayCount: The number of radiating Art Deco sunburst sectors.
- archTiers: The number of concentric scalloped Chrysler arch tiers around the solar core.

```go
ad := arts.NewArtDecoSunburst(36, 7)
```

![](../images/artdecosunburst.png)

## Stained Rose Window

`Stained Rose Window` renders a Chartres-and-Notre-Dame-inspired Gothic Cathedral Rose Window with backlit jewel-toned stained-glass compartments, Gothic pointed-arch lancets, oculus medallions, and heavy lead-came ironwork.

### parameters

- petals: The number of primary radial Gothic lancet sectors.
- rings: The number of concentric stained-glass tracery rings.

```go
sr := arts.NewStainedRoseWindow(12, 5)
```

![](../images/stainedrosewindow.png)

## Even Streamlines

`Even Streamlines` renders a celestial astrolabe and multi-vortex dipole chart using Jobard-Lefer evenly-spaced streamlines, inverted SDF clip masks, and 3D beveled planetary orbs.

### parameters

- dSep: The minimum seed separation distance between streamlines in pixels.
- dTest: The minimum termination distance during RK4 streamline integration.

```go
es := arts.NewEvenStreamlines(7.5, 3.9)
```

![](../images/evenstreamlines.png)

## Marching Isolines

`Marching Isolines` renders stepped Huanglong-inspired karst travertine pools and topographic terraces using Marching Squares contour extraction, 3D elevation drop shadows, and gilded rims.

### parameters

- levels: The number of stepped topographic elevation terraces.
- noiseScale: Controls the spatial frequency of the domain-warped scalar elevation field.

```go
mi := arts.NewMarchingIsolines(16, 1.0)
```

![](../images/marchingisolines.png)

## Origami Tessellation

`Origami Tessellation` renders a 3D Miura-ori and starburst diamond folded paper sculpture with analytical 3D normal Lambertian/Blinn-Phong shading, valley crease ambient occlusion, and gilded mountain ridges.

### parameters

- cols: The number of horizontal origami crease cells.
- rows: The number of vertical origami crease cells.
- foldDepth: Controls the 3D pleat extrusion amplitude.

```go
ot := arts.NewOrigamiTessellation(14, 14, 1.0)
```

![](../images/origamitessellation.png)

## Mondrian Subdivision

`Mondrian Subdivision` renders a Bauhaus / Constructivist 2.5D relief composition using golden-ratio KD-tree subdivision, sub-pixel clip mask stacks, and 2D SDF drop shadows and bevels.

### parameters

- depth: The maximum recursion depth of the golden-ratio KD-tree subdivision.
- pad: The structural frame thickness between adjacent chambers.

```go
ms := arts.NewMondrianSubdivision(4, 6.0)
```

![](../images/mondriansubdivision.png)

## Ammann Beenker

`Ammann Beenker` renders an 8-fold octagonal Ammann-Beenker aperiodic quasicrystal tessellation of squares and 45-degree star rhombi using De Bruijn's 4-grid dual projection, cloisonné enamel shading, and golden Ammann bars.

### parameters

- depth: Controls the quasicrystal grid density and tile scale.

```go
ab := arts.NewAmmannBeenker(5)
```

![](../images/ammannbeenker.png)

## Sashiko Weave

`Sashiko Weave` renders a Japanese Boro indigo textile patchwork quilted with 3D twisted Sashiko running-stitch embroidery (Asanoha hemp leaf, Seigaiha ocean waves, Shippo seven treasures, and Kikko lattices).

### parameters

- gridSize: The number of Boro fabric patches along each axis.

```go
sw := arts.NewSashikoWeave(3)
```

![](../images/sashikoweave.png)

## Magnetic Dipole

`Magnetic Dipole` renders an orthogonal electromagnetic field chart combining Marching Squares equipotential rings, Jobard-Lefer RK4 dipole field lines, and 3D beveled plasma pole cores.

### parameters

- polesN: The number of alternating positive and negative electromagnetic poles.
- linesPerPole: Controls the streamline density around the poles.

```go
md := arts.NewMagneticDipole(6, 28)
```

![](../images/magneticdipole.png)

## Newton Basin

`Newton Basin` renders a complex Newton-Raphson root-finding fractal rosette with 2x2 SSAA, smooth exponential convergence shading, and 3D pleated silk normal lighting.

### parameters

- degree: The polynomial degree $n$ of $P(z) = z^n - 1$.
- maxIter: The maximum number of complex Newton-Raphson iterations per sample.

```go
nb := arts.NewNewtonBasin(6, 48)
```

![](../images/newtonbasin.png)

## Vortex Fluid

`Vortex Fluid` simulates Jovian atmospheric bands and Kármán vortex streets using backward Lagrangian RK4 advection of Rankine vortices, 3D cloud-top relief lighting, and Marching Squares filaments.

### parameters

- vorticesN: The number of counter-rotating Rankine vortices in the atmospheric flow.
- steps: The number of backward RK4 advection steps.

```go
vf := arts.NewVortexFluid(9, 18)
```

![](../images/vortexfluid.png)

## Cyclic Automata

`Cyclic Automata` renders Belousov-Zhabotinsky chemical reaction spiral waves and excitable media phase fields with branch-cut-free complex phasor superposition, 3D Blinn-Phong shading, and Marching Squares contours.

### parameters

- states: The number of quantized excitable media chemical states.
- steps: Controls the spiral wave evolution density.

```go
ca := arts.NewCyclicAutomata(14, 120)
```

![](../images/cyclicautomata.png)

## Circuit WFC

`Circuit WFC` synthesizes a gilded silicon wafer and cyberpunk PCB architecture using constraint-propagated octilinear (0/45/90-degree) trace routing, 3D beveled QFP microprocessor dies, and plated through-hole vias.

### parameters

- gridSize: The resolution of the octilinear PCB routing lattice.
- busCount: The number of secondary bus traces routed across the board.

```go
cw := arts.NewCircuitWFC(28, 64)
```

![](../images/circuitwfc.png)

## Asemic Calligraphy

`Asemic Calligraphy` renders an Eastern cursive ink scroll (狂草书法长卷) on ruled Xuan paper with spring-mass brush dynamics, flying-white (Feibai) bristle splits, and vermilion artist seals.

### parameters

- cols: The number of vertical Zhisi-ruled calligraphy columns.
- glyphsPerCol: The number of connected cursive glyphs per column.

```go
ac := arts.NewAsemicCalligraphy(6, 5)
```

![](../images/asemiccalligraphy.png)

## Buddhabrot

`Buddhabrot` renders a 3-channel spectral Nebulabrot probability density cloud using boundary importance sampling, bilateral symmetry, and Oklab false-color HDR tone mapping.

### parameters

- samplesN: The number of candidate complex C trajectories to sample.
- maxIter: The maximum escape iteration threshold.

```go
bb := arts.NewBuddhabrot(450000, 360)
```

![](../images/buddhabrot.png)

## Lyapunov Fractal

`Lyapunov Fractal` renders a Markus-Lyapunov logistic stability exponent landscape with 3D metallic gold and turquoise bevel shading over deep cobalt and crimson chaos regions.

### parameters

- seq: The periodic A/B forcing sequence (e.g., `"AABAB"`).
- maxIter: The number of logistic map iterations per pixel.

```go
lf := arts.NewLyapunovFractal("AABAB", 84)
```

![](../images/lyapunovfractal.png)

## Dunhuang Apsara

`Dunhuang Apsara` renders a Tang-Dynasty Dunhuang Mogao Cave caisson ceiling (敦煌莫高窟盛唐藻井) with recessed square-diamond coffers, Baoxianghua lotus medallions, pearl chains, and flying celestial silk ribbons.

### parameters

- ribbons: The number of flying celestial silk ribbons swirling around the medallion.
- haloRings: The number of concentric decorative coffer and lotus tiers.

```go
da := arts.NewDunhuangApsara(8, 5)
```

![](../images/dunhuangapsara.png)

## Celtic Knotwork

`Celtic Knotwork` renders an illuminated Book-of-Kells-inspired interlaced knotwork tapestry with exact alternating over-under strand crossings, umbral occlusion shadows, and gilded borders.

### parameters

- gridSize: The resolution of the interlaced knotwork grid.
- ribbonWidth: Controls the width multiplier of the 4-layer illuminated manuscript ribbons.

```go
ck := arts.NewCelticKnotwork(8, 1.0)
```

![](../images/celticknotwork.png)

## Gyroid Surface

`Gyroid Surface` raymarches a 3D Schoen Gyroid triply periodic minimal surface (TPMS) bounded inside a sculpted sphere with two-sided Oklab iridescence, ambient occlusion, and specular highlights.

### parameters

- scaleFreq: The spatial frequency of the 3D Gyroid lattice.
- thickness: The half-thickness of the minimal surface shell.

```go
gs := arts.NewGyroidSurface(4.2, 0.085)
```

![](../images/gyroidsurface.png)

## Lichtenberg Tree

`Lichtenberg Tree` renders a high-voltage dielectric breakdown Lichtenberg lightning figure captured inside a beveled obsidian-sapphire acrylic block with Strahler charge-flux thickness scaling and HDR plasma glow.

### parameters

- branches: The maximum recursion depth of the dielectric breakdown leader tree.
- roughness: Controls the lateral jagged displacement of the lightning channels.

```go
lt := arts.NewLichtenbergTree(9, 1.0)
```

![](../images/lichtenbergtree.png)

## Persian Tilework

`Persian Tilework` renders an Isfahan-inspired Persian Muqarnas (stalactite vault) dome and Haft-Rangi glazed tile mandala with 16-fold Shamsa starbursts, pointed lancet niches, and golden Islimi arabesques.

### parameters

- symmetry: The rotational symmetry order of the dome (e.g., 16).
- rings: The number of concentric Muqarnas vault tiers.

```go
pt := arts.NewPersianTilework(16, 6)
```

![](../images/persiantilework.png)

## Champleve Enamel

`Champleve Enamel` renders a Warring States (战国错金银嵌绿松石青铜鉴) gold, silver, and turquoise inlaid bronze mirror with cloud-and-thunder spirals (云雷纹), interlocking dragon scrolls, and cabochon turquoise bosses.

### parameters

- symmetry: The rotational symmetry order of the inlaid scroll bands.
- ringCount: The number of concentric mirror ornament rings.

```go
ce := arts.NewChampleveEnamel(8, 4)
```

![](../images/champleveenamel.png)

## Halvorsen Attractor

`Halvorsen Attractor` integrates the 3D cyclic-symmetric Halvorsen chaotic strange attractor along its $(1,1,1)$ trisector axis with thin-lens depth-of-field bokeh and 3-channel spectral velocity density mapping.

### parameters

- pointsN: The number of 4th-order Runge-Kutta integration steps.
- alpha: The damping parameter $a$ of the Halvorsen system (default `1.4`).

```go
ha := arts.NewHalvorsenAttractor(1200000, 1.4)
```

![](../images/halvorsenattractor.png)

## Hyperbolic Fuchsian

`Hyperbolic Fuchsian` renders an *Indra's Pearls* Kleinian/Fuchsian Schottky circle-inversion limit set with 2x2 SSAA, conformal derivative lighting, and 3D spherical orbit-trap pearls.

### parameters

- maxIter: The maximum circle-inversion word depth.
- zoom: The complex-plane zoom multiplier.

```go
hf := arts.NewHyperbolicFuchsian(36, 1.0)
```

![](../images/hyperbolicfuchsian.png)

## Abelian Sandpile

`Abelian Sandpile` computes the exact Bak-Tang-Wiesenfeld Abelian Sandpile self-organized criticality fractal and toppling odometer field with 3D surface normal shading and crystal facets.

### parameters

- grains: The number of sand grains dropped onto the lattice before toppling relaxation.

```go
as := arts.NewAbelianSandpile(260000)
```

![](../images/abeliansandpile.png)

## Kuramoto Wave

`Kuramoto Wave` simulates a 2D coupled phase-oscillator chimera field with topological vortex/antivortex defects, branch-cut-free cyclic Oklab shading, 3D Blinn-Phong phase ridges, and Jobard-Lefer evenly-spaced phase-gradient streamlines.

### parameters

- defectsN: The number of topological vortex and antivortex phase singularities.
- streamlines: Target streamline density parameter.

```go
kw := arts.NewKuramotoWave(8, 180)
```

![](../images/kuramotowave.png)

## Ford Circles

`Ford Circles` renders a conformal modular-group Farey-sequence and Ford-circle tangency gasket where circles $C(p/q)$ of radius $1/(2q^2)$ are mutually tangent iff $|ps - qr| = 1$.

### parameters

- maxDenom: The maximum Farey fraction denominator $Q$.

```go
fc := arts.NewFordCircles(14)
```

![](../images/fordcircles.png)

## Quantum Billiard

`Quantum Billiard` renders Berry-Heller quantum chaos random-wave eigenfunctions and scarred probability densities $\Psi(x,y) = \sum c_m e^{i \mathbf{k}_m \cdot \mathbf{r}}$ alongside Bohmian quantum probability-current streamlines $\mathbf{J} = \text{Im}(\Psi^* \nabla \Psi)$.

### parameters

- modesN: The number of superposed plane-wave eigenstates on the energy shell.
- waveNumber: Multiplier for the de Broglie wavenumber $k_0$.

```go
qb := arts.NewQuantumBilliard(48, 1.0)
```

![](../images/quantumbilliard.png)

## Riemann Zeta

`Riemann Zeta` renders a complex phase portrait of the Riemann Zeta function $\zeta(s)$ across the critical strip $\text{Re}(s) = \frac{1}{2}$ using Borwein's Chebyshev-accelerated Dirichlet series, 3D log-modulus contour relief, $\text{Re}\,\zeta = 0 / \text{Im}\,\zeta = 0$ orthogonal contours, and Jobard-Lefer Newton-flow streamlines converging onto the non-trivial zeros.

### parameters

- termsN: The number of Borwein Chebyshev acceleration terms.
- phaseRays: The number of iso-phase rays per $2\pi$ cycle.

```go
rz := arts.NewRiemannZeta(26, 16)
```

![](../images/riemannzeta.png)

## Hopf Fibration

`Hopf Fibration` renders the 3D stereographic projection of the $S^3 \to S^2$ Hopf fibration into linked Villarceau circles sweeping nested Clifford tori with true 3D depth-sorted occlusion and tubular shading.

### parameters

- toriN: The number of nested Clifford torus shells.
- fibersPerTorus: The base number of linked Villarceau fiber circles per torus shell.

```go
hf := arts.NewHopfFibration(4, 24)
```

![](../images/hopffibration.png)

## Thomas Attractor

`Thomas Attractor` integrates René Thomas's 3D cyclically symmetric labyrinth chaotic strange attractor ($\dot{x} = \sin y - b x$) with 6-fold octahedral symmetry permutations, thin-lens DoF bokeh, and spectral density mapping.

### parameters

- pointsN: The total number of 4th-order Runge-Kutta integration steps.
- dampingB: The dissipation constant $b$ (default `0.19`).

```go
ta := arts.NewThomasAttractor(900000, 0.19)
```

![](../images/thomasattractor.png)

## Faraday Waves

`Faraday Waves` simulates 12-fold dodecagonal quasicrystalline Faraday capillary standing waves with resonant triad coupling, analytical 3D normal Blinn-Phong liquid-metal shading, and Marching Squares contours.

### parameters

- symmetry: The rotational quasicrystal symmetry order (default `12`).
- harmonicScale: Spatial frequency multiplier for the capillary wave vectors.

```go
fw := arts.NewFaradayWaves(12, 1.0)
```

![](../images/faradaywaves.png)

## Mobius Loxodrome

`Mobius Loxodrome` applies a conformal double-spiral Möbius transformation to a doubly-periodic hexagonal Doyle lattice, mapping cylinder circles to exact tangent 3D jewel spheres spiraling out of a source pole and plunging into a sink pole.

### parameters

- arms: The number of loxodromic spiral arms around the poles.
- spheresPerArm: The number of conformal sphere steps along each spiral arm.

```go
ml := arts.NewMobiusLoxodrome(14, 44)
```

![](../images/mobiusloxodrome.png)

## Lagrangian Coherent

`Lagrangian Coherent` computes the forward and backward Finite-Time Lyapunov Exponent (FTLE) fields from the Cauchy-Green strain tensor $\mathbf{C} = (\nabla \Phi_0^T)^\top (\nabla \Phi_0^T)$ of a chaotic double-gyre vortex flow, revealing intersecting repelling and attracting Lagrangian Coherent Structures (homoclinic/heteroclinic tangles).

### parameters

- advSteps: The number of RK4 advection steps for the flow map $\Phi_0^T$.
- ftlScale: Velocity and strain amplification multiplier.

```go
lc := arts.NewLagrangianCoherent(18, 1.0)
```

![](../images/lagrangiancoherent.png)

## Hydraulic Erosion

`Hydraulic Erosion` simulates particle-based physical hydraulic erosion (32,000 rain droplets carving dendritic gullies, alluvial fans, and braided glacial river valleys) and renders the eroded heightfield with a 2x2 SSAA floating-horizon 3D renderer.

### parameters

- dropletsN: The number of simulated erosion rain droplets.
- erosionStrength: Multiplier for sediment capacity and bedrock erosion rate.

```go
he := arts.NewHydraulicErosion(32000, 1.0)
```

![](../images/hydraulicerosion.png)

## Basalt Columns

`Basalt Columns` renders an isometric 3D hexagonal basalt columnar jointing cliff and volcanic magma fissure canyon (巨人堤道六棱玄武岩柱状节理与熔岩海蚀峡谷) with painter-sorted 3D hexagonal prisms.

### parameters

- hexRings: The radial ring count of the axial hexagonal column lattice.
- pillarRelief: Vertical elevation multiplier for the basalt columns.

```go
bc := arts.NewBasaltColumns(16, 1.0)
```

![](../images/basaltcolumns.png)

## Sand Dunes

`Sand Dunes` renders a 2x2 SSAA 3D desert landscape of Aeolian barchan and star sand dunes (巴丹吉林新月形沙丘链与大漠风波纹) with knife-edge sinuous ridge crests, golden-hour windward ripples, and deep ultramarine leeward slip-face shadows.

### parameters

- dunesN: The number of primary barchan/transverse dune ridges.
- windShear: Lateral FBM warp multiplier for the sinuous dune crests.

```go
sd := arts.NewSandDunes(7, 1.0)
```

![](../images/sanddunes.png)

## Bathymetric Chart

`Bathymetric Chart` renders an oceanographic bathymetric relief chart of an abyssal subduction trench, volcanic island arc, and coral atoll shelf with 22 stepped depth shelves, 3D underwater cast shadows, Marching Squares isobaths, and a nautical degree frame.

### parameters

- isobaths: The number of stepped bathymetric depth shelves and contour levels.
- seamounts: The number of volcanic seamount centers along the island arc.

```go
bc := arts.NewBathymetricChart(22, 7)
```

![](../images/bathymetricchart.png)

## Wireframe Terrain

`Wireframe Terrain` renders a 3D perspective-projected triangulated alpine glacier and fjord mesh with analytical 3D facet normal shading, glowing wireframe edges, and aurora sky reflections.

### parameters

- gridRes: The resolution of the triangulated terrain mesh ($N \times N$).
- reliefScale: Vertical elevation multiplier for the alpine peaks.

```go
wt := arts.NewWireframeTerrain(76, 1.0)
```

![](../images/wireframeterrain.png)

## Concentric Morph

`Concentric Morph` renders a Vera Molnár-inspired order-to-disorder grid where terracotta concentric squares at the diagonal corners morph into warm ivory concentric circles and scatter into cerulean/teal geometric clouds along an anti-diagonal entropy trough.

### parameters

- gridCols: Number of horizontal grid columns.
- gridRows: Number of vertical grid rows.
- disorder: Multiplier for positional scatter and eccentric ring drift in the disordered band.

```go
cm := arts.NewConcentricMorph(18, 18, 1.0)
```

![](../images/concentricmorph.png)

## Vortex Impasto

`Vortex Impasto` renders a ragged deckle-edged museum canvas covered in 22,000+ swirling multi-vortex bristle strokes across golden-yellow, turquoise, cerulean, and dark forest-charcoal color domains, with tiny specular pinpoint highlights inside vortex eyes.

### parameters

- vortexCount: Number of micro-vortex eddy centers across the canvas.
- strokeCount: Total number of layered curved bristle ribbons.
- curlStrength: Multiplier for curl-noise and vortex spiral velocity.

```go
vi := arts.NewVortexImpasto(46, 22000, 1.0)
```

![](../images/vorteximpasto.png)

## Sliced Pebbles

`Sliced Pebbles` renders a mid-century modern $N \times N$ grid of rounded squares sliced by straight half-plane chords with uniform mortar gaps and exact tangential circular-arc corner fillets.

### parameters

- gridSize: Number of grid rows and columns ($N \times N$).
- maxCuts: Maximum number of straight chord cuts per grid cell.
- cornerRadius: Target tangential fillet radius for interior polygon vertices.

```go
sp := arts.NewSlicedPebbles(6, 3, 18.0)
```

![](../images/slicedpebbles.png)

## Hex Mandala

`Hex Mandala` renders a flat-topped hexagonal honeycomb tessellation where every cell contains a unique $D_6 / D_{12}$ dihedral mandala of hexagrams, lotus rosettes, radial spokes, and pearl medallions modulated by a luminous cyan-turquoise and burnished gold-bronze macro field.

### parameters

- cols: Approximate number of hexagonal columns across the canvas width.
- rows: Approximate number of hexagonal rows across the canvas height.
- colorScale: Spatial frequency multiplier for the macro cyan/gold FBM field.

```go
hm := arts.NewHexMandala(13, 16, 1.0)
```

![](../images/hexmandala.png)

## Squeegee Scrape

`Squeegee Scrape` renders a Gerhard Richter-style abstract oil painting combining a `-36°` diagonally striated underpainting, 8 horizontal anisotropic squeegee blade drag passes with skip-chatter ridges, and 460 organic bokeh paint droplets.

### parameters

- passes: Number of horizontal squeegee blade passes.
- dropletCount: Number of scattered specular paint droplets.
- scrapePressure: Blade contact threshold and ridge contrast multiplier.

```go
ss := arts.NewSqueegeeScrape(8, 460, 1.0)
```

![](../images/squeegeescrape.png)

## Halftone Panels

`Halftone Panels` renders a Moebius-inspired retro sci-fi comic-book page subdivided into 22 white-bordered panels of starry skies, tilted ringed Saturns, crescent moons, and angular alien mountain ridges shaded with hexagonal Ben-Day halftone dot screens.

### parameters

- panelCount: Number of comic panels to render (up to 22).
- dotSpacing: Base spacing of the hexagonal Ben-Day halftone dot lattice.

```go
hp := arts.NewHalftonePanels(22, 5.5)
```

![](../images/halftonepanels.png)

## Nebula Plumes

`Nebula Plumes` renders a macro-scale binary spiral galaxy collision with 2 colossal counter-rotating super-vortices, an S-shaped tidal bridge with 14 satellite eddies, and 23,000 long feathery bristle plumes over an antique parchment deckle border.

### parameters

- spiralArms: Number of logarithmic spiral luminescence arms per galactic core.
- strokeCount: Total number of layered feathery bristle plumes.
- swirlTightness: Multiplier for spiral inflow pitch and curl velocity.

```go
np := arts.NewNebulaPlumes(3, 23000, 1.0)
```

![](../images/nebulaplumes.png)

## Abyssal Currents

`Abyssal Currents` renders an obsidian-bordered meandering bioluminescent Kuroshio S-curve jet stream flanked by 18 alternating clockwise and counter-clockwise Kármán vortex street eddies in electric cyan, neon rose-magenta, and tangerine-gold.

### parameters

- jetBands: Number of flanking Kármán vortex street eddies along the shear boundary.
- strokeCount: Total number of layered bristle ribbons.
- meanderAmp: Lateral S-curve meander amplitude of the central jet stream.

```go
ac := arts.NewAbyssalCurrents(18, 23000, 1.0)
```

![](../images/abyssalcurrents.png)

## Solar Prominence

`Solar Prominence` renders a circular deckle-edged solar tondo medallion where 14 bipolar sunspot magnetic poles weave twisted white-gold, vermilion, carmine, and violet magnetic arcade loops with coronal prominence plumes splaying across the circular rim.

### parameters

- archCount: Number of bipolar sunspot magnetic poles inside the solar disc.
- strokeCount: Total number of plasma bristle filaments.
- magneticTwist: Helical Lorentz twist multiplier around sunspot poles.

```go
sp := arts.NewSolarProminence(14, 24000, 1.0)
```

![](../images/solarprominence.png)

## Botanical Whorls

`Botanical Whorls` renders 64 multi-scale Fibonacci golden-angle whorls cascading from giant 60px lotus rosettes to delicate 16px micro-buds in Monet celadon-jade, sakura peony-rose, apricot-gold, and twilight pond indigo.

### parameters

- whorlCount: Total number of hierarchical phyllotaxis whorls.
- strokeCount: Total number of velvety petal-impasto bristle strokes.
- phylloAngle: Golden divergence angle in degrees (default `137.507764`).

```go
bw := arts.NewBotanicalWhorls(64, 22000, 137.507764)
```

![](../images/botanicalwhorls.png)

## Jupiter Magnetosphere

`Jupiter Magnetosphere` renders Juno-spacecraft perijove zonal shear jet streams, a Great Red Spot super-vortex, and Kármán vortex streets using Fast Line Integral Convolution (`ComputeLICField`), Jobard-Lefer magnetic streamlines, thin-film iridescent eyewalls, and 2.5D luminance relief.

### parameters

- bands: Number of alternating zonal shear jet bands.
- vortices: Number of Kármán vortex street ovals and satellite eddies.
- licLength: Streamline convolution half-length in pixels for Fast LIC.

```go
jm := arts.NewJupiterMagnetosphere(9, 16, 22.0)
```

![](../images/jupitermagnetosphere.png)

## Iridescent Nacre

`Iridescent Nacre` sculpts a 3D terraced abalone / mother-of-pearl logarithmic-spiral shell heightfield and aragonite silk-bristle plumes seeded via blue-noise Poisson-disk & Centroidal Voronoi relaxation, shaded with Airy thin-film interference, horizon soft shadows, jade subsurface scattering, and a torn deckle-edged border.

### parameters

- whorls: Number of Voronoi-relaxed spiral whorl centers and pearl cabochons.
- fiberCount: Total number of 3D aragonite silk-bristle plumes.
- filmThicknessNm: Base optical aragonite thin-film thickness in nanometers (default `410.0`).

```go
in := arts.NewIridescentNacre(7, 18000, 410.0)
```

![](../images/iridescentnacre.png)

## Schottky Kleinian

`Schottky Kleinian` renders an 8-fold *Indra's Pearls* Kissing-Schottky Kleinian group limit set with 3D thin-film iridescent orbit-trap pearls, recursive circle-inversion filigree rings, hyperbolic Poincaré geodesic astrolabe chords, holomorphic domain-coloring isolines, and radial optical chromatic dispersion.

### parameters

- maxDepth: Maximum recursive circle-inversion depth.
- loxodromicTwist: Global Möbius loxodromic spiral twist multiplier.

```go
sk := arts.NewSchottkyKleinian(7, 1.0)
```

![](../images/schottkykleinian.png)

## Bismuth Hopper

`Bismuth Hopper` synthesizes a 3D architectural Bismuth (`[Bi]`) Hopper Crystal labyrinth with razor-straight rectangular stair-step cavities, 45° mitered bevel ledges, dual-sun horizon soft shadows, and first/second-order Airy thin-film interference across a $\text{Bi}_2\text{O}_3$ oxide layer.

### parameters

- terraces: Number of concentric stair-step hopper terraces per crystal.
- crystals: Number of hierarchical interlocking hopper crystal towers.
- oxideNm: Base oxide thin-film reference thickness parameter (default `420.0`).

```go
bh := arts.NewBismuthHopper(14, 9, 420.0)
```

![](../images/bismuthhopper.png)

## Perlin Malachite

`Perlin Malachite` renders a *Fidenza*-inspired Perlin flow-field curved color-block tapestry over warm cotton parchment, using `Perlin2DDeriv` to guide collision-free segmented beams with 3D drop shadows and dark ink/gold borders.

### parameters

- bands: Target segment subdivision factor along each curved beam.
- octaves: Number of Perlin octaves for the flow angle field.
- warpStrength: Flow curvature multiplier.

```go
pm := arts.NewPerlinMalachite(16, 5, 2.4)
```

![](../images/perlinmalachite.png)

## Erosion Canyon

`Erosion Canyon` renders a 16-tier 3D laser-cut Perlin topographic paper/lacquer relief driven by `ErosionFBM2D`, with directional paper-cut drop shadows, Marching Squares 24k gold contour rims, and an archival map border.

### parameters

- octaves: Number of octaves in `ErosionFBM2D`.
- erosionStrength: Analytical gradient-damping multiplier.
- strataFreq: Number of discrete topographic elevation plates.

```go
ec := arts.NewErosionCanyon(6, 1.8, 18.0)
```

![](../images/erosioncanyon.png)

## Analytical Curl Silk

`Analytical Curl Silk` renders a 3D depth-sorted Perlin silk and metallic ribbon wave sculpture floating in midnight-obsidian space, where 96 parallel cords weave across a 3D manifold deformed by `FBM2DDeriv` and `Perlin3D`.

### parameters

- streamlines: Ribbon density parameter.
- octaves: Number of FBM derivative octaves.
- curlScale: Spatial frequency of the 3D Perlin ribbon undulation.

```go
acs := arts.NewAnalyticalCurlSilk(420, 4, 2.2)
```

![](../images/analyticalcurlsilk.png)

## Gabor Wave Interference

`Gabor Wave Interference` renders a double-ringed 24k gold Celestial Astrolabe medallion enclosing a multi-harmonic `GaborNoise2D` + `FBM2DDeriv` Chladni caustic mandala and additive `Curl2DAnalytical` calligraphic trajectories.

### parameters

- vortexPoles: Dihedral rosette symmetry order and orbital jewel count.
- gaborFreq: Spatial frequency of the anisotropic Gabor wavelets.
- bandwidth: Gaussian envelope bandwidth of the Gabor kernel.

```go
gwi := arts.NewGaborWaveInterference(6, 3.2, 1.45)
```

![](../images/gaborwaveinterference.png)

## Escher Circle Limit

`Escher Circle Limit` renders an M.C. Escher *Circle Limit III / IV* hyperbolic Poincaré disk interlocking tessellation using `common.NewHyperbolicCoxeterGroup(p, q, r)` and fundamental-domain folding at 2×2 SSAA.

### parameters

- p: Polygon order at the central origin vertex (default `6`).
- q: Vertex order on the real axis (default `4`).
- r: Third reflection triangle vertex order (default `2`, satisfying $1/p + 1/q + 1/r < 1$).

```go
ecl := arts.NewEscherCircleLimit(6, 4, 2)
```

![](../images/eschercirclelimit.png)

## Escher Droste Gallery

`Escher Droste Gallery` implements the Lenstra-de Smit conformal logarithmic spiral pullback (`common.DrosteSpiralPullback`) of Escher's *Print Gallery*, wrapping a Renaissance vaulted colonnade, checkered floor, and arched gallery windows into an infinite self-similar spiral vortex.

### parameters

- branches: Spiral winding branches per period (default `1`).
- archesPerRing: Number of architectural arcade bays per revolution (default `8`).
- scaleRatio: Radial self-similar zoom factor per revolution (default `16.0`).

```go
edg := arts.NewEscherDrosteGallery(1, 8, 16.0)
```

![](../images/escherdrostegallery.png)

## Escher Metamorphosis

`Escher Metamorphosis` renders a zero-gap isohedral tessellation (`render.BuildIsohedralMorphTile`) that continuously morphs 3D isometric Necker cubes at the perimeter into interlocking Escher winged bird/scroll tiles across the diagonal.

### parameters

- cols: Number of horizontal honeycomb columns.
- rows: Number of vertical honeycomb rows.
- morphStrength: Boundary curve deformation multiplier (default `1.0`).

```go
em := arts.NewEscherMetamorphosis(10, 10, 1.0)
```

![](../images/eschermetamorphosis.png)

## Moebius Canyon

`Moebius Canyon` renders a Jean "Mœbius" Giraud *Arzach* (1975) homage using `render.RenderMoebiusScene` and `render.EvaluateMoebiusStoneRelief`: an asymmetric petrified rock citadel with crenellated summit turrets, a diagonal flying-buttress stone bridge, domain-warped Voronoi boulder fissures, a continuous lemon-gold to vermilion-red to indigo-black gouache gradient, and a soaring white *Ptéroïde* glider.

### parameters

- spires: Number of craggy rock pinnacles and turret features (default `7`).
- strataLevels: Sedimentary erosion groove density (default `18`).
- monolithTilt: Tilt angle in radians (default `0.16`).

```go
mc := arts.NewMoebiusCanyon(7, 18, 0.16)
```

![](../images/moebiuscanyon.png)

## Moebius Incal

`Moebius Incal` renders an asymmetric *Panzer Dragoon* & *L'Incal* composition framed by a close-up carved ancient Mayan/Mœbius stone column and coffered temple soffit on the right, a sunlit stepped desert pyramid in the background, spirally-fluted biomechanical Nautilus airships on the left, and the luminous dual-pyramid Incal crystal with striped solar wings in the center.

### parameters

- facets: Polyhedral facet divisions across the Incal crystal (default `8`).
- ringLayers: Concentric gyroscopic astrolabe rings (default `3`).
- crystalScale: Scale multiplier for the central Incal assembly (default `1.0`).

```go
mi := arts.NewMoebiusIncal(8, 3, 1.0)
```

![](../images/moebiusincal.png)

## Moebius Edena

`Moebius Edena` renders a *Le Monde d'Edena* and *40 Days in the Desert B* vista featuring an asymmetric gnarled sandstone canyon overhang and natural rock arch on the left, sweeping wind-rippled desert sand dunes, a winding turquoise-jade oasis lagoon, and biomorphic alabaster sanctuary domes beneath a giant crescent planet.

### parameters

- domes: Number of oasis sanctuary domes (default `5`).
- terraces: Number of terraced water cascades along the lagoon (default `16`).
- floraScale: Scale factor for foreground/midground oasis structures (default `1.0`).

```go
me := arts.NewMoebiusEdena(5, 16, 1.0)
```

![](../images/moebiusedena.png)

## Moebius Starwatcher

`Moebius Starwatcher` renders a *Starwatcher* and *Chroniques Métalliques* cosmic scene with an asymmetric weathered bone-ivory and brass-ochre relic ring-citadel, fluted biomechanical carapace plates, a billowing coral-gold cosmic nebula veil, and jagged boulder-strewn desert badlands.

### parameters

- rings: Number of concentric relic rings (default `3`).
- sails: Number of axial spire/strut assemblies (default `4`).
- orbitTilt: Orbital tilt angle in radians (default `-0.24`).

```go
ms := arts.NewMoebiusStarwatcher(3, 4, -0.24)
```

![](../images/moebiusstarwatcher.png)

## Piranesi Carceri

`Piranesi Carceri` renders a Giovanni Battista Piranesi *Carceri d'Invenzione* and Mœbius *La Citadelle Aveugle* subterranean vaulted stone labyrinth with 4 receding viaduct planes, suspension staircases, diagonal volumetric sunbeams, Kubelka-Munk sepia/sienna/indigo pigments (`render.MixKubelkaMunk`), and Hessian principal-curvature copperplate burin cross-hatching (`render.RenderCurvatureEngraving`).

### parameters

- arches: Number of arched bays per tier (default `4`).
- tiers: Number of receding architectural vault planes (default `4`).
- vaultDepth: Perspective depth scale (default `1.0`).

```go
pc := arts.NewPiranesiCarceri(4, 4, 1.0)
```

![](../images/piranesicarceri.png)

## Moebius Leviathan

`Moebius Leviathan` renders a 3D SDF raymarched (`render.RaymarchSDF3D`) biomechanical Nautilus-whale airship with fluted bone-ivory carapace segments, striped vermilion-gold dorsal/pectoral sails, and escort gliders soaring above Kubelka-Munk watercolor cumulus cloud banks (`render.EvaluateWatercolorWash`) and craggy sandstone spires.

### parameters

- ribs: Number of fluted biomechanical carapace segments (default `14`).
- crystalCount: Number of foreground canyon spires (default `5`).
- bankAngle: Pitch/banking angle in radians (default `-0.18`).

```go
ml := arts.NewMoebiusLeviathan(14, 5, -0.18)
```

![](../images/moebiusleviathan.png)

## Durer Polyhedron

`Durer Polyhedron` renders an Albrecht Dürer *Melencolia I* and Wenzel Jamnitzer *Perspectiva Corporum Regularium* (1568) 3D SDF raymarched hollow icosahedral-dodecahedral star monument (`render.FoldIcosahedral` & `render.FoldOctahedral`) and nested armillary rings on an octagonal stone plinth, engraved with 2nd-order Hessian principal-curvature burin cross-hatching and chiaroscuro white-chalk highlights.

### parameters

- symmetry: Polyhedral symmetry order (default `12`).
- rings: Number of nested armillary rings (default `3`).
- twist: Initial rotation angle in radians (default `0.32`).

```go
dp := arts.NewDurerPolyhedron(12, 3, 0.32)
```

![](../images/durerpolyhedron.png)

## Mineral Shan Shui

`Mineral Shan Shui` fuses Song-Dynasty Blue-and-Green Mineral Landscape painting (*Qinglü Shanshui* — Wang Ximeng's *A Thousand Li of Rivers and Mountains*) with Mœbius *Ligne Claire* rock relief: 4 receding karst mountain ranges glazed with physical Kubelka-Munk Azurite (*Shiqing*), Malachite (*Shilv*), Yellow Ochre (*Zheshi*), Cinnabar (*Zhusha*), and 24k Mud-Gold (*Nijin*), complete with cold-pressed mineral granulation, axe-cut *Cunfa* fissures, drifting valley mist, and a lakeside stilted pavilion.

### parameters

- peaks: Number of major karst mountain peaks (default `5`).
- mistLayers: Number of valley mist strata (default `4`).
- mineralRichness: Cold-pressed mineral granulation multiplier (default `1.0`).

```go
ms := arts.NewMineralShanShui(5, 4, 1.0)
```

![](../images/mineralshanshui.png)

## Babel Library

`Babel Library` renders a 3D perspective & SDF raymarched infinite hexagonal library chasm inspired by Jorge Luis Borges's *The Library of Babel*, Piranesi's *Carceri*, and Escher's hexagonal galleries: receding hexagonal gallery tiers lined with 5 arched book-alcoves per wall, leather-and-mineral codex spines, oak balustrades, and a central suspended brass astrolabe & lamp orb, shaded with Kubelka-Munk pigments and object-locked 3D copperplate burin cross-hatching.

### parameters

- galleries: Hexagonal symmetry order (default `6`).
- tiers: Number of visible receding hexagonal gallery stories (default `5`).
- shaftScale: Logarithmic perspective depth scale along the central ventilation shaft (default `1.0`).

```go
bl := arts.NewBabelLibrary(6, 5, 1.0)
```

![](../images/babellibrary.png)

## Kepler Harmonices

`Kepler Harmonices` renders a 3D SDF raymarched Renaissance astronomical monument inspired by Johannes Kepler's *Mysterium Cosmographicum* (1596, Tabula III) and *Harmonices Mundi* (1619): nested hollow Platonic polyhedron cages (Cube, Dodecahedron, Octahedron) and zodiacal armillary rings counter-rotating around a central solar sphere atop a fluted pedestal, shaded with Kubelka-Munk mineral pigments and 3D object-locked copperplate burin cross-hatching.

### parameters

- shells: Number of nested Platonic polyhedral shells (default `5`).
- rings: Number of zodiacal and meridian armillary rings (default `3`).
- inclination: Axial tilt in radians (default `0.26`).

```go
kh := arts.NewKeplerHarmonices(5, 3, 0.26)
```

![](../images/keplerharmonices.png)

## Moebius Hermetic Garage

`Moebius Hermetic Garage` renders a Jean "Mœbius" Giraud *Le Garage Hermétique* (1976) sci-fi cavern drydock: inside an overhanging weathered asteroid arch, a 3D SDF raymarched bone-ivory and vermilion-striped toroidal mothership ring with 24 carapace ribs, 6 brass docking spokes, and a counter-rotating turquoise reactor core hovers above faceted crystal spires and a shimmering subterranean lagoon, accompanied by 3 orbiting reconnaissance pods.

### parameters

- ribs: Number of radial carapace ribs around the toroidal mothership (default `24`).
- spires: Number of subterranean mineral crystal spires (default `6`).
- ringTilt: Perspective tilt of the toroidal station (default `0.36`).

```go
hg := arts.NewMoebiusHermeticGarage(24, 6, 0.36)
```

![](../images/moebiushermeticgarage.png)

## Calabi Yau Manifold

`Calabi Yau Manifold` raymarches a 3D string-theory Calabi-Yau / Clebsch algebraic surface manifold (`render.SDF3DClebschCalabiYau`) with hollowed genus-tunnel handles, nested inside twin orthogonal gilded geodesic astrolabe rings and orbited by 4 topological monopole spheres, combining two-sided Kubelka-Munk Gold-Leaf/Cinnabar/Azurite/Malachite glazes with 3D object-locked copperplate burin cross-hatching.

### parameters

- foldOrder: Symmetry fold order (default `5`).
- rings: Number of nested geodesic astrolabe rings (default `2`).
- phaseMorph: Algebraic saddle harmonic morph phase (default `0.35`).

```go
cy := arts.NewCalabiYauManifold(5, 2, 0.35)
```

![](../images/calabiyaumanifold.png)

## Murano Glass Nautilus

`Murano Glass Nautilus` raymarches a 3D Venetian Murano blown-glass logarithmic-spiral Nautilus vessel and an interior rotating 5-fold icosahedral flint-diamond core hovering above an engraved obsidian-and-24k-gold celestial astrolabe altar, using Phase 2–5 3D dielectric Snell refraction (`render.TraceSDF3DDielectric`), Beer-Lambert emerald/amber volume absorption, Abbe RGB chromatic dispersion, Aventurine thin-film iridescence, and refractive caustics (`render.EvalSDF3DCausticIntensity`).

### parameters

- chambers: Number of fluted logarithmic-spiral glass chambers (default `14`).
- facets: Symmetry order of the interior crystal core (default `5`).
- dispersion: Spectral Abbe chromatic dispersion spread between blue and red IORs (default `0.048`).

```go
mg := arts.NewMuranoGlassNautilus(14, 5, 0.048)
```

![](../images/muranoglassnautilus.png)

## Relativistic Lens

`Relativistic Lens` integrates general-relativistic null geodesics around a spinning Schwarzschild/Kerr black hole framed by a 3D engraved Renaissance brass armillary sphere and stone observatory oculus, rendering the primary equatorial accretion disk, gravitationally lensed Einstein halo ring, critical photon sphere, helical polar astrophysical jets, and relativistic Doppler beaming via 8-band spectral Kubelka-Munk pigments and `Curl3D` MHD filaments.

### parameters

- rings: Number of logarithmic spiral MHD accretion arms (default `4`).
- jets: Number of polar relativistic jet channels (default `2`).
- spinRate: Dimensionless relativistic Doppler beaming spin parameter (default `0.85`).

```go
rl := arts.NewRelativisticLens(4, 2, 0.85)
```

![](../images/relativisticlens.png)

## Weingarten Torus Knot

`Weingarten Torus Knot` combines M.C. Escher, Albrecht Dürer, and Song-Dynasty mineral watercolor washes: a continuous 3D fluted $(p, q)$ trefoil torus-knot monument interlocked with a gilded astrolabe ring, shaded via the 3D tangent-plane Weingarten shape operator (`render.CalcSDF3DWeingartenCurvature` — gilding elliptic $K>0$ crests in 24k Mud-Gold and cross-hatching hyperbolic $K<0$ saddles in Azurite/Malachite) in front of a 2D wet-on-wet capillary watercolor bleed scroll (`render.SimulateWetWatercolorBleed`).

### parameters

- pWind: Longitudinal torus-knot winding number $p$ (default `2`).
- qWind: Meridional torus-knot winding number $q$ (default `3`).
- tubeScale: Cross-sectional tube radius multiplier (default `1.0`).

```go
wt := arts.NewWeingartenTorusKnot(2, 3, 1.0)
```

![](../images/weingartentorusknot.png)

## Hopf Torus Silk

`Hopf Torus Silk` sculpts a 3D depth-sorted Hopf Fibration $S^3 \to S^2$ Villarceau silk and metallic ribbon sculpture (`三维霍普夫纤维丛克利福德环面金属丝带雕塑`) over deep midnight-obsidian space with Kajiya-Kay anisotropic silk highlights, self-occlusion drop shadows, and Airy thin-film iridescence.

### parameters

- fibers: Number of interlocking Hopf fiber ribbon bundles (default `6`).
- strands: Number of parallel fluted silk/metallic cords per ribbon bundle (default `22`).
- cliffordAngle: Clifford torus latitude parameter $\eta$ in radians (default `0.72`).

```go
ht := arts.NewHopfTorusSilk(6, 22, 0.72)
```

![](../images/hopftorussilk.png)

## Volcanic Atoll Terraces

`Volcanic Atoll Terraces` synthesizes a 3D laser-cut archival topographic paper and lacquer relief of a volcanic caldera lagoon and turquoise coral barrier atoll (`三维激光切层火山破火山口与珊瑚环礁等高线描金纸雕`) driven by `ErosionFBM2D`, with ray-cast 3D drop shadows and 24K gold Marching-Squares contour rims.

### parameters

- tiers: Number of stepped topographic elevation plates (default `16`).
- islands: Number of surrounding satellite atoll islets (default `4`).
- erosionStrength: Gradient-damped `ErosionFBM2D` strength (default `1.75`).

```go
va := arts.NewVolcanicAtollTerraces(16, 4, 1.75)
```

![](../images/volcanicatollterraces.png)

## Peacock Ocelli Plumes

`Peacock Ocelli Plumes` sculpts a 3D G-Buffer photonic peacock feather ocelli relief (`三维孔雀眼羽枝阵列与光子晶体薄膜干涉浮雕`) with dipole-arched keratin barbules, horizon-marched soft shadows, Airy thin-film structural color, and sapphire cabochon eye jewels.

### parameters

- ocelli: Number of Poisson-disk / Voronoi-relaxed peacock eye-spot centers (default `7`).
- barbCount: Total number of 3D feather barbule filaments (default `18000`).
- filmNm: Base photonic thin-film thickness in nanometers (default `390.0`).

```go
po := arts.NewPeacockOcelliPlumes(7, 18000, 390.0)
```

![](../images/peacockocelliplumes.png)

## Byzantine Rose Mosaic

`Byzantine Rose Mosaic` combines recessed 8-pointed star caisson frames and sweeping 3D gilded silk ribbons with a multi-tier 3D beveled cloisonné enamel and stained-glass rose window medallion (`拜占庭敦煌琉璃金丝玫瑰宝相花与三维飞天绶带`).

### parameters

- petals: Number of radial cloisonné rose petals per ring (default `12`).
- rings: Number of concentric cloisonné petal rings (default `4`).
- ribbonSpiral: Angular spiral wrap multiplier for the flying silk ribbons (default `1.15`).

```go
br := arts.NewByzantineRoseMosaic(12, 4, 1.15)
```

![](../images/byzantinerosemosaic.png)

## Fidenza Velvet Loom

`Fidenza Velvet Loom` weaves a collision-free curved lacquer and cloisonné flow-beam tapestry over midnight-obsidian velvet (`黑曜石天鹅绒无碰撞描金流场大漆色块织锦`) with 3D drop shadows, silk striation ribs, and burnished 24K gold wire rims.

### parameters

- beams: Target segment density factor along each flow beam (default `18`).
- octaves: Number of Perlin flow-field octaves (default `5`).
- turbulence: Flow-field curvature modulation factor (default `2.2`).

```go
fv := arts.NewFidenzaVelvetLoom(18, 5, 2.2)
```

![](../images/fidenzavelvetloom.png)

## Kuroshio Bioluminescence

`Kuroshio Bioluminescence` synthesizes a 3D translucent bioluminescent deep-sea Medusa (`黑潮深海夜光水母薄膜干涉伞盖与生物发光触手`) swimming through the abyss with a ribbed thin-film iridescent umbrella bell, 4 helical organza oral arms, and trailing nematocyst silk filaments.

### parameters

- eddies: Number of radial gastrovascular bell ribs and scalloped lappets (default `14`).
- streamlines: Density factor for trailing bioluminescent tentacles (default `18`).
- licLength: Tentacle length multiplier (default `24.0`).

```go
kb := arts.NewKuroshioBioluminescence(14, 18, 24.0)
```

![](../images/kuroshiobioluminescence.png)

## Lorentz Strange Ribbon

`Lorentz Strange Ribbon` sculpts a 3D depth-sorted Lorenz butterfly strange-attractor and separatrix metallic silk ribbon sculpture (`三维洛伦兹奇异吸引子双翼景深金属丝带雕塑`) over deep midnight-obsidian space with Kajiya-Kay anisotropic highlights.

### parameters

- strands: Number of parallel fluted silk/metallic cords per ribbon bundle (default `26`).
- rho: Lorenz system $\rho$ parameter controlling wing span (default `28.0`).
- beta: Lorenz system $\beta$ geometric aspect parameter (default `2.667`).

```go
ls := arts.NewLorentzStrangeRibbon(26, 28.0, 2.667)
```

![](../images/lorentzstrangeribbon.png)

## Coronal Magnetic Arcade

`Coronal Magnetic Arcade` sculpts an asymmetric Total Solar Eclipse occulted lunar disc with a blazing Baily's beads diamond ring and 3D G-Buffer horizon-shadowed coronal magnetic arcade plasma plumes (`日全食黑曜石月影钻戒与三维日冕磁拱等离子羽流`).

### parameters

- dipoles: Number of active solar limb magnetic dipole regions (default `9`).
- strokeCount: Total number of 3D coronal plasma plume filaments (default `19000`).
- flareTwist: Helical magnetic flux-rope twist factor (default `1.15`).

```go
cm := arts.NewCoronalMagneticArcade(9, 19000, 1.15)
```

![](../images/coronalmagneticarcade.png)

## Agate Geode Crystal

`Agate Geode Crystal` synthesizes a 3D radiating cathedral cluster of 34 translucent hexagonal amethyst, aquamarine-beryl, and citrine quartz prisms with Snell dielectric refraction and internal phantom growth chevrons emerging from a Brazilian fortification-agate geode cradle (`三维紫水晶海蓝宝六方晶簇与巴西堡垒玛瑙晶洞基座`) over a reflective black obsidian plinth.

### parameters

- bands: Number of concentric Liesegang fortification agate bands on the geode cradle (default `20`).
- druzyRings: Number of crystal depth tiers in the cathedral cluster (default `3`).
- crystalScale: Overall scale multiplier for the 3D hexagonal quartz prisms (default `1.0`).

```go
ag := arts.NewAgateGeodeCrystal(20, 3, 1.0)
```

![](../images/agategeodecrystal.png)

## Faberge Guilloche Ornament

`Faberge Guilloche Ornament` synthesizes a 3D ray-traced Imperial Fabergé translucent engine-turned guilloché enamel egg monument (`三维法贝热皇家透光玑镂珐琅彩蛋与环轨金丝绶带`) tilted on a sculpted 24K gold chalice pedestal and encircled by 3D depth-sorted gilded filigree ribbons.

### parameters

- petals: Number of spiral diamond-trellis meridian divisions around the 3D egg (default `12`).
- guillocheWaves: Frequency of the engine-turned guilloché lathe engraving (default `28`).
- enamelDepth: Optical thickness multiplier for the translucent Beer-Lambert vitreous enamel (default `1.0`).

```go
fg := arts.NewFabergeGuillocheOrnament(12, 28, 1.0)
```

![](../images/fabergeguillocheornament.png)

## Aurora Curtain Fold

`Aurora Curtain Fold` synthesizes 3D depth-sorted Kelvin-Helmholtz folded Polar Aurora Borealis draperies, vertical geomagnetic ray pillars, an Arctic fjord mountain silhouette, and a rippling glacial lagoon reflection (`极地北极光三维折叠光幕、磁力线光柱与冰峡湾倒影`).

### parameters

- curtains: Number of overlapping 3D auroral curtain sheets (default `4`).
- rays: Base number of vertical geomagnetic ray pillars per curtain (default `180`).
- foldCurl: Kelvin-Helmholtz serpentine fold amplitude (default `1.15`).

```go
ac := arts.NewAuroraCurtainFold(4, 180, 1.15)
```

![](../images/auroracurtainfold.png)

## Apollonian Gasket Foam

`Apollonian Gasket Foam` synthesizes a 3-level nested Descartes-Soddy Apollonian sphere packing (`笛卡尔-阿波罗尼奥斯三阶嵌套相切球群与欧泊透镜`) with 600+ mutually tangent 3D dielectric glass, fire-opal, cinnabar ruby, celadon jade, and sapphire spheres with Snell lens refraction, cardioid caustics, and 4 corner spandrel medallions.

### parameters

- depth: Recursion depth of Vieta's Descartes Circle Theorem reflections (default `6`).
- symmetry: Rotational symmetry order of the primary Soddy triad (default `3`).
- filmNm: Base optical thin-film interference thickness in nanometers (default `380.0`).

```go
agf := arts.NewApollonianGasketFoam(6, 3, 380.0)
```

![](../images/apolloniangasketfoam.png)

## Penrose Wavefront Loom

`Penrose Wavefront Loom` synthesizes a 10-fold \(D_{10}\) dihedral symmetric Penrose P3 Quasicrystal medallion (`十重对称彭罗斯准晶三维掐丝珐琅星盘与螺钿镶嵌`) via exact Robinson triangle deflation, with 3D stepped pyramidal diamond vaults, inner golden rhombus filigree, and central mother-of-pearl cabochons inside a graduated 24K gold astrolabe bezel.

### parameters

- generations: Number of golden-ratio Robinson triangle deflation generations (default `5`).
- terraces: Number of internal guilloché wave steps per rhombus (default `12`).
- oxideNm: Base thin-film interference wavelength in nanometers (default `410.0`).

```go
pwl := arts.NewPenroseWavefrontLoom(5, 12, 410.0)
```

![](../images/penrosewavefrontloom.png)

## Lorenz Watercolor Silk

`Lorenz Watercolor Silk` synthesizes a 3D Alhambra & Isfahan *Muqarnas* Honeycomb Stalactite Vault Dome (`三维阿尔罕布拉宫穆卡纳斯钟乳石蜂巢穹顶与波斯琉璃`) with 14 concentric corbelled tiers of 500+ 3D concave fan-ribbed niches, stalactite pendants, dual-sun horizon-marched soft shadows, 12-tap vault ambient occlusion, and Persian cobalt-lapis, turquoise, cinnabar, alabaster, and 24K gold-leaf tilework.

### parameters

- vortices: Angular symmetry base factor for the central shamsa cupola (default `8`).
- fiberCount: Detail resolution factor for vault micro-relief (default `20000`).
- filmNm: Ceramic luster thin-film thickness in nanometers (default `395.0`).

```go
lws := arts.NewLorenzWatercolorSilk(8, 20000, 395.0)
```

![](../images/lorenzwatercolorsilk.png)

## Escher Day and Night

`Escher Day and Night` synthesizes an M.C. Escher *Day and Night* (1938) diamond checkerboard woodcut print (`埃舍尔《昼与夜》松石赭金菱形梯田至飞雁零缝隙演化`) in a Deep Pine-Teal, Burnished Amber-Ochre, and Cream-Ivory palette where lower terraced farmland fields continuously morph upward into interlocking winged swans.

### parameters

- cols: Number of diamond lattice columns (default `10`).
- rows: Number of diamond lattice rows (default `10`).
- morphStrength: Metamorphosis amplitude multiplier (default `1.0`).

```go
edn := arts.NewEscherDayAndNight(10, 10, 1.0)
```

![](../images/escherdayandnight.png)

## Escher Impossible Belvedere

`Escher Impossible Belvedere` synthesizes an axis-aligned Square Grid (`symmetry = 4`) M.C. Escher Metamorphosis woodcut print (`埃舍尔正方格四腔藻井至四翼游鱼零缝隙演化`) where outer 3D recessed 4-chambered square architectural coffers continuously morph with a 0.00px zero-gap guarantee into interlocking winged Koi-Rays across the diagonal wave.

### parameters

- cols: Number of square grid columns (default `8`).
- rows: Number of square grid rows (default `8`).
- morphStrength: Square-to-creature metamorphosis amplitude multiplier (default `1.0`).

```go
eib := arts.NewEscherImpossibleBelvedere(8, 8, 1.0)
```

![](../images/escherimpossiblebelvedere.png)

## Perlin Impasto Swirl

`Perlin Impasto Swirl` synthesizes a full-bleed 3D interweaving diagonal S-curve gilded silk-brocade sash relief (`欧氏正交距离 Perlin 织金三色锦缎对角交织浮雕`) parameterized by exact Euclidean normal distance: 28 continuous edge-to-edge S-bending sashes with 24K gold selvedge rims, inner gold pinstripes, 3-band inlaid polychrome silk cross-sections, fine warp filaments, and deep inter-ribbon cast shadows.

### parameters

- swaths: Number of overlapping continuous S-curve silk-brocade sashes (default `28`).
- bristles: Transverse silk warp-filament ridge frequency per sash (default `58`).
- curlStrength: Perlin S-curve undulation and FBM displacement multiplier (default `1.35`).

```go
pis := arts.NewPerlinImpastoSwirl(28, 58, 1.35)
```

![](../images/perlinimpastoswirl.png)

## Perlin Plume Tapestry

`Perlin Plume Tapestry` synthesizes a full-bleed 2×2-supersampled 3D shadow-box paper-cut and gold-leaf Perlin scroll (`三维立体剪纸层叠 Perlin 云海苍山与金日倒影画卷`): 6 arching sunset cloud draperies and 11 terraced mountain and ocean-wave strata framing a 3-tier recessed golden sun sanctuary, with multi-step directional drop shadows, archival cotton-paper grain, and burnished 24K gold-leaf cut rims.

### parameters

- plumes: Total number of layered paper-cut cloud and wave strata (default `22`).
- barbs: Internal paper contour rib frequency (default `12`).
- warpScale: Perlin wave amplitude multiplier (default `1.35`).

```go
ppt := arts.NewPerlinPlumeTapestry(22, 12, 1.35)
```

![](../images/perlinplumetapestry.png)

## Perlin Velvet Dunes

`Perlin Velvet Dunes` synthesizes a full-bleed, horizon-to-horizon 3D wind-combed silk and sandstone dune relief (`梯度抑制 Perlin 侵蚀流金丝绒沙丘与彩陶风纹浮雕`) driven by `ErosionFBM2D` and `FBM2DDeriv`, featuring overlapping undulating strata with hundreds of continuous wind-carved grooves, deep inter-crest cast shadows, and mineral stardust flecks.

### parameters

- strata: Number of overlapping full-width undulating dune strata (default `24`).
- grooves: Transverse wind-combed micro-groove frequency per stratum (default `58`).
- windShear: Gradient-damped erosion and wave amplitude multiplier (default `1.35`).

```go
pvd := arts.NewPerlinVelvetDunes(24, 58, 1.35)
```

![](../images/perlinvelvetdunes.png)

## Perlin Canyon Arch

`Perlin Canyon Arch` synthesizes a full-bleed 2×2-supersampled 3D shadow-box paper-cut and gold-leaf Perlin canyon portal (`三维立体剪纸 Perlin 峡谷拱门、三阶金日与碧玉泻湖`) with 6 receding concentric sandstone arch frames opening onto a 3-tier golden sun sanctuary and 9 terraced turquoise, malachite-jade, and Prussian-sapphire lagoon waves.

### parameters

- rings: Total number of layered paper-cut arch and wave strata (default `18`).
- ripples: Internal paper contour rib frequency (default `14`).
- warpScale: Perlin wave amplitude multiplier (default `1.35`).

```go
pca := arts.NewPerlinCanyonArch(18, 14, 1.35)
```

![](../images/perlincanyonarch.png)

## Perlin Brocade Fan

`Perlin Brocade Fan` synthesizes a full-bleed 3D staggered scalloped Seigaiha and lotus-fan brocade canopy (`极坐标正交 Perlin 织金青海波宝相莲扇浮雕`) parameterized by polar Euclidean normal distance, featuring 24K gold selvedge rims, inner gold pinstripes, 3-band inlaid polychrome silk cross-sections, and deep crescent shadows.

### parameters

- plumes: Number of staggered scalloped fan-arch tiers (default `24`).
- filaments: Transverse silk warp-filament ridge frequency per tier (default `56`).
- flareCurl: Perlin FBM undulation multiplier (default `1.35`).

```go
pbf := arts.NewPerlinBrocadeFan(24, 56, 1.35)
```

![](../images/perlinbrocadefan.png)

## Perlin Braided Ribbons

`Perlin Braided Ribbons` synthesizes a full-bleed 3D twin-current counter-slanted braided silk and gold tapestry (`双向交织 Perlin 冷暖双流织金锦缎峡谷浮雕`) where $+25^\circ$ warm gold/coral/crimson S-ribbons interleave with $-25^\circ$ cool sapphire/turquoise/jade S-ribbons down the central canyon with 24K gold selvedge rims and deep cross-ribbon shadows.

### parameters

- ribbons: Number of counter-braided S-curve silk ribbons (default `28`).
- grooves: Transverse silk warp-filament ridge frequency per ribbon (default `56`).
- braidAmp: Perlin S-curve undulation multiplier (default `1.35`).

```go
pbr := arts.NewPerlinBraidedRibbons(28, 56, 1.35)
```

![](../images/perlinbraidedribbons.png)

## Perlin Yin Yang Vortex

`Perlin Yin Yang Vortex` synthesizes a full-bleed 2×2-supersampled 3D shadow-box and gilded silk-brocade Taiji Dual-Sanctuary scroll (`三维织金与剪纸太极日月双曜云海 S 桥画卷`) uniting an upper-left 3-tier Solar Sanctuary and lower-right 3-tier Lunar Sanctuary across 9 pyramid-depth-sorted S-bridge silk ribbons.

### parameters

- arms: Number of Taiji S-bridge silk ribbons and vortex rings (default `12`).
- grooves: Transverse silk warp-filament ridge frequency (default `54`).
- spiralAmp: Perlin S-curve undulation multiplier (default `1.35`).

```go
pyy := arts.NewPerlinYinYangVortex(12, 54, 1.35)
```

![](../images/perlinyinyangvortex.png)

## Perlin Shanshui Scroll

`Perlin Shanshui Scroll` synthesizes a full-bleed 2×2-supersampled 3D shadow-box and gilded silk *Qianli Jiangshan* scroll (`三维织金与剪纸《千里江山》蜿蜒金碧峡谷画卷`) where 10 alternating left- and right-bank Azurite, Malachite, and Cinnabar karst headlands plunge into a winding S-curve golden-turquoise river canyon beneath sunset cloud scrolls.

### parameters

- peaks: Number of alternating left- and right-bank karst mountain headlands (default `10`).
- riverSteps: Number of terraced river rapid steps (default `12`).
- canyonScale: Perlin mountain relief amplitude multiplier (default `1.35`).

```go
pss := arts.NewPerlinShanshuiScroll(10, 12, 1.35)
```

![](../images/perlinshanshuiscroll.png)

## Kintsugi Geode

`Kintsugi Geode` synthesizes a full-bleed 2×2-supersampled 3D Voronoi Kintsugi and fortification-agate tectonic relief (`三维劳埃德金缮裂谷与四阶堡垒玛瑙板块浮雕`) with 24 Lloyd-relaxed 4-tier stepped agate plates separated by deep obsidian canyons and gleaming 3D cylindrical 24K Kintsugi gold veins.

### parameters

- plates: Number of Lloyd-relaxed Voronoi agate plates (default `24`).
- tiers: Number of concentric stepped fortification-agate tiers per plate (default `4`).
- warpScale: Perlin fissure domain-warp multiplier (default `1.35`).

```go
kg := arts.NewKintsugiGeode(24, 4, 1.35)
```

![](../images/kintsugigeode.png)

## Kagome Silk Weave

`Kagome Silk Weave` synthesizes a full-bleed true 3D over-under triaxial Kagome (`0°`, `+60°`, `-60°`) gilded silk-brocade lattice (`三维三轴六角笼目真穿插织金竹丝锦缎与嵌宝窗`) where three ribbon families cyclically arch over one axis and under the other around recessed 3-tier cabochon jewel windows.

### parameters

- bands: Lattice frequency of triaxial silk ribbons (default `7`).
- filaments: Transverse silk warp-filament ridge frequency per ribbon (default `48`).
- waveAmp: Perlin organic lattice undulation multiplier (default `1.25`).

```go
ksw := arts.NewKagomeSilkWeave(7, 48, 1.25)
```

![](../images/kagomesilkweave.png)

## Nautilus Chamber Scroll

`Nautilus Chamber Scroll` synthesizes a branch-cut-free 2×2-supersampled conformal logarithmic-spiral Nautilus shell (`三维全纯黄金螺旋鹦鹉螺四阶珠母腔室与金隔板`) partitioned by 3D 24K gold septa walls into 4-tier recessed mother-of-pearl and thin-film iridescent silk chambers.

### parameters

- chambersPerTurn: Number of concave Nautilus septa chambers per $360^\circ$ spiral revolution (default `14`).
- terraces: Number of recessed shadow-box nacre tiers per chamber (default `4`).
- spiralTightness: Logarithmic-spiral radial expansion multiplier (default `1.0`).

```go
ncs := arts.NewNautilusChamberScroll(14, 4, 1.0)
```

![](../images/nautiluschamberscroll.png)

## Palette Knife Impasto

`Palette Knife Impasto` synthesizes a full-bleed multi-layered flat-chisel and palette-knife oil impasto painting (`四层平头刮刀与分簇厚涂三涡旋星夜油画`) of 2,400 4-sub-layer vector-antialiased strokes (3D drop shadow, angled chisel body, 3 staggered marbled sub-ribbons, and a raised leading-edge paint bead).

### parameters

- slabs: Number of foreground flat-chisel impasto strokes (default `2400`).
- canvasTex: Canvas texture multiplier (default `1.0`).
- knifeCurl: Vortex and Perlin curl bending multiplier (default `1.35`).

```go
pki := arts.NewPaletteKnifeImpasto(2400, 1.0, 1.35)
```

![](../images/paletteknifeimpasto.png)

## Pointillist Landscape

`Pointillist Landscape` synthesizes an abstract swirling Perlin curl and 3-vortex spiral arabesque pointillist tapestry (`抽象三涡旋与阿拉伯藤蔓流线分色点彩宝石织锦`) of 8,200 directional 3D pillowed jewel dabs chained along non-colliding streamline courses over midnight indigo.

### parameters

- dabs: Target number of directional pointillist oil dabs (default `8200`).
- dabScale: Brush dab size multiplier (default `1.0`).
- divisionMix: Optical color-division hue spread multiplier (default `1.0`).

```go
pl := arts.NewPointillistLandscape(8200, 1.0, 1.0)
```

![](../images/pointillistlandscape.png)

## Constructivist Loom

`Constructivist Loom` synthesizes a Generative Constructivist multi-lane U-bend and diagonal stadium ribbon tapestry (`现代生成构成主义 U 形回环多轨跑道与圆毂穿插浮雕`) where 8 5-lane segmented U-bend tracks weave in 3D shadow-box depth around 4 recessed concentric drum hubs.

### parameters

- tracks: Number of multi-lane U-bend tracks (default `14`).
- subBands: Number of parallel inlaid sub-lanes per track (default `5`).
- arcScale: U-bend turning radius multiplier (default `1.0`).

```go
cl := arts.NewConstructivistLoom(14, 5, 1.0)
```

![](../images/constructivistloom.png)

## Constructivist Eclipse

`Constructivist Eclipse` synthesizes a Generative Constructivist tectonic-sheared eclipse relief (`现代生成构成主义五断层错位偏心日食与斜切浮雕`) where 7 eccentric multi-ring discs are sliced and tangentially displaced across 5 diagonal fault lines with 45° parity-rotated micro-ribs.

### parameters

- discs: Number of eccentric multi-ring discs (default `7`).
- faultLines: Number of diagonal tectonic fault planes (default `5`).
- shearAmp: Tangential fault displacement multiplier (default `1.0`).

```go
ce := arts.NewConstructivistEclipse(7, 5, 1.0)
```

![](../images/constructivisteclipse.png)

## Constructivist Origami

`Constructivist Origami` synthesizes a Generative Constructivist $-18^\circ$ tilted golden-ratio subdivision (`现代生成构成主义 -18° 黄金分割模数舱室与百叶浮雕`) of 24 architectural bays housing 3D recessed quarter-circle turbines, brise-soleil louver fins, eccentric bullseyes, and stepped chevrons.

### parameters

- subdivDepth: Recursive golden-ratio subdivision depth (default `5`).
- louvers: Number of diagonal louver fins per bay (default `6`).
- tiltAngle: Constructivist diagonal axis tilt multiplier (default `1.0`).

```go
co := arts.NewConstructivistOrigami(5, 6, 1.0)
```

![](../images/constructivistorigami.png)

## Impasto Lotus Bloom

`Impasto Lotus Bloom` synthesizes a full-bleed 4-sub-layer flat-chisel & palette-knife oil impasto painting (`四层平头刮刀厚涂：五重宝相金莲星璇、花蕊涡眼与孔雀花萼`) where a clockwise golden stamen spiral core is surrounded by 5 counter-spiraling ruby, amethyst, and peacock-teal lotus petal vortices.

### parameters

- slabs: Total number of 4-sub-layer flat-chisel impasto strokes (default `2500`).
- petals: Petal harmonic modulation count (default `10`).
- spiralCurl: Vortex spiral strength multiplier (default `1.35`).

```go
ilb := arts.NewImpastoLotusBloom(2500, 10, 1.35)
```

![](../images/impastolotusbloom.png)

## Impasto Alpine Crest

`Impasto Alpine Crest` synthesizes a full-bleed 4-sub-layer flat-chisel & palette-knife oil impasto painting (`四层平头刮刀厚涂：千里金碧山脊急流、双曜云海与碧水涡池`) uniting twin solar/twilight sky vortices, a sweeping S-curve Azurite-and-Malachite alpine ridge jet stream, and twin turquoise lagoon whirlpools.

### parameters

- slabs: Total number of 4-sub-layer flat-chisel impasto strokes (default `2500`).
- ridgeFolds: Number of mountain fold harmonics (default `5`).
- ridgeAmp: Vortex & ridge flow strength multiplier (default `1.25`).

```go
iac := arts.NewImpastoAlpineCrest(2500, 5, 1.25)
```

![](../images/impastoalpinecrest.png)

## Impasto Phoenix Plume

`Impasto Phoenix Plume` synthesizes a full-bleed 4-sub-layer flat-chisel & palette-knife oil impasto painting (`四层平头刮刀厚涂：浴火凤羽双翼偶极涡旋与孔雀眼斑尾翎`) driven by an ascending golden spine jet, two fiery crimson-gold phoenix wing vortices, and two peacock-turquoise tail ocelli whirlpools.

### parameters

- slabs: Total number of 4-sub-layer flat-chisel impasto strokes (default `2500`).
- plumeArcs: Plume harmonic count (default `8`).
- wingSpan: Wing dipole vortex strength multiplier (default `1.35`).

```go
ipp := arts.NewImpastoPhoenixPlume(2500, 8, 1.35)
```

![](../images/impastophoenixplume.png)

## Kumiko Lantern

`Kumiko Lantern` synthesizes a 3D Japanese Kumiko Hinoki and Jindai-Sugi woodwork screen (`日本传统组子细工：麻叶纹、樱花格、多重桧木花窗与背光和纸浮雕`) with exact $D_6$ Asanoha hemp-leaf and Goma infill struts, a 12-petal Urushi sakura ring, an octagonal frame, and a glowing backlit Washi paper sunset gradient.

### parameters

- cellScale: Hexagonal Kumiko lattice frequency across the canvas (default `7`).
- tiers: Number of architectural woodwork depth tiers (default `4`).
- ribWidth: Wood strut thickness multiplier (default `1.0`).

```go
kl := arts.NewKumikoLantern(7, 4, 1.0)
```

![](../images/kumikolantern.png)

## Kinetic Moire Loom

`Kinetic Moire Loom` synthesizes a Carlos Cruz-Diez, Jesús Rafael Soto, and Victor Vasarely inspired Op-Kinetic Physichromie louver relief (`欧普与动力抽象艺术：三维棱镜百叶色散、波浪相位干涉与悬停几何体`) where 54 3D dual-bevel prismatic louvers undergo lateral phase jumps, beveled boundary terminations, and complementary Oklab bevel-color inversions across 5 suspended geometric zones.

### parameters

- louvers: Number of 3D dual-bevel prismatic louver fins across the canvas (default `54`).
- shapes: Number of suspended geometric phase-refraction zones (default `5`).
- phaseShift: Lateral phase refraction and wave amplitude multiplier (default `1.0`).

```go
kml := arts.NewKineticMoireLoom(54, 5, 1.0)
```

![](../images/kineticmoireloom.png)

## Bridget Riley Current

`Bridget Riley Current` synthesizes a museum-grade Bridget Riley *Cataract / Current* inspired fractured Op-Art silkscreen print on warm cotton paper (`布里奇特·莱利欧普波浪丝网版画：断层正交折转、双极反转棱镜窗与四色套印`), layering diffeomorphic 5-ink serpentine waves with an inverted midnight-carbon diagonal prism corridor, twin 90° orthogonal optical portals, and a 3-ring ±45° refraction medallion.

### parameters

- bands: Base wave ribbon cadence across the silkscreen window (default `38`).
- waves: Primary horizontal serpentine harmonic count (default `3`).
- pinchAmp: Wave compression and phase-pinch amplitude multiplier (default `1.0`).

```go
brc := arts.NewBridgetRileyCurrent(38, 3, 1.0)
```

![](../images/bridgetrileycurrent.png)

## OpArt Blaze Vortex

`OpArt Blaze Vortex` synthesizes a museum-grade Bridget Riley *Blaze* inspired sawtooth chevron vortex silkscreen print on warm cotton rag paper (`布里奇特·莱利《炽焰》锯齿折线漩涡欧普丝网版画：手性反转棱镜与八角折转窗`), layering concentric $C^\infty$-beveled triangular-sawtooth *Blaze* chevron vortex rings with a $+38^\circ$ S-cut diagonal split-prism ribbon (inverted Carbon-Indigo ground, reversed chirality, $1.22\times$ even-harmonic tooth density), twin counter-diagonal tilted diamond refraction windows, and a central 2-tier stepped octagonal bullseye aperture.

### parameters

- rings: Base concentric sawtooth chevron ring cadence (default `24`).
- teeth: Base angular sawtooth chevron tooth count per ring (default `18`).
- twistAmp: Angular chevron sawtooth twist amplitude multiplier (default `1.0`).

```go
obv := arts.NewOpArtBlazeVortex(24, 18, 1.0)
```

![](../images/opartblazevortex.png)

## OpArt Chevron Labyrinth

`OpArt Chevron Labyrinth` synthesizes a museum-grade Bridget Riley *Movement in Squares* × Frank Stella *Protractor* inspired hyperbolic folding chevron silkscreen print on warm cotton rag paper (`欧普折纸山谷人字纹丝网版画：双曲折叠峡谷、量角器扇窗与双极反转方阵`), combining strictly diffeomorphic hyperbolic vertical-cleft herringbone chevrons with a stepped horizontal counter-chevron corridor on Midnight Carbon-Indigo ground, two opposing concentric protractor fan windows, and a central nested tilted rhombus sanctuary.

### parameters

- columns: Base vertical hyperbolic folding column count (default `18`).
- chevrons: Base herringbone chevron cadence across the print (default `28`).
- foldAmp: Hyperbolic valley compression and chevron slope multiplier (default `1.0`).

```go
ocl := arts.NewOpArtChevronLabyrinth(18, 28, 1.0)
```

![](../images/opartchevronlabyrinth.png)

## Swiss Grid Interference

`Swiss Grid Interference` synthesizes a Josef Müller-Brockmann × Julio Le Parc inspired multi-scale Truchet concentric arc Op-Art silkscreen print on warm cotton rag paper (`瑞士国际主义多尺度同心圆弧迷宫与双极折转窗丝网版画`), uniting $C^1$ tangent-continuous quarter-circle silkscreen labyrinths (where select high-energy cells subdivide into $2\times 2$ half-size sub-tiles with matched ring pitch) across an inverted midnight-carbon diagonal architectural ribbon bar, twin counter-positioned circular optical portals with inverted target cores, and a central nested stepped square monolith.

### parameters

- gridN: Base macro Truchet grid resolution across the silkscreen window (default `6`).
- ringsPerTile: Concentric quarter-circle silkscreen bands per macro tile (default `5`).
- phaseWarp: Harmonic ripple and phase modulation multiplier (default `1.0`).

```go
sgi := arts.NewSwissGridInterference(6, 5, 1.0)
```

![](../images/swissgridinterference.png)

## Escher Impossible Ribbon

`Escher Impossible Ribbon` synthesizes an M.C. Escher × Oscar Reutersvärd × Frank Stella inspired $60^\circ$ isometric rhombille tumbling-block and impossible-beam Op-Art silkscreen print on warm cotton rag paper (`埃舍尔等轴测不可能折带与三轴条纹丝网版画：六角折转窗与双极立方迷宫`), partitioning an isometric lattice into Top, Left, and Right cube/beam faces filled with continuous 3-axis ($0^\circ, +60^\circ, -60^\circ$) silkscreen stripes that wrap seamlessly around 3D isometric corners across a diagonal concave-well corridor, twin hexagonal optical portals, and a central 2-tier hexagonal star medallion.

### parameters

- cells: Isometric rhombille lattice frequency across the silkscreen window (default `7`).
- stripes: Parallel Op-Art silkscreen stripe cycles per isometric rhomb face (default `5`).
- warpAmp: Isometric corner bevel and phase modulation multiplier (default `1.0`).

```go
eir := arts.NewEscherImpossibleRibbon(7, 5, 1.0)
```

![](../images/escherimpossibleribbon.png)

## Hyperbolic Moire Fan

`Hyperbolic Moire Fan` synthesizes a Jesús Rafael Soto × Julio Le Parc × Risograph translucent overprint multi-fan optical Moiré interference print on warm cotton rag paper (`多源光学莫尔干涉扇与孔版叠印丝网版画：双曲干涉波纹与阶梯反色棱镜`), superposing eccentric concentric and radial-fan Risograph line screens (Carbon-Indigo, Electric Kingfisher Teal, Vermilion Silkscreen Red, and Luminous Solar Ochre Gold) across a stepped vertical polarity-inversion monolith, twin $\pi$-phase-shifted circular lenses, and a central nested diamond angular-Moiré aperture.

### parameters

- rings: Base concentric carrier ring cadence per eccentric source (default `34`).
- rays: Base angular fan spoke cadence (default `48`).
- beatShift: Eccentric wave-source separation and Moiré beat multiplier (default `1.0`).

```go
hmf := arts.NewHyperbolicMoireFan(34, 48, 1.0)
```

![](../images/hyperbolicmoirefan.png)

## Coral Meander Litho

`Coral Meander Litho` synthesizes an organic biological Turing-coral morphogenesis and 5-plate Japanese Mokuhanga multi-block woodcut/lithograph print on warm antique Kozō paper (`有机图灵珊瑚迷宫木版石版画：苔藓翡翠、赤陶珊瑚与宣纸等高版印`), evaluating an exact periodic anisotropic Turing ring-spectrum wave superposition on a 2-stage divergence-free curl-warped plane with analytical 2D Euclidean pixel-distance contour carving across Deep Pine-Charcoal, Lush Forest-Teal, Moss Emerald, Celadon-Sage, Terracotta-Coral, and Burnished Gold plates.

### parameters

- scale: Turing coral carrier wavelength scale across the print window (default `11`).
- levels: Number of terraced woodblock contour strata (default `5`).
- warpAmp: Two-stage divergence-free curl advection amplitude multiplier (default `1.0`).

```go
cml := arts.NewCoralMeanderLitho(11, 5, 1.0)
```

![](../images/coralmeanderlitho.png)

## Klee Mosaic Blocks

`Klee Mosaic Blocks` synthesizes a Paul Klee *Castle and Sun* (1928), *Southern Tunisian Gardens* (1919), and *Polyphony* (1932) inspired gouache architectural mosaic (`保罗·克利水粉建筑色块马赛克：突尼斯花园、暖陶拱门与纸面颜料晕染`), partitioning raw linen canvas via a golden-ratio and asymmetric architectural BSP tree into pitched temple gables, Tunisian vaulted arches, stepped ziggurat battlements, and an upper-third Vermilion-Gold solar disc with hand-wobbled gouache edges, capillary pigment pooling, and directional brush washes.

### parameters

- subdivisions: Recursive golden-ratio architectural BSP subdivision depth (default `6`).
- archDensity: Density of interior architectural motifs such as arches, gables, and battlements (default `4`).
- patina: Gouache edge pooling, directional brush wash, and raw-linen weave intensity multiplier (default `1.0`).

```go
kmb := arts.NewKleeMosaicBlocks(6, 4, 1.0)
```

![](../images/kleemosaicblocks.png)

## Attractor Silk Caustics

`Attractor Silk Caustics` synthesizes a 64-bit linear HDR long-exposure gossamer silk-light and chaotic caustic fold sculpture (`64位线性高动态长曝光丝绸光影吸引子与焦散雕塑`), projecting two interwoven 3D parametric Clifford-Gumowski-Mira harmonic silk manifolds with perspective depth-of-field sub-pixel bilinear splatting into a 64-bit float HDR accumulation buffer to produce razor-sharp optical caustic fold ridges, translucent bioluminescent sapphire/cyan/amber-gold organza veils, separable HDR atmospheric bloom, and log-density ACES filmic tone mapping over a velvet midnight-obsidian dark-room void.

### parameters

- samples: Total parametric manifold surface samples accumulated in 64-bit HDR space (default `1800000`).
- folds: Harmonic fold symmetry order of the coupled 3D attractor manifolds (default `4`).
- exposure: Linear HDR exposure and caustic radiance multiplier before ACES tone mapping (default `1.0`).

```go
asc := arts.NewAttractorSilkCaustics(1800000, 4, 1.0)
```

![](../images/attractorsilkcaustics.png)

## Haeckel Radiolaria

`Haeckel Radiolaria` synthesizes an Ernst Haeckel *Kunstformen der Natur* (1904, Plates 61 & 91) inspired 64-bit Linear HDR dark-field optical microscopy simulation (`海克尔暗视野显微三维镂空硅质放射虫：Goldberg 多面体玻璃网壳、香槟金髓壳与轮生倒刺骨针`), projecting a 3D concentric Goldberg-geodesic perforated opaline silica endoskeleton, counter-rotating champagne-gold medullary lattice cage, luminous rose-coral protoplasmic nucleolus, and fluted radial crystal spicules with *Aulacantha*-style verticil cross-barbs suspended in an abyssal dark-field void.

### parameters

- shellDepth: Subdivision depth of the 3D Goldberg-geodesic perforated silica endoskeleton (default `3`).
- spines: Number of primary radial crystal spicules with verticil cross-barbs (default `20`).
- glow: Dark-field optical microscopy bioluminescent radiance and bloom multiplier (default `1.0`).

```go
hr := arts.NewHaeckelRadiolaria(3, 20, 1.0)
```

![](../images/haeckelradiolaria.png)

## Fluid Smoke Veils

`Fluid Smoke Veils` synthesizes a 64-bit linear HDR divergence-free curl-flow silk-smoke veil sculpture (`64位线性高动态无散旋度流丝绸烟幕焦散雕塑：冰川翡翠与熔金薄纱涡流`), advecting three ultra-dense 3D silk-smoke organza sheets through a divergence-free streamfunction $\psi(x, y, \phi)$ combining counter-rotating Gaussian vortex dipoles, periodic Perlin curl-noise, and an S-curve carrier stream via RK2 midpoint integration, then projecting the continuous 3D sheets with bilinear spine interpolation, 2D Martin Roberts $R_2$ sub-cell sampling, and depth-of-field bilinear/tent splatting into a 64-bit float HDR buffer with two-scale separable HDR bloom and log-density ACES filmic tone mapping over a velvet obsidian darkroom void.

### parameters

- ribbons: Number of advected 3D silk-smoke veil spine filaments across the three sheets (default `260`).
- steps: Number of RK2 divergence-free streamfunction advection steps per filament (default `440`).
- exposure: Linear HDR exposure and optical caustic fold radiance multiplier before ACES tone mapping (default `1.0`).

```go
fsv := arts.NewFluidSmokeVeils(260, 440, 1.0)
```

![](../images/fluidsmokeveils.png)

## Monet Light Impression

`Monet Light Impression` synthesizes a museum-grade Claude Monet Giverny water-garden light-and-shadow abstract oil brushstroke painting (`莫奈光影油画笔触抽象：吉维尼晨曦睡莲池光影、破碎色彩双载猪鬃笔触与2.5D厚涂肌理`), executing a 4-pass wet-into-wet physical hog-bristle oil painting simulation over warm gesso-primed raw linen canvas tooth (`Pass I` broad atmospheric pochade underpainting, `Pass II` medium sculptural water-current and willow-veil strokes, `Pass III` directional broken-color comma dabs and lily-pad clusters, and `Pass IV` high-relief sunlit impasto flecks), complete with double-loaded bristle color streaking, dry-brush canvas-tooth grazing, Impressionist violet-ultramarine colored shadows (zero dead black), and 2.5D raking museum-light impasto relief shading.

### parameters

- strokes: Total number of multi-pass hog-bristle oil brushstrokes (default `3400`).
- lightWarmth: Sunlit golden-coral warmth and diagonal light-corridor intensity multiplier (default `1.0`).
- impasto: 2.5D paint-ridge height and raking-light relief contrast multiplier (default `1.0`).

```go
mli := arts.NewMonetLightImpression(3400, 1.0, 1.0)
```

![](../images/monetlightimpression.png)

## Kandinsky Symphony

`Kandinsky Symphony` synthesizes a Wassily Kandinsky *Composition VIII* (1923) Bauhaus gouache and India-ink geometric symphony on archival cold-pressed rag paper (`康定斯基《构图八号》包豪斯水粉叠色与圆规墨弦交响乐`), combining RYB spectral subtractive gouache glazing, a counter-changed solar-eclipse hero medallion, an inclined semicircle arcade, and razor-sharp ruling-pen chords.

### parameters

- orbs: Number of RYB-glazed translucent geometric discs and orbs (default `14`).
- chords: Number of precision India-ink architectural chords and staves (default `18`).
- grain: Cold-pressed rag paper fiber and wet-edge capillary pooling multiplier (default `1.0`).

```go
ks := arts.NewKandinskySymphony(14, 18, 1.0)
```

![](../images/kandinskysymphony.png)

## Kandinsky Circles In Circle

`Kandinsky Circles In Circle` synthesizes a *Circles in a Circle* (1923) Bauhaus watercolor and ink composition (`康定斯基《圆中之圆》双光束翡翠交汇与行星水粉构图`), framing two intersecting yellow-gold and cerulean searchlight beams that glaze into a central viridian-emerald diamond inside a heavy India-ink master ring alongside 24 planetary orbs.

### parameters

- orbs: Number of RYB-glazed planetary watercolor discs (default `24`).
- beams: Number of diagonal translucent searchlight beams (default `2`).
- grain: Paper fiber and capillary rim pooling multiplier (default `1.0`).

```go
kcic := arts.NewKandinskyCirclesInCircle(24, 2, 1.0)
```

![](../images/kandinskycirclesincircle.png)

## Bauhaus Yellow Red Blue

`Bauhaus Yellow Red Blue` unites Kandinsky's *Yellow-Red-Blue* (1925) and *On White II* (1923) (`康定斯基《黄红蓝·白上之二》双极张力与悬浮墨矛构图`), balancing sunlit chrome-yellow architectural spires on the left, a floating diagonal carbon-ink cross-lance at center, and a Prussian-blue eclipse sphere with a variable-width serpentine calligraphic ribbon on the right.

### parameters

- planes: Number of translucent RYB architectural planes and discs (default `16`).
- ribbons: Number of calligraphic ink ribbons and compass arcs (default `6`).
- grain: Archival rag paper texture multiplier (default `1.0`).

```go
byrb := arts.NewBauhausYellowRedBlue(16, 6, 1.0)
```

![](../images/bauhausyellowredblue.png)

## Klint Bauhaus Altarpiece

`Klint Bauhaus Altarpiece` fuses Hilma af Klint's *Altarpieces* (1915) with Weimar Bauhaus geometry (`希尔玛·克林特与包豪斯黄金圣殿：双极日月蚀与彩虹弧桥`), crowning a golden-ratio vermilion-gold stepped pyramid with a split solar-lunar cosmic medallion and an asymmetric 4-band translucent rainbow arc bridge.

### parameters

- tiers: Number of golden-ratio stepped pyramid elevation tiers (default `7`).
- rings: Number of concentric astronomical orbit and eclipse rings (default `10`).
- grain: Cold-pressed rag paper texture multiplier (default `1.0`).

```go
kba := arts.NewKlintBauhausAltarpiece(7, 10, 1.0)
```

![](../images/klintbauhausaltarpiece.png)

## Mandelbulb Baroque Plumes

`Mandelbulb Baroque Plumes` raymarches a 3D Triplex Power-8 Mandelbulb macro sculpture (`三维八阶曼德球巴洛克金珀卷羽与石青流槽微距雕塑`) via Part XII's 2×2 RGSS thin-lens 3D SDF raymarcher, 32-tap Vogel optical bokeh, and FidelityFX Contrast-Adaptive Sharpening (CAS), juxtaposing glossy fluted Prussian-cerulean hyperbolic canyons against tack-sharp 8-fold golden-amber and cream-ivory Baroque Romanesco crowns.

### parameters

- power: Triplex spherical exponent of the 3D Mandelbulb (default `8`).
- iterations: Maximum 3D escape-fold iterations (default `12`).
- twistAmp: Axial S-swirl and polar twist multiplier (default `1.0`).

```go
mbp := arts.NewMandelbulbBaroquePlumes(8, 12, 1.0)
```

![](../images/mandelbulbbaroqueplumes.png)

## Juliabulb Malachite Gilt

`Juliabulb Malachite Gilt` raymarches a 3D Power-7 Hybrid Mandelbulb-Juliabulb macro sculpture (`三维七阶孔雀石翡翠流缎与24K琥珀鎏金巴洛克微距雕塑`) with Kaplanyan Geometric Specular AA, pairing mirror-glossy imperial malachite-jade fluted canyons and Meissen porcelain-ivory crests with 24K honey-gold Baroque rosette crowns.

### parameters

- power: Triplex spherical exponent (default `7`).
- iterations: Maximum 3D fold-escape iterations (default `12`).
- twistAmp: Axial S-swirl and polar twist multiplier (default `1.0`).

```go
jmg := arts.NewJuliabulbMalachiteGilt(7, 12, 1.0)
```

![](../images/juliabulbmalachitegilt.png)

## Triplex Amethyst Coral

`Triplex Amethyst Coral` raymarches a 3D Power-9 parity-folded Triplex macro sculpture (`三维九阶拜占庭紫晶丝绒与暖阳珊瑚粉珀细蕾丝微距雕塑`), pairing deep Byzantium-amethyst velvet vortex flutes with whipped mother-of-pearl silk collars and sunlit rose-coral lace plumes.

### parameters

- power: Triplex spherical exponent (default `9`).
- iterations: Maximum 3D fold-escape iterations (default `12`).
- twistAmp: Alternating parity fold and polar twist multiplier (default `1.0`).

```go
tac := arts.NewTriplexAmethystCoral(9, 12, 1.0)
```

![](../images/triplexamethystcoral.png)

## Baroque Nautilus Cinnabar

`Baroque Nautilus Cinnabar` raymarches a 3D Power-6 Nautilus-vault Hybrid Bulb macro sculpture (`三维六阶深海翠鸟青釉旋池与象牙螺翼朱砂赤铜分形拱廊`), arching a sweeping ivory-nacre shell wing over kingfisher peacock-cyan satin whirlpools and fiery cinnabar-copper Romanesco reefs.

### parameters

- power: Triplex spherical exponent (default `6`).
- iterations: Maximum 3D fold-escape iterations (default `12`).
- twistAmp: Spiral shell torsion multiplier (default `1.0`).

```go
bnc := arts.NewBaroqueNautilusCinnabar(6, 12, 1.0)
```

![](../images/baroquenautiluscinnabar.png)

## Velvet Garnet Filigree

`Velvet Garnet Filigree` raymarches a 3D Power-8 contra-braided Hybrid Juliabulb macro sculpture (`三维八阶波尔多深红宝石流缎与卡拉拉雪花石膏暖金八角花章`), pairing liquid-glossy claret-burgundy satin channels with Carrara-alabaster silk collars and a 24K champagne-gold 8-spoked medallion.

### parameters

- power: Triplex spherical exponent (default `8`).
- iterations: Maximum 3D fold-escape iterations (default `12`).
- twistAmp: Contra-braided torsion multiplier (default `1.0`).

```go
vgf := arts.NewVelvetGarnetFiligree(8, 12, 1.0)
```

![](../images/velvetgarnetfiligree.png)


