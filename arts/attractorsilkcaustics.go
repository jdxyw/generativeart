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

type attractorSilkCaustics struct {
	samples  int
	folds    int
	exposure float64
}

// NewAttractorSilkCaustics returns an AttractorSilkCaustics generator that synthesizes
// a 64-Bit Linear HDR Long-Exposure Gossamer Silk-Light & Chaotic Caustic Fold Sculpture
// (64位线性高动态长曝光丝绸光影吸引子与焦散雕塑):
// projecting two interwoven 3D parametric Clifford-Gumowski-Mira harmonic silk manifolds
// with perspective depth-of-field sub-pixel bilinear splatting into a 64-bit float HDR
// accumulation buffer, producing razor-sharp optical caustic fold ridges, translucent
// bioluminescent sapphire/cyan/ember-gold organza veils, separable HDR atmospheric bloom,
// and log-density ACES filmic tone mapping over a velvet midnight-obsidian dark-room void.
func NewAttractorSilkCaustics(samples int, folds int, exposure float64) *attractorSilkCaustics {
	if samples <= 0 {
		samples = 2400000
	}
	if folds <= 0 {
		folds = 4
	}
	if exposure <= 0 {
		exposure = 1.0
	}
	return &attractorSilkCaustics{
		samples:  common.ConstrainInt(samples, 300000, 6000000),
		folds:    common.ConstrainInt(folds, 2, 8),
		exposure: common.Constrain(exposure, 0.35, 3.0),
	}
}

// Generative renders the static AttractorSilkCaustics composition.
func (asc *attractorSilkCaustics) Generative(c *generativeart.Canva) {
	asc.GenerativeFrame(c, 0, 1, 0.0)
}

