package arts

import (
	"testing"

	"github.com/jdxyw/generativeart"
)

func TestMosaicFamilyGenerators(t *testing.T) {
	cases := []struct {
		name string
		eng  generativeart.Engine
	}{
		{"MosaicSun", NewMosaicSun(24, 1.0)},
		{"MosaicVortex", NewMosaicVortex(24, 1.0)},
		{"MosaicWave", NewMosaicWave(24, 1.0)},
		{"MosaicCanyon", NewMosaicCanyon(24, 1.0)},
		{"MosaicLotus", NewMosaicLotus(10, 1.0)},
		{"CloisonneEnamel", NewCloisonneEnamel(5, 10)},
		{"WoodblockWave", NewWoodblockWave(4, 32)},
		{"ArtDecoSunburst", NewArtDecoSunburst(24, 5)},
		{"StainedRoseWindow", NewStainedRoseWindow(10, 4)},
		{"EvenStreamlines", NewEvenStreamlines(10.0, 5.2)},
		{"MarchingIsolines", NewMarchingIsolines(10, 1.0)},
		{"OrigamiTessellation", NewOrigamiTessellation(8, 8, 1.0)},
		{"MondrianSubdivision", NewMondrianSubdivision(3, 5.0)},
		{"AmmannBeenker", NewAmmannBeenker(4)},
		{"SashikoWeave", NewSashikoWeave(2)},
		{"MagneticDipole", NewMagneticDipole(4, 16)},
		{"NewtonBasin", NewNewtonBasin(5, 24)},
		{"VortexFluid", NewVortexFluid(6, 10)},
		{"CyclicAutomata", NewCyclicAutomata(10, 60)},
		{"CircuitWFC", NewCircuitWFC(18, 24)},
		{"AsemicCalligraphy", NewAsemicCalligraphy(4, 3)},
		{"Buddhabrot", NewBuddhabrot(50000, 120)},
		{"LyapunovFractal", NewLyapunovFractal("AABAB", 40)},
		{"DunhuangApsara", NewDunhuangApsara(6, 4)},
		{"CelticKnotwork", NewCelticKnotwork(6, 1.0)},
		{"GyroidSurface", NewGyroidSurface(4.0, 0.085)},
		{"LichtenbergTree", NewLichtenbergTree(7, 1.0)},
		{"PersianTilework", NewPersianTilework(12, 4)},
		{"ChampleveEnamel", NewChampleveEnamel(6, 4)},
		{"HalvorsenAttractor", NewHalvorsenAttractor(80000, 1.4)},
		{"HyperbolicFuchsian", NewHyperbolicFuchsian(18, 1.0)},
		{"AbelianSandpile", NewAbelianSandpile(45000)},
		{"KuramotoWave", NewKuramotoWave(6, 40)},
		{"FordCircles", NewFordCircles(10)},
		{"QuantumBilliard", NewQuantumBilliard(28, 1.0)},
		{"RiemannZeta", NewRiemannZeta(20, 12)},
		{"HopfFibration", NewHopfFibration(3, 14)},
		{"ThomasAttractor", NewThomasAttractor(60000, 0.19)},
		{"FaradayWaves", NewFaradayWaves(12, 1.0)},
		{"MobiusLoxodrome", NewMobiusLoxodrome(10, 24)},
		{"LagrangianCoherent", NewLagrangianCoherent(10, 1.0)},
		{"HydraulicErosion", NewHydraulicErosion(4000, 1.0)},
		{"BasaltColumns", NewBasaltColumns(10, 1.0)},
		{"SandDunes", NewSandDunes(5, 1.0)},
		{"BathymetricChart", NewBathymetricChart(14, 5)},
		{"WireframeTerrain", NewWireframeTerrain(42, 1.0)},
		{"ConcentricMorph", NewConcentricMorph(12, 12, 1.0)},
		{"VortexImpasto", NewVortexImpasto(16, 2000, 1.0)},
		{"SlicedPebbles", NewSlicedPebbles(4, 2, 12.0)},
		{"HexMandala", NewHexMandala(8, 8, 1.0)},
		{"SqueegeeScrape", NewSqueegeeScrape(4, 80, 1.0)},
		{"HalftonePanels", NewHalftonePanels(22, 6.0)},
		{"NebulaPlumes", NewNebulaPlumes(3, 2000, 1.0)},
		{"AbyssalCurrents", NewAbyssalCurrents(12, 2000, 1.0)},
		{"SolarProminence", NewSolarProminence(10, 2000, 1.0)},
		{"BotanicalWhorls", NewBotanicalWhorls(24, 2000, 137.507764)},
		{"JupiterMagnetosphere", NewJupiterMagnetosphere(6, 8, 12.0)},
		{"IridescentNacre", NewIridescentNacre(5, 1600, 410.0)},
		{"SchottkyKleinian", NewSchottkyKleinian(5, 1.0)},
		{"BismuthHopper", NewBismuthHopper(10, 6, 420.0)},
		{"PerlinMalachite", NewPerlinMalachite(12, 4, 2.2)},
		{"ErosionCanyon", NewErosionCanyon(5, 1.8, 14.0)},
		{"AnalyticalCurlSilk", NewAnalyticalCurlSilk(120, 4, 2.2)},
		{"GaborWaveInterference", NewGaborWaveInterference(6, 3.2, 1.45)},
		{"EscherCircleLimit", NewEscherCircleLimit(6, 4, 2)},
		{"EscherDrosteGallery", NewEscherDrosteGallery(1, 8, 16.0)},
		{"EscherMetamorphosis", NewEscherMetamorphosis(8, 8, 1.0)},
		{"MoebiusCanyon", NewMoebiusCanyon(7, 14, 0.22)},
		{"MoebiusIncal", NewMoebiusIncal(8, 3, 1.0)},
		{"MoebiusEdena", NewMoebiusEdena(5, 10, 1.0)},
		{"MoebiusStarwatcher", NewMoebiusStarwatcher(3, 4, -0.26)},
		{"PiranesiCarceri", NewPiranesiCarceri(4, 4, 1.0)},
		{"MoebiusLeviathan", NewMoebiusLeviathan(14, 5, -0.18)},
		{"DurerPolyhedron", NewDurerPolyhedron(12, 3, 0.32)},
		{"MineralShanShui", NewMineralShanShui(5, 4, 1.0)},
		{"BabelLibrary", NewBabelLibrary(6, 5, 1.0)},
		{"KeplerHarmonices", NewKeplerHarmonices(5, 3, 0.26)},
		{"MoebiusHermeticGarage", NewMoebiusHermeticGarage(24, 6, 0.36)},
		{"CalabiYauManifold", NewCalabiYauManifold(5, 2, 0.35)},
		{"MuranoGlassNautilus", NewMuranoGlassNautilus(14, 5, 0.048)},
		{"RelativisticLens", NewRelativisticLens(4, 2, 0.85)},
		{"WeingartenTorusKnot", NewWeingartenTorusKnot(2, 3, 1.0)},
		{"HopfTorusSilk", NewHopfTorusSilk(6, 16, 0.72)},
		{"VolcanicAtollTerraces", NewVolcanicAtollTerraces(16, 4, 1.75)},
		{"PeacockOcelliPlumes", NewPeacockOcelliPlumes(5, 2500, 390.0)},
		{"ByzantineRoseMosaic", NewByzantineRoseMosaic(12, 4, 1.15)},
		{"FidenzaVelvetLoom", NewFidenzaVelvetLoom(16, 5, 2.2)},
		{"KuroshioBioluminescence", NewKuroshioBioluminescence(10, 14, 16.0)},
		{"LorentzStrangeRibbon", NewLorentzStrangeRibbon(18, 28.0, 2.667)},
		{"CoronalMagneticArcade", NewCoronalMagneticArcade(7, 2800, 1.15)},
		{"AgateGeodeCrystal", NewAgateGeodeCrystal(18, 3, 1.0)},
		{"FabergeGuillocheOrnament", NewFabergeGuillocheOrnament(12, 24, 1.0)},
		{"AuroraCurtainFold", NewAuroraCurtainFold(4, 120, 1.15)},
		{"ApollonianGasketFoam", NewApollonianGasketFoam(5, 3, 380.0)},
		{"PenroseWavefrontLoom", NewPenroseWavefrontLoom(4, 10, 410.0)},
		{"LorenzWatercolorSilk", NewLorenzWatercolorSilk(6, 2800, 395.0)},
		{"EscherDayAndNight", NewEscherDayAndNight(8, 8, 1.0)},
		{"EscherImpossibleBelvedere", NewEscherImpossibleBelvedere(8, 8, 1.0)},
		{"PerlinImpastoSwirl", NewPerlinImpastoSwirl(24, 48, 1.35)},
		{"PerlinPlumeTapestry", NewPerlinPlumeTapestry(20, 12, 1.35)},
		{"PerlinVelvetDunes", NewPerlinVelvetDunes(18, 48, 1.35)},
		{"PerlinCanyonArch", NewPerlinCanyonArch(18, 14, 1.35)},
		{"PerlinBrocadeFan", NewPerlinBrocadeFan(20, 48, 1.35)},
		{"PerlinBraidedRibbons", NewPerlinBraidedRibbons(22, 48, 1.35)},
		{"PerlinYinYangVortex", NewPerlinYinYangVortex(12, 48, 1.35)},
		{"PerlinShanshuiScroll", NewPerlinShanshuiScroll(10, 12, 1.35)},
		{"KintsugiGeode", NewKintsugiGeode(18, 4, 1.35)},
		{"KagomeSilkWeave", NewKagomeSilkWeave(6, 40, 1.25)},
		{"NautilusChamberScroll", NewNautilusChamberScroll(14, 4, 1.0)},
		{"PaletteKnifeImpasto", NewPaletteKnifeImpasto(20, 1.0, 1.35)},
		{"PointillistLandscape", NewPointillistLandscape(2400, 1.0, 1.0)},
		{"ConstructivistLoom", NewConstructivistLoom(14, 5, 1.0)},
		{"ConstructivistEclipse", NewConstructivistEclipse(7, 5, 1.0)},
		{"ConstructivistOrigami", NewConstructivistOrigami(4, 6, 1.0)},
		{"KumikoLantern", NewKumikoLantern(7, 4, 1.0)},
		{"ImpastoLotusBloom", NewImpastoLotusBloom(1200, 10, 1.35)},
		{"ImpastoAlpineCrest", NewImpastoAlpineCrest(1200, 5, 1.25)},
		{"ImpastoPhoenixPlume", NewImpastoPhoenixPlume(1200, 8, 1.35)},
		{"KineticMoireLoom", NewKineticMoireLoom(54, 5, 1.0)},
		{"BridgetRileyCurrent", NewBridgetRileyCurrent(38, 3, 1.0)},
		{"OpArtBlazeVortex", NewOpArtBlazeVortex(24, 18, 1.0)},
		{"OpArtChevronLabyrinth", NewOpArtChevronLabyrinth(18, 28, 1.0)},
		{"SwissGridInterference", NewSwissGridInterference(6, 5, 1.0)},
		{"EscherImpossibleRibbon", NewEscherImpossibleRibbon(7, 5, 1.0)},
		{"HyperbolicMoireFan", NewHyperbolicMoireFan(34, 48, 1.0)},
		{"CoralMeanderLitho", NewCoralMeanderLitho(11, 5, 1.0)},
		{"KleeMosaicBlocks", NewKleeMosaicBlocks(6, 4, 1.0)},
		{"AttractorSilkCaustics", NewAttractorSilkCaustics(180000, 4, 1.0)},
		{"HaeckelRadiolaria", NewHaeckelRadiolaria(3, 20, 1.0)},
		{"FluidSmokeVeils", NewFluidSmokeVeils(80, 160, 1.0)},
		{"MonetLightImpression", NewMonetLightImpression(900, 1.0, 1.0)},
		{"KandinskySymphony", NewKandinskySymphony(14, 18, 1.0)},
		{"KandinskyCirclesInCircle", NewKandinskyCirclesInCircle(24, 2, 1.0)},
		{"BauhausYellowRedBlue", NewBauhausYellowRedBlue(16, 6, 1.0)},
		{"KlintBauhausAltarpiece", NewKlintBauhausAltarpiece(7, 10, 1.0)},
		{"VelvetGarnetFiligree", NewVelvetGarnetFiligree(8, 12, 1.0)},
		{"BaroqueNautilusCinnabar", NewBaroqueNautilusCinnabar(6, 12, 1.0)},
		{"TriplexAmethystCoral", NewTriplexAmethystCoral(9, 12, 1.0)},
		{"JuliabulbMalachiteGilt", NewJuliabulbMalachiteGilt(7, 12, 1.0)},
		{"MandelbulbBaroquePlumes", NewMandelbulbBaroquePlumes(8, 12, 1.0)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := generativeart.NewCanva(160, 160)
			c.FillBackground()
			c.Draw(tc.eng)
			img := c.Img()
			if img == nil || img.Bounds().Dx() != 160 || img.Bounds().Dy() != 160 {
				t.Fatalf("%s produced invalid canvas image", tc.name)
			}
		})
	}
}

