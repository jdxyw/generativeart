package arts

import (
	"image/color"
	"math"

	"github.com/jdxyw/generativeart/common"
	"github.com/jdxyw/generativeart/render"
)

func baroqueLerpRGBA(a, b color.RGBA, t float64) color.RGBA {
	t = common.Clamp01(t)
	return color.RGBA{
		R: uint8(common.Constrain(math.Round(float64(a.R)+(float64(b.R)-float64(a.R))*t), 0, 255)),
		G: uint8(common.Constrain(math.Round(float64(a.G)+(float64(b.G)-float64(a.G))*t), 0, 255)),
		B: uint8(common.Constrain(math.Round(float64(b.B)*t+float64(a.B)*(1.0-t)), 0, 255)),
		A: 255,
	}
}

func baroqueEvalMultiStop6(s0, s1, s2, s3, s4, s5 color.RGBA, u float64) color.RGBA {
	u = common.Clamp01(u) * 5.0
	switch {
	case u < 1.0:
		return baroqueLerpRGBA(s0, s1, u)
	case u < 2.0:
		return baroqueLerpRGBA(s1, s2, u-1.0)
	case u < 3.0:
		return baroqueLerpRGBA(s2, s3, u-2.0)
	case u < 4.0:
		return baroqueLerpRGBA(s3, s4, u-3.0)
	default:
		return baroqueLerpRGBA(s4, s5, u-4.0)
	}
}

func baroqueRotZXY(p render.Vec3, rz, rx, ry float64) render.Vec3 {
	cz, sz := math.Cos(rz), math.Sin(rz)
	x1 := p.X*cz - p.Y*sz
	y1 := p.X*sz + p.Y*cz

	cx, sx := math.Cos(rx), math.Sin(rx)
	y2 := y1*cx - p.Z*sx
	z2 := y1*sx + p.Z*cx

	cy, sy := math.Cos(ry), math.Sin(ry)
	x3 := x1*cy + z2*sy
	z3 := -x1*sy + z2*cy
	return render.V3(x3, y2, z3)
}

func buildBaroqueJuliabulbShader(s0, s1, s2, s3, s4, s5 color.RGBA, rLo, rHi float64) render.Fractal3DMatFunc {
	crownGlow := baroqueLerpRGBA(s4, s3, 0.24)
	cavityGlow := baroqueLerpRGBA(s4, s5, 0.42)
	valleyGlow := baroqueLerpRGBA(s1, s2, 0.38)

	return func(info render.Fractal3DShadeInfo) render.Fractal3DMaterial {
		rad := info.Pos.Len()
		flute := common.Clamp01(info.Sample.AngularVal)
		planeRibbon := math.Exp(-info.Sample.TrapPlane * 4.6)
		minRMetric := common.Clamp01((info.Sample.TrapMinR2 - 0.15) / 0.58)
		aoCrevice := 1.0 - info.AO

		radMod := rad + 0.016*(flute-0.5) - 0.010*planeRibbon
		crownMask := common.Smoothstep(rLo, rHi, radMod)
		collarBand := 4.0 * crownMask * (1.0 - crownMask)
		deepValley := 1.0 - common.Smoothstep(rLo-0.15, rLo, radMod)

		valleyU := common.Constrain(0.07+0.28*flute+0.15*planeRibbon-0.08*deepValley-0.09*aoCrevice, 0.02, 0.48)
		crownDepth := common.Smoothstep(rHi-0.01, rHi+0.14, radMod)
		crownU := common.Constrain(0.65+0.22*crownDepth+0.14*(1.0-minRMetric)+0.13*aoCrevice-0.06*planeRibbon, 0.62, 0.99)

		valleyCol := baroqueEvalMultiStop6(s0, s1, s2, s3, s4, s5, valleyU)
		crownCol := baroqueEvalMultiStop6(s0, s1, s2, s3, s4, s5, crownU)

		albedo := baroqueLerpRGBA(valleyCol, crownCol, crownMask)
		if collarBand > 0.02 {
			ivorySilk := baroqueLerpRGBA(s3, s4, 0.36*aoCrevice+0.12*crownMask)
			albedo = baroqueLerpRGBA(albedo, ivorySilk, collarBand*0.78)
		}

		crestTip := crownMask * common.Smoothstep(0.56, 0.90, info.Thickness) * common.Smoothstep(0.54, 0.92, info.AO) * (1.0 - 0.45*crownDepth)
		if crestTip > 0.01 {
			albedo = baroqueLerpRGBA(albedo, s3, crestTip*0.38)
		}

		fluteCrest := (1.0 - crownMask) * common.Smoothstep(0.46, 0.86, flute+0.38*planeRibbon+0.22*info.Thickness) * info.AO
		if fluteCrest > 0.01 {
			albedo = baroqueLerpRGBA(albedo, s2, fluteCrest*0.44)
		}

		roughness := 0.115*(1.0-crownMask) + 0.39*crownMask - 0.025*planeRibbon
		pearlescence := 0.06*(1.0-crownMask) + 0.02*crownMask
		sss := 0.30*(1.0-crownMask) + 0.78*crownMask + 0.16*collarBand
		sssTint := baroqueLerpRGBA(valleyGlow, crownGlow, common.Smoothstep(0.20, 0.70, crownMask))

		emitCol := baroqueLerpRGBA(s1, cavityGlow, common.Smoothstep(0.18, 0.65, crownMask))
		emitStr := 0.038*(1.0-crownMask)*(0.35+0.65*planeRibbon) + (0.065*crownMask+0.045*collarBand)*(0.35+0.65*aoCrevice)

		return render.Fractal3DMaterial{
			Albedo:       albedo,
			Roughness:    common.Constrain(roughness, 0.10, 0.55),
			SSS:          common.Clamp01(sss),
			SSSTint:      sssTint,
			Pearlescence: common.Clamp01(pearlescence),
			Emission:     emitCol,
			EmissionStr:  emitStr,
		}
	}
}

func buildBaroqueRenderConfig(s0, s1, s2, s3, s4 color.RGBA, keyDir render.Vec3) render.ThinLensRenderConfig {
	cfg := render.DefaultThinLensRenderConfig()
	cfg.MaxSteps = 160
	cfg.MinDist = 0.05
	cfg.MaxDist = 5.0
	cfg.PixelConeScale = 0.25
	cfg.AOScale = 0.045
	cfg.AOStrength = 1.24
	cfg.ShadowStrength = 0.64
	cfg.ShadowSoftness = 12.0
	cfg.SSSStrength = 0.86
	cfg.FogDensity = 0.07
	cfg.Exposure = 1.10
	cfg.Vibrance = 0.24
	cfg.KeyDir = keyDir.Normalize()
	cfg.KeyColor = color.RGBA{R: 255, G: 244, B: 220, A: 255}
	cfg.KeyIntensity = 1.58
	cfg.SkyColor = baroqueLerpRGBA(s2, s3, 0.24)
	cfg.SkyIntensity = 0.60
	cfg.RimColor = s4
	cfg.RimIntensity = 0.48
	cfg.BgTopColor = baroqueLerpRGBA(color.RGBA{R: 10, G: 18, B: 28, A: 255}, s0, 0.55)
	cfg.BgBottomColor = baroqueLerpRGBA(color.RGBA{R: 20, G: 34, B: 48, A: 255}, s1, 0.40)
	cfg.FogColor = baroqueLerpRGBA(color.RGBA{R: 14, G: 24, B: 36, A: 255}, s0, 0.55)
	return cfg
}