// GenerativeFrame renders frame frameIdx of a seamless 360° looping AttractorSilkCaustics animation.
// Every occurrence of phi is strictly inside periodic sin/cos(k*phi) with integer k and
// deterministic uniform (u, v) surface sampling, guaranteeing 0 pixels difference between
// phase=0.0 and phase=1.0.
func (asc *attractorSilkCaustics) GenerativeFrame(c *generativeart.Canva, frameIdx, totalFrames int, phase float64) {
	w, h := c.Width(), c.Height()
	if w <= 0 || h <= 0 {
		return
	}
	fw, fh := float64(w), float64(h)
	minDim := math.Min(fw, fh)

	// Seamless 360° phase wrapping: phase=0.0 and phase=1.0 both map to p=0.0.
	p := phase - math.Floor(phase)
	phi := 2.0 * math.Pi * p

	rc := c.NewRenderCanvas()
	rc.SetRecordVector(false)

	// =========================================================================
	// 1. BIOLUMINESCENT SAPPHIRE / CYAN / EMBER-GOLD / ROSE-CORAL PALETTE
	// Supports -palette switching via render.ResolveCyclicGradient
	// =========================================================================
	palGrad := render.ResolveCyclicGradient(c.Opts().ColorSchema(), common.Biolum,
		color.RGBA{R: 22, G: 56, B: 168, A: 255},  // 0.00: Deep Sapphire-Indigo (#1638A8)
		color.RGBA{R: 26, G: 216, B: 232, A: 255}, // 0.28: Luminous Bioluminescent Cyan (#1AD8E8)
		color.RGBA{R: 88, G: 120, B: 246, A: 255}, // 0.52: Glacial Iridescent Azure-Violet (#5878F6)
		color.RGBA{R: 246, G: 166, B: 52, A: 255}, // 0.76: Fiery Amber-Gold (#F6A634)
		color.RGBA{R: 232, G: 74, B: 100, A: 255}, // 0.90: Luminous Rose-Coral (#E84A64)
		color.RGBA{R: 22, G: 56, B: 168, A: 255},  // 1.00: Wrap
	)

	sapphireIndigo := palGrad.SampleOklab(0.02)
	bioCyan := palGrad.SampleOklab(0.26)
	glacialAzure := palGrad.SampleOklab(0.48)
	amberGold := palGrad.SampleOklab(0.74)
	roseCoral := palGrad.SampleOklab(0.88)
	platinumCore := color.RGBA{R: 250, G: 253, B: 255, A: 255}

	// Precompute 1024-entry linear-RGB LUTs for primary sapphire-cyan-azure silk
	// and secondary ember-gold-coral-turquoise counter-veil to make the 1.8M-sample
	// inner loop completely allocation-free and blazingly fast.
	const lutSize = 1024
	var primaryLUT [lutSize][3]float64
	var secondaryLUT [lutSize][3]float64
	for i := 0; i < lutSize; i++ {
		t := float64(i) / float64(lutSize-1)

		// Primary silk progression: Deep Sapphire -> Glacial Azure -> Bioluminescent Cyan -> Champagne-Platinum kiss
		var pCol color.RGBA
		if t < 0.38 {
			u := common.Smoothstep(0.0, 0.38, t)
			pCol = render.LerpOklab(sapphireIndigo, glacialAzure, u)
		} else if t < 0.78 {
			u := common.Smoothstep(0.38, 0.78, t)
			pCol = render.LerpOklab(glacialAzure, bioCyan, u)
		} else {
			u := common.Smoothstep(0.78, 1.0, t)
			pCol = render.LerpOklab(bioCyan, render.LerpOklab(amberGold, platinumCore, 0.55), u*0.72)
		}
		pr, pg, pb, _ := render.ColorToLinearRGB(pCol)
		primaryLUT[i] = [3]float64{pr, pg, pb}

		// Secondary harmonic veil progression: Glacial Sapphire -> Luminous Rose-Coral -> Fiery Amber-Gold -> Champagne-Cyan
		var sCol color.RGBA
		if t < 0.26 {
			u := common.Smoothstep(0.0, 0.26, t)
			sCol = render.LerpOklab(glacialAzure, roseCoral, u)
		} else if t < 0.72 {
			u := common.Smoothstep(0.26, 0.72, t)
			sCol = render.LerpOklab(roseCoral, amberGold, u)
		} else {
			u := common.Smoothstep(0.72, 1.0, t)
			sCol = render.LerpOklab(amberGold, render.LerpOklab(platinumCore, bioCyan, 0.45), u*0.68)
		}
		sr, sg, sb, _ := render.ColorToLinearRGB(sCol)
		secondaryLUT[i] = [3]float64{sr, sg, sb}
	}

	// =========================================================================
	// 2. 3D CAMERA & MANIFOLD PARAMETERS (SEAMLESS PERIODIC HARMONICS)
	// =========================================================================
	sinPhi := math.Sin(phi)
	cosPhi := math.Cos(phi)
	sin2Phi := math.Sin(2.0 * phi)
	cos2Phi := math.Cos(2.0 * phi)

	// Gentle 3D sculptural rotation so the silk manifold sweeps smoothly in 3D space
	rotX := 0.34 + 0.14*sinPhi
	rotY := -0.28 + 0.18*cosPhi
	rotZ := 0.18 + 0.08*sin2Phi

	cxRot, sxRot := math.Cos(rotX), math.Sin(rotX)
	cyRot, syRot := math.Cos(rotY), math.Sin(rotY)
	czRot, szRot := math.Cos(rotZ), math.Sin(rotZ)

	rotate3D := func(x, y, z float64) (float64, float64, float64) {
		// Rotate around Y
		x1 := x*cyRot + z*syRot
		z1 := -x*syRot + z*cyRot
		// Rotate around X
		y2 := y*cxRot - z1*sxRot
		z2 := y*sxRot + z1*cxRot
		// Rotate around Z
		x3 := x1*czRot - y2*szRot
		y3 := x1*szRot + y2*czRot
		return x3, y3, z2
	}

	// Scale sample counts proportionally to canvas resolution and asc.samples.
	// Precomputed v-harmonic tables + small-angle R2 jitter allow 1.55x denser
	// oversampling at higher speed, matching the ~11.5:1 geometric arc-length ratio
	// of the 3D ribbon so both u-steps and v-steps are strictly sub-pixel (< 0.50 px).
	areaScale := common.Constrain((fw*fh)/(600.0*600.0), 0.5, 2.5)
	totalSamples := int(float64(asc.samples) * 1.55 * math.Sqrt(areaScale))
	primarySamples := int(float64(totalSamples) * 0.68)
	secondarySamples := totalSamples - primarySamples

	uStepsA := common.MaxInt(int(math.Sqrt(float64(primarySamples)*11.5)), 2200)
	vStepsA := common.MaxInt(primarySamples/uStepsA, 220)

	uStepsB := common.MaxInt(int(math.Sqrt(float64(secondarySamples)*11.5)), 1600)
	vStepsB := common.MaxInt(secondarySamples/uStepsB, 170)

	foldFreq := float64(asc.folds)
	cx := fw * 0.50
	cy := fh * 0.50
	projScale := minDim * 0.268
	camDist := 4.30
	focalZ := 0.12 * cos2Phi

	// Precompute v-axis harmonic LUTs for Primary Manifold (A) and Secondary Veil (B)
	type vHarmonicA struct {
		vBase            float64
		sinArg1, cosArg1 float64 // 0.6 * pi * v
		sinArg2, cosArg2 float64 // 0.5 * pi * v
		sin2V, cos2V     float64 // 2.0 * v
		sin32V, cos32V   float64 // 3.2 * v
		sin09V, cos09V   float64 // 0.9 * v
		sin26V, cos26V   float64 // 2.6 * v
		edgeHem          float64
	}
	vLutA := make([]vHarmonicA, vStepsA)
	invVA := 2.0 / float64(vStepsA)
	for iv := 0; iv < vStepsA; iv++ {
		vb := -1.0 + (float64(iv)+0.5)*invVA
		a1 := 0.6 * math.Pi * vb
		a2 := 0.5 * math.Pi * vb
		absV := math.Abs(vb)
		edgeEnv := 1.0 - 0.24*vb*vb
		hemCaustic := 1.0 + 0.62*math.Exp(-38.0*(absV-0.90)*(absV-0.90)) + 0.22*math.Exp(-28.0*vb*vb)
		vLutA[iv] = vHarmonicA{
			vBase:   vb,
			sinArg1: math.Sin(a1), cosArg1: math.Cos(a1),
			sinArg2: math.Sin(a2), cosArg2: math.Cos(a2),
			sin2V: math.Sin(2.0 * vb), cos2V: math.Cos(2.0 * vb),
			sin32V: math.Sin(3.2 * vb), cos32V: math.Cos(3.2 * vb),
			sin09V: math.Sin(0.9 * vb), cos09V: math.Cos(0.9 * vb),
			sin26V: math.Sin(2.6 * vb), cos26V: math.Cos(2.6 * vb),
			edgeHem: edgeEnv * hemCaustic,
		}
	}

	type vHarmonicB struct {
		vBase          float64
		sin08V, cos08V float64 // 0.8 * v
		sinArg1, cosArg1 float64 // 0.7 * pi * v
		sinArg2, cosArg2 float64 // 0.65 * pi * v
		sin22V, cos22V float64 // 2.2 * v
		sin07V, cos07V float64 // 0.7 * v
		sin24V, cos24V float64 // 2.4 * v
		edgeHem        float64
	}
	vLutB := make([]vHarmonicB, vStepsB)
	invVB := 2.0 / float64(vStepsB)
	for iv := 0; iv < vStepsB; iv++ {
		vb := -1.0 + (float64(iv)+0.5)*invVB
		a1 := 0.7 * math.Pi * vb
		a2 := 0.65 * math.Pi * vb
		absV := math.Abs(vb)
		edgeEnv := 1.0 - 0.30*vb*vb
		hemCaustic := 1.0 + 0.65*math.Exp(-40.0*(absV-0.88)*(absV-0.88)) + 0.20*math.Exp(-26.0*vb*vb)
		vLutB[iv] = vHarmonicB{
			vBase:   vb,
			sin08V:  math.Sin(0.8 * vb), cos08V: math.Cos(0.8 * vb),
			sinArg1: math.Sin(a1), cosArg1: math.Cos(a1),
			sinArg2: math.Sin(a2), cosArg2: math.Cos(a2),
			sin22V:  math.Sin(2.2 * vb), cos22V: math.Cos(2.2 * vb),
			sin07V:  math.Sin(0.7 * vb), cos07V: math.Cos(0.7 * vb),
			sin24V:  math.Sin(2.4 * vb), cos24V: math.Cos(2.4 * vb),
			edgeHem: edgeEnv * hemCaustic,
		}
	}

	// =========================================================================
	// 3. PARALLEL 64-BIT FLOAT HDR SUB-PIXEL BILINEAR + GAUSSIAN TENT SPLATTER
	// Each worker accumulates into its own [w*h*4] slice (R, G, B, Density)
	// and reduces into the master HDR buffer.
	// =========================================================================
	nPix := w * h
	workers := runtime.NumCPU()
	if workers < 1 {
		workers = 1
	}
	if workers > 16 {
		workers = 16
	}

	workerBufs := make([][]float64, workers)
	for wIdx := 0; wIdx < workers; wIdx++ {
		workerBufs[wIdx] = make([]float64, nPix*4)
	}

	// splatSample deposits a 3D projected silk sample with sub-pixel 2x2 bilinear filtering
	// plus a contiguous 1-pixel ring soft tent filter so adjacent filaments fuse into
	// continuous, grain-free organza veils while keeping focal-plane caustic folds razor-sharp.
	splatSample := func(buf []float64, px, py, zCam, rVal, gVal, bVal, weight float64) {
		x0 := int(math.Floor(px))
		y0 := int(math.Floor(py))
		if x0 < 2 || x0 >= w-3 || y0 < 2 || y0 >= h-3 {
			return
		}
		fx := px - float64(x0)
		fy := py - float64(y0)

		w00 := (1.0 - fx) * (1.0 - fy)
		w10 := fx * (1.0 - fy)
		w01 := (1.0 - fx) * fy
		w11 := fx * fy

		defocus := math.Abs(zCam - focalZ)
		// Always keep a subtle 14% contiguous neighbor blend to eliminate sub-pixel aliasing,
		// expanding smoothly with depth-of-field defocus away from the focal plane.
		coreShare := 0.86 / (1.0 + 0.48*defocus*defocus)
		haloShare := (1.0 - coreShare) * 0.125

		cw := weight * coreShare
		idx00 := (y0*w + x0) * 4
		idx10 := idx00 + 4
		idx01 := idx00 + w*4
		idx11 := idx01 + 4

		c00 := cw * w00
		buf[idx00] += rVal * c00
		buf[idx00+1] += gVal * c00
		buf[idx00+2] += bVal * c00
		buf[idx00+3] += c00

		c10 := cw * w10
		buf[idx10] += rVal * c10
		buf[idx10+1] += gVal * c10
		buf[idx10+2] += bVal * c10
		buf[idx10+3] += c10

		c01 := cw * w01
		buf[idx01] += rVal * c01
		buf[idx01+1] += gVal * c01
		buf[idx01+2] += bVal * c01
		buf[idx01+3] += c01

		c11 := cw * w11
		buf[idx11] += rVal * c11
		buf[idx11+1] += gVal * c11
		buf[idx11+2] += bVal * c11
		buf[idx11+3] += c11

		// Contiguous 8-neighbor soft tent/DOF filter around the 2x2 core
		hw := weight * haloShare
		rH, gH, bH := rVal*hw, gVal*hw, bVal*hw
		rowStride := w * 4
		n0 := idx00 - rowStride
		n1 := idx10 - rowStride
		n2 := idx00 - 4
		n3 := idx10 + 4
		n4 := idx01 - 4
		n5 := idx11 + 4
		n6 := idx01 + rowStride
		n7 := idx11 + rowStride

		buf[n0] += rH
		buf[n0+1] += gH
		buf[n0+2] += bH
		buf[n0+3] += hw

		buf[n1] += rH
		buf[n1+1] += gH
		buf[n1+2] += bH
		buf[n1+3] += hw

		buf[n2] += rH
		buf[n2+1] += gH
		buf[n2+2] += bH
		buf[n2+3] += hw

		buf[n3] += rH
		buf[n3+1] += gH
		buf[n3+2] += bH
		buf[n3+3] += hw

		buf[n4] += rH
		buf[n4+1] += gH
		buf[n4+2] += bH
		buf[n4+3] += hw

		buf[n5] += rH
		buf[n5+1] += gH
		buf[n5+2] += bH
		buf[n5+3] += hw

		buf[n6] += rH
		buf[n6+1] += gH
		buf[n6+2] += bH
		buf[n6+3] += hw

		buf[n7] += rH
		buf[n7+1] += gH
		buf[n7+2] += bH
		buf[n7+3] += hw
	}

	// Normalize sample weight so density is resolution- and sample-count-invariant
	normWeightA := (380000.0 / float64(uStepsA*vStepsA)) * areaScale
	normWeightB := (210000.0 / float64(uStepsB*vStepsB)) * areaScale

	var wg sync.WaitGroup
	for wIdx := 0; wIdx < workers; wIdx++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			buf := workerBufs[workerID]

			// -----------------------------------------------------------------
			// (A) PRIMARY 3D SILK-SHEET CAUSTIC MANIFOLD
			// Uses Martin Roberts R2 2D quasi-random sub-cell jitter (du, dv)
			// to eliminate any regular grid/corduroy aliasing while preserving
			// 100% deterministic 0-pixel loop periodicity.
			// -----------------------------------------------------------------
			uStartA := (workerID * uStepsA) / workers
			uEndA := ((workerID + 1) * uStepsA) / workers
			invUA := 2.0 * math.Pi / float64(uStepsA)

			for iu := uStartA; iu < uEndA; iu++ {
				uBase := (float64(iu) + 0.5) * invUA
				sinUB, cosUB := math.Sin(uBase), math.Cos(uBase)
				sin2UPhiB := math.Sin(2.0*uBase + phi)
				cos2UPhiB := math.Cos(2.0*uBase + phi)
				sin3UPhiB := math.Sin(3.0*uBase - phi)
				cos3UPhiB := math.Cos(3.0*uBase - phi)
				sin3UPlusPhiB := math.Sin(3.0*uBase + phi)
				cos3UPlusPhiB := math.Cos(3.0*uBase + phi)
				cos3UB := math.Cos(3.0 * uBase)
				sin3UB := math.Sin(3.0 * uBase)
				sinFUB := math.Sin(foldFreq * uBase)
				cosFUB := math.Cos(foldFreq * uBase)
				sinFUPhiB := math.Sin(foldFreq*uBase - phi)
				cosFUPhiB := math.Cos(foldFreq*uBase - phi)
				sinUPhiB := math.Sin(uBase + phi)
				cosUPhiB := math.Cos(uBase + phi)
				sinUMinusPhiB := math.Sin(uBase - phi)
				cosUMinusPhiB := math.Cos(uBase - phi)

				// Golden-ratio / R2 quasi-random base for iu
				r2U := float64(iu) * 0.7548776662466927
				r2V := float64(iu) * 0.5698402909980532

				for iv := 0; iv < vStepsA; iv++ {
					vt := vLutA[iv]
					// Deterministic 2D R2 low-discrepancy sub-cell offset in [-0.5, 0.5)
					fIv := float64(iv)
					jx := r2U + fIv*0.5698402909980532
					jx = jx - math.Floor(jx) - 0.5
					jy := r2V + fIv*0.7548776662466927
					jy = jy - math.Floor(jy) - 0.5

					du := jx * invUA
					dv := jy * invVA
					v := vt.vBase + dv

					// First-order small-angle rotation for jittered u and v
					sinU := sinUB + du*cosUB
					cosU := cosUB - du*sinUB
					sin2UPhi := sin2UPhiB + 2.0*du*cos2UPhiB
					cos2UPhi := cos2UPhiB - 2.0*du*sin2UPhiB
					sin3UPhi := sin3UPhiB + 3.0*du*cos3UPhiB
					sin3UPlusPhi := sin3UPlusPhiB + 3.0*du*cos3UPlusPhiB
					cos3UPlusPhi := cos3UPlusPhiB - 3.0*du*sin3UPlusPhiB
					cos3U := cos3UB - 3.0*du*sin3UB
					sin3U := sin3UB + 3.0*du*cos3UB
					sinFU := sinFUB + foldFreq*du*cosFUB
					cosFU := cosFUB - foldFreq*du*sinFUB
					sinFUPhi := sinFUPhiB + foldFreq*du*cosFUPhiB
					cosFUPhi := cosFUPhiB - foldFreq*du*sinFUPhiB
					sinUPhi := sinUPhiB + du*cosUPhiB
					cosUPhi := cosUPhiB - du*sinUPhiB
					sinUMinusPhi := sinUMinusPhiB + du*cosUMinusPhiB
					cosUMinusPhi := cosUMinusPhiB - du*sinUMinusPhiB

					dArg1 := 0.6 * math.Pi * dv
					sinArg1 := vt.sinArg1 + dArg1*vt.cosArg1
					cosArg1 := vt.cosArg1 - dArg1*vt.sinArg1
					sinFUv := sinFU*cosArg1 + cosFU*sinArg1

					dArg2 := 0.5 * math.Pi * dv
					sinArg2 := vt.sinArg2 + dArg2*vt.cosArg2
					cosArg2 := vt.cosArg2 - dArg2*vt.sinArg2
					cos3Uv := cos3U*cosArg2 + sin3U*sinArg2

					d2V := 2.0 * dv
					sin2V := vt.sin2V + d2V*vt.cos2V
					cos2V := vt.cos2V - d2V*vt.sin2V
					sinUvPhi := sinUPhi*cos2V - cosUPhi*sin2V

					// Base 3D ribbon sweep with multi-harmonic figure-8 / trefoil twist and smooth fold waves
					radEnvelope := 1.16 + 0.43*v*cos2UPhi
					x3 := radEnvelope*cosU + 0.35*sin3UPhi + 0.23*v*sinFUv
					y3 := radEnvelope*sinU + 0.35*cos2UPhi + 0.25*v*cos3Uv
					z3 := 0.66*sin2UPhi + 0.45*v*sinUvPhi + 0.28*cosFUPhi

					// Coupled Clifford / Gumowski-Mira harmonic silk pleat modulation
					pleat := math.Sin(2.5*x3 - 1.6*y3 + phi)
					causticTwist := math.Cos(2.2*y3 + 1.8*z3 - phi)
					envV := 1.0 - 0.38*v*v
					x3 += 0.14 * envV * pleat
					y3 += 0.14 * envV * causticTwist
					z3 += 0.12 * (sin3UPlusPhi*vt.cos32V + cos3UPlusPhi*vt.sin32V)

					rx, ry, rz := rotate3D(x3, y3, z3)
					denom := camDist - rz
					if denom < 1.2 {
						denom = 1.2
					}
					persp := camDist / denom

					px := cx + rx*projScale*persp
					py := cy + ry*projScale*persp

					// Smooth color parameter from (u, v), 3D fold curvature, and depth
					uColor := 0.5 + 0.5*(sinUMinusPhi*vt.cos09V+cosUMinusPhi*vt.sin09V)
					cosFold26V := cosFUPhi*vt.cos26V - sinFUPhi*vt.sin26V
					foldCurv := 0.5 + 0.5*cosFold26V
					tCol := common.Clamp01(0.48*uColor + 0.34*foldCurv + 0.18*(0.5+0.5*v))
					lutIdx := int(tCol * float64(lutSize-1))
					rgb := primaryLUT[lutIdx]

					// Smooth organza sculptural sheen & luminous hem caustics (no high-freq v-striping)
					sheen := 0.90 + 0.10*cosFold26V
					wSample := normWeightA * vt.edgeHem * sheen

					splatSample(buf, px, py, rz, rgb[0], rgb[1], rgb[2], wSample)
				}
			}

			// -----------------------------------------------------------------
			// (B) SECONDARY INTERWOVEN HARMONIC SILK VEIL (EMBER-GOLD / CORAL)
			// -----------------------------------------------------------------
			uStartB := (workerID * uStepsB) / workers
			uEndB := ((workerID + 1) * uStepsB) / workers
			invUB := 2.0 * math.Pi / float64(uStepsB)
			fm1 := foldFreq - 1.0
			fp1 := foldFreq + 1.0

			for iu := uStartB; iu < uEndB; iu++ {
				uBase := (float64(iu) + 0.5) * invUB
				sinUB, cosUB := math.Sin(uBase), math.Cos(uBase)
				sin2UB := math.Sin(2.0*uBase - phi)
				cos2UB := math.Cos(2.0*uBase - phi)
				sin2UPlusPhiB := math.Sin(2.0*uBase + phi)
				cos2UPlusPhiB := math.Cos(2.0*uBase + phi)
				sin3UB := math.Sin(3.0*uBase + phi)
				cos3UB := math.Cos(3.0*uBase + phi)
				sin3UMinusPhiB := math.Sin(3.0*uBase - phi)
				cos3UMinusPhiB := math.Cos(3.0*uBase - phi)
				sinFUB := math.Sin(fp1*uBase + phi)
				cosFUB := math.Cos(fp1*uBase + phi)
				sinFM1MinusPhiB := math.Sin(fm1*uBase - phi)
				cosFM1MinusPhiB := math.Cos(fm1*uBase - phi)
				sinFM1PlusPhiB := math.Sin(fm1*uBase + phi)
				cosFM1PlusPhiB := math.Cos(fm1*uBase + phi)
				sinUPlusPhiB := math.Sin(uBase + phi)
				cosUPlusPhiB := math.Cos(uBase + phi)
				sinUMinusPhiB := math.Sin(uBase - phi)
				cosUMinusPhiB := math.Cos(uBase - phi)

				r2U := float64(iu) * 0.7548776662466927
				r2V := float64(iu) * 0.5698402909980532

				for iv := 0; iv < vStepsB; iv++ {
					vt := vLutB[iv]
					fIv := float64(iv)
					jx := r2U + fIv*0.5698402909980532
					jx = jx - math.Floor(jx) - 0.5
					jy := r2V + fIv*0.7548776662466927
					jy = jy - math.Floor(jy) - 0.5

					du := jx * invUB
					dv := jy * invVB
					v := vt.vBase + dv

					sinU := sinUB + du*cosUB
					cosU := cosUB - du*sinUB
					sin2U := sin2UB + 2.0*du*cos2UB
					cos2U := cos2UB - 2.0*du*sin2UB
					sin2UPlusPhi := sin2UPlusPhiB + 2.0*du*cos2UPlusPhiB
					cos2UPlusPhi := cos2UPlusPhiB - 2.0*du*sin2UPlusPhiB
					sin3U := sin3UB + 3.0*du*cos3UB
					cos3U := cos3UB - 3.0*du*sin3UB
					sin3UMinusPhi := sin3UMinusPhiB + 3.0*du*cos3UMinusPhiB
					cos3UMinusPhi := cos3UMinusPhiB - 3.0*du*sin3UMinusPhiB
					sinFU := sinFUB + fp1*du*cosFUB
					sinFM1MinusPhi := sinFM1MinusPhiB + fm1*du*cosFM1MinusPhiB
					cosFM1MinusPhi := cosFM1MinusPhiB - fm1*du*sinFM1MinusPhiB
					sinFM1PlusPhi := sinFM1PlusPhiB + fm1*du*cosFM1PlusPhiB
					cosFM1PlusPhi := cosFM1PlusPhiB - fm1*du*sinFM1PlusPhiB
					sinUPlusPhi := sinUPlusPhiB + du*cosUPlusPhiB
					cosUPlusPhi := cosUPlusPhiB - du*sinUPlusPhiB
					sinUMinusPhi := sinUMinusPhiB + du*cosUMinusPhiB
					cosUMinusPhi := cosUMinusPhiB - du*sinUMinusPhiB

					dArg1 := 0.7 * math.Pi * dv
					sinArg1 := vt.sinArg1 + dArg1*vt.cosArg1
					cosArg1 := vt.cosArg1 - dArg1*vt.sinArg1

					dArg2 := 0.65 * math.Pi * dv
					sinArg2 := vt.sinArg2 + dArg2*vt.cosArg2
					cosArg2 := vt.cosArg2 - dArg2*vt.sinArg2

					d22V := 2.2 * dv
					sin22V := vt.sin22V + d22V*vt.cos22V
					cos22V := vt.cos22V - d22V*vt.sin22V

					// Counter-phase braided ribbon manifold intersecting the primary sculpture
					vTwist := 0.38 * v * (sin2U*vt.cos08V + cos2U*vt.sin08V)
					radB := 0.96 + vTwist + 0.24*cos3U
					x3 := radB*sinU + 0.42*cos2U + 0.27*v*(cosFM1MinusPhi*cosArg1+sinFM1MinusPhi*sinArg1)
					y3 := -radB*cosU + 0.38*sin3U + 0.26*v*(sin2UPlusPhi*cosArg2+cos2UPlusPhi*sinArg2)
					z3 := -0.58*cos2U + 0.48*v*(cosUMinusPhi*cos22V-sinUMinusPhi*sin22V) + 0.24*sinFU

					// Coupled harmonic ripple
					x3 += 0.11 * math.Cos(2.4*y3-phi)
					y3 += 0.11 * math.Sin(2.4*x3+phi)

					rx, ry, rz := rotate3D(x3, y3, z3)
					denom := camDist - rz
					if denom < 1.2 {
						denom = 1.2
					}
					persp := camDist / denom

					px := cx + rx*projScale*persp
					py := cy + ry*projScale*persp

					uColor := 0.5 + 0.5*(cosUPlusPhi*vt.cos07V-sinUPlusPhi*vt.sin07V)
					foldCurv := 0.5 + 0.5*(sinFM1PlusPhi*vt.cos22V-cosFM1PlusPhi*vt.sin22V)
					tCol := common.Clamp01(0.52*uColor + 0.32*foldCurv + 0.16*(0.5-0.5*v))
					lutIdx := int(tCol * float64(lutSize-1))
					rgb := secondaryLUT[lutIdx]

					sheen := 0.88 + 0.12*(vt.sin24V*cos3UMinusPhi-vt.cos24V*sin3UMinusPhi)
					wSample := normWeightB * 0.88 * vt.edgeHem * sheen

					splatSample(buf, px, py, rz, rgb[0], rgb[1], rgb[2], wSample)
				}
			}
		}(wIdx)
	}
	wg.Wait()

	// =========================================================================
	// 4. PARALLEL BUFFER REDUCTION & REFERENCE DENSITY COMPUTATION
	// =========================================================================
	masterBuf := workerBufs[0]
	if workers > 1 {
		var redWG sync.WaitGroup
		chunkPix := (nPix + workers - 1) / workers
		for wIdx := 0; wIdx < workers; wIdx++ {
			p0 := wIdx * chunkPix
			p1 := p0 + chunkPix
			if p0 >= nPix {
				break
			}
			if p1 > nPix {
				p1 = nPix
			}
			redWG.Add(1)
			go func(startIdx, endIdx int) {
				defer redWG.Done()
				start4 := startIdx * 4
				end4 := endIdx * 4
				for k := 1; k < workers; k++ {
					src := workerBufs[k]
					for i := start4; i < end4; i++ {
						masterBuf[i] += src[i]
					}
				}
			}(p0, p1)
		}
		redWG.Wait()
	}

	// Deterministic reference density from strided histogram quantiles,
	// robust against isolated 2D cusp singularities so all caustic ridges glow evenly.
	var maxD float64
	var sumTop float64
	var countTop int
	for i := 3; i < nPix*4; i += 16 {
		d := masterBuf[i]
		if d > maxD {
			maxD = d
		}
		if d > 1.0 {
			sumTop += d
			countTop++
		}
	}
	refD := maxD * 0.30
	if countTop > 32 {
		avgTop := sumTop / float64(countTop)
		refD = common.Constrain(avgTop*3.85, maxD*0.16, maxD*0.36)
	}
	if refD < 1.0 {
		refD = 1.0
	}

	// =========================================================================
	// 5. SEPARABLE 2-PASS HDR CAUSTIC GLOW BLOOM BUFFER
	// Extracts luminous caustic folds and diffuses a soft dark-room halo.
	// =========================================================================
	bloomR := make([]float64, nPix)
	bloomG := make([]float64, nPix)
	bloomB := make([]float64, nPix)
	tmpR := make([]float64, nPix)
	tmpG := make([]float64, nPix)
	tmpB := make([]float64, nPix)

	invRefD := 1.0 / refD
	for i := 0; i < nPix; i++ {
		i4 := i * 4
		d := masterBuf[i4+3]
		if d > 0.05 {
			dRatio := d * invRefD
			// Soft cusp shoulder so isolated singularities don't dominate the bloom halo
			dSoft := dRatio / (1.0 + 0.10*dRatio)
			glowW := math.Log1p(dSoft * 5.5)
			invD := 1.0 / d
			bloomR[i] = (masterBuf[i4] * invD) * glowW
			bloomG[i] = (masterBuf[i4+1] * invD) * glowW
			bloomB[i] = (masterBuf[i4+2] * invD) * glowW
		}
	}

	// 9-tap separable Gaussian-like kernel (radius scaled to canvas size)
	step := common.MaxInt(int(math.Round(minDim/300.0)), 1)
	var kWeights = [5]float64{0.28, 0.21, 0.11, 0.035, 0.005}

	// Horizontal blur pass
	var blurWG sync.WaitGroup
	rowsPerWorker := (h + workers - 1) / workers
	for wIdx := 0; wIdx < workers; wIdx++ {
		y0 := wIdx * rowsPerWorker
		y1 := y0 + rowsPerWorker
		if y0 >= h {
			break
		}
		if y1 > h {
			y1 = h
		}
		blurWG.Add(1)
		go func(startY, endY int) {
			defer blurWG.Done()
			for y := startY; y < endY; y++ {
				rowOff := y * w
				for x := 0; x < w; x++ {
					idx := rowOff + x
					accR := bloomR[idx] * kWeights[0]
					accG := bloomG[idx] * kWeights[0]
					accB := bloomB[idx] * kWeights[0]
					for tap := 1; tap <= 4; tap++ {
						kw := kWeights[tap]
						dx := tap * step
						xL := x - dx
						if xL < 0 {
							xL = 0
						}
						xR := x + dx
						if xR >= w {
							xR = w - 1
						}
						iL := rowOff + xL
						iR := rowOff + xR
						accR += (bloomR[iL] + bloomR[iR]) * kw
						accG += (bloomG[iL] + bloomG[iR]) * kw
						accB += (bloomB[iL] + bloomB[iR]) * kw
					}
					tmpR[idx] = accR
					tmpG[idx] = accG
					tmpB[idx] = accB
				}
			}
		}(y0, y1)
	}
	blurWG.Wait()

	// Vertical blur pass
	for wIdx := 0; wIdx < workers; wIdx++ {
		y0 := wIdx * rowsPerWorker
		y1 := y0 + rowsPerWorker
		if y0 >= h {
			break
		}
		if y1 > h {
			y1 = h
		}
		blurWG.Add(1)
		go func(startY, endY int) {
			defer blurWG.Done()
			for y := startY; y < endY; y++ {
				rowOff := y * w
				for x := 0; x < w; x++ {
					idx := rowOff + x
					accR := tmpR[idx] * kWeights[0]
					accG := tmpG[idx] * kWeights[0]
					accB := tmpB[idx] * kWeights[0]
					for tap := 1; tap <= 4; tap++ {
						kw := kWeights[tap]
						dy := tap * step
						yU := y - dy
						if yU < 0 {
							yU = 0
						}
						yD := y + dy
						if yD >= h {
							yD = h - 1
						}
						iU := yU*w + x
						iD := yD*w + x
						accR += (tmpR[iU] + tmpR[iD]) * kw
						accG += (tmpG[iU] + tmpG[iD]) * kw
						accB += (tmpB[iU] + tmpB[iD]) * kw
					}
					bloomR[idx] = accR
					bloomG[idx] = accG
					bloomB[idx] = accB
				}
			}
		}(y0, y1)
	}
	blurWG.Wait()

	// =========================================================================
	// 6. LOG-DENSITY HDR TONE MAPPING & ACES FILMIC COMPOSITING OVER OBSIDIAN VOID
	// =========================================================================
	// Deep Velvet Obsidian background (#040712)
	bgR, bgG, bgB, _ := render.ColorToLinearRGB(color.RGBA{R: 4, G: 7, B: 18, A: 255})
	platR, platG, platB, _ := render.ColorToLinearRGB(platinumCore)
	sapR, sapG, sapB, _ := render.ColorToLinearRGB(sapphireIndigo)

	kLog := 16.0 * asc.exposure
	logDenom := math.Log1p(kLog)
	if logDenom < 1e-9 {
		logDenom = 1.0
	}

	acesFilm := func(x float64) float64 {
		if x <= 0 {
			return 0
		}
		num := x * (2.51*x + 0.03)
		den := x*(2.43*x+0.59) + 0.14
		return common.Clamp01(num / den)
	}

	invHalfW := 2.0 / fw
	invHalfH := 2.0 / fh

	for wIdx := 0; wIdx < workers; wIdx++ {
		y0 := wIdx * rowsPerWorker
		y1 := y0 + rowsPerWorker
		if y0 >= h {
			break
		}
		if y1 > h {
			y1 = h
		}
		blurWG.Add(1)
		go func(startY, endY int) {
			defer blurWG.Done()
			for py := startY; py < endY; py++ {
				ny := (float64(py) + 0.5 - cy) * invHalfH
				rowOff := py * w
				for px := 0; px < w; px++ {
					nx := (float64(px) + 0.5 - cx) * invHalfW
					radSq := nx*nx + ny*ny

					// Velvet dark-room obsidian background with ultra-subtle radial ambient glow
					vig := 1.0 - 0.32*common.Smoothstep(0.35, 1.65, radSq)
					ambGlow := 0.012 * math.Exp(-1.8*radSq)
					rOut := bgR*vig + sapR*ambGlow
					gOut := bgG*vig + sapG*ambGlow
					bOut := bgB*vig + sapB*ambGlow

					idx := rowOff + px
					i4 := idx * 4
					d := masterBuf[i4+3]

					// Add soft atmospheric dark-room bloom halo
					bR := bloomR[idx] * 0.24 * asc.exposure
					bG := bloomG[idx] * 0.24 * asc.exposure
					bB := bloomB[idx] * 0.24 * asc.exposure

					if d > 1e-6 {
						invD := 1.0 / d
						cR := masterBuf[i4] * invD
						cG := masterBuf[i4+1] * invD
						cB := masterBuf[i4+2] * invD

						dRatio := (d * invRefD) * asc.exposure
						// Smooth shoulder compression prevents singular 2D cusps from clipping to flat white blobs
						dSoft := dRatio / (1.0 + 0.075*dRatio)
						logInt := math.Log1p(kLog*dSoft) / logDenom

						// Silky gossamer midtones + razor-sharp incandescent caustic fold peaks
						veilIntensity := math.Pow(common.Clamp01(logInt), 0.74) * 1.48
						causticSurge := math.Pow(math.Max(logInt-0.46, 0.0)/0.54, 1.95) * 1.65

						hdrR := cR*veilIntensity + bR
						hdrG := cG*veilIntensity + bG
						hdrB := cB*veilIntensity + bB

						// Chromatic platinum-core bloom along the highest-density caustic creases
						if causticSurge > 0 {
							coreMix := common.Clamp01(causticSurge * 0.56)
							tintR := 0.72*platR + 0.28*cR
							tintG := 0.72*platG + 0.28*cG
							tintB := 0.72*platB + 0.28*cB
							hdrR = hdrR*(1.0+0.48*causticSurge) + tintR*coreMix*1.18
							hdrG = hdrG*(1.0+0.48*causticSurge) + tintG*coreMix*1.18
							hdrB = hdrB*(1.0+0.48*causticSurge) + tintB*coreMix*1.18
						}

						rOut += hdrR
						gOut += hdrG
						bOut += hdrB
					} else {
						rOut += bR
						gOut += bG
						bOut += bB
					}

					rc.SetPixelLinear(
						px,
						py,
						acesFilm(rOut),
						acesFilm(gOut),
						acesFilm(bOut),
						1.0,
					)
				}
			}
		}(y0, y1)
	}
	blurWG.Wait()

	c.MergeRenderCanvas(rc)
}