func TestCuratedPaletteLibraryAndSwitching(t *testing.T) {
	names := PaletteNames()
	if len(names) < 24 {
		t.Fatalf("expected at least 24 curated palettes, got %d", len(names))
	}
	for _, name := range names {
		pal, ok := PaletteByName(name)
		if !ok || len(pal) < 5 {
			t.Fatalf("palette %q invalid or too short: len=%d", name, len(pal))
		}
	}

	c1 := generativeart.NewCanva(80, 80)
	pRuyao, _ := PaletteByName("ruyao")
	c1.SetColorSchema(pRuyao)
	c1.Draw(NewPerlinVelvetDunes(14, 36, 1.35))

	c2 := generativeart.NewCanva(80, 80)
	pUrushi, _ := PaletteByName("urushi")
	c2.SetColorSchema(pUrushi)
	c2.Draw(NewPerlinVelvetDunes(14, 36, 1.35))

	img1, img2 := c1.Img(), c2.Img()
	diffPixels := 0
	for y := 0; y < 80; y++ {
		for x := 0; x < 80; x++ {
			if img1.RGBAAt(x, y) != img2.RGBAAt(x, y) {
				diffPixels++
			}
		}
	}
	if diffPixels < 1000 {
		t.Fatalf("expected ruyao and urushi palettes to produce distinct renders, diffPixels=%d", diffPixels)
	}
}

func TestWave36SeamlessLoopPeriodicity(t *testing.T) {
	anims := []struct {
		name string
		eng  generativeart.AnimatedEngine
	}{
		{"KumikoLantern", NewKumikoLantern(7, 4, 1.0)},
		{"ImpastoLotusBloom", NewImpastoLotusBloom(1200, 10, 1.35)},
		{"ImpastoAlpineCrest", NewImpastoAlpineCrest(1200, 5, 1.25)},
		{"ImpastoPhoenixPlume", NewImpastoPhoenixPlume(1200, 8, 1.35)},
		{"KineticMoireLoom", NewKineticMoireLoom(54, 5, 1.0)},
		{"BridgetRileyCurrent", NewBridgetRileyCurrent(38, 3, 1.0)},
		{"OpArtBlazeVortex", NewOpArtBlazeVortex(24, 18, 1.0)},
		{"OpArtChevronLabyrinth", NewOpArtChevronLabyrinth(18, 28, 1.0)},
		{"SwissGridInterference", NewSwissGridInterference(6, 5, 1.0)},
		{"EscherImpossibleRibbon", NewEscherImpossibleRibbon(7, 5, 1.0)},
		{"HyperbolicMoireFan", NewHyperbolicMoireFan(34, 48, 1.0)},
		{"CoralMeanderLitho", NewCoralMeanderLitho(11, 5, 1.0)},
		{"KleeMosaicBlocks", NewKleeMosaicBlocks(6, 4, 1.0)},
		{"AttractorSilkCaustics", NewAttractorSilkCaustics(180000, 4, 1.0)},
		{"HaeckelRadiolaria", NewHaeckelRadiolaria(3, 20, 1.0)},
		{"FluidSmokeVeils", NewFluidSmokeVeils(80, 160, 1.0)},
		{"MonetLightImpression", NewMonetLightImpression(900, 1.0, 1.0)},
		{"KandinskySymphony", NewKandinskySymphony(14, 18, 1.0)},
		{"KandinskyCirclesInCircle", NewKandinskyCirclesInCircle(24, 2, 1.0)},
		{"BauhausYellowRedBlue", NewBauhausYellowRedBlue(16, 6, 1.0)},
		{"KlintBauhausAltarpiece", NewKlintBauhausAltarpiece(7, 10, 1.0)},
	}
	for _, tc := range anims {
		t.Run(tc.name, func(t *testing.T) {
			c0 := generativeart.NewCanva(120, 120)
			c0.SetSeed(20263602)
			c0.FillBackground()
			tc.eng.GenerativeFrame(c0, 0, 20, 0.0)

			c1 := generativeart.NewCanva(120, 120)
			c1.SetSeed(20263602)
			c1.FillBackground()
			tc.eng.GenerativeFrame(c1, 20, 20, 1.0)

			img0, img1 := c0.Img(), c1.Img()
			diff := 0
			for y := 0; y < 120; y++ {
				for x := 0; x < 120; x++ {
					p0, p1 := img0.RGBAAt(x, y), img1.RGBAAt(x, y)
					if p0 != p1 {
						diff++
					}
				}
			}
			if diff != 0 {
				t.Fatalf("%s is not seamlessly periodic between phase=0.0 and phase=1.0: %d pixels differ", tc.name, diff)
			}
		})
	}
}

