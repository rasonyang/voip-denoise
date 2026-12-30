// SPDX-License-Identifier: Apache-2.0 AND BSD-3-Clause
//
// Ported from RNNoise (src/denoise.c); see NOTICE.

package voipdenoise

import (
	"math"
	"math/cmplx"
)

const (
	pi = math.Pi
	// bandEnd is where the last band ends, in 50 Hz bins: 20 kHz.
	bandEnd = 400
)

// bandStart lists where the bands begin, in 50 Hz bins. With a 20 ms window
// that is the bin spacing at every sample rate, so the bands keep the
// frequencies the model was trained with; those above half the sample rate are
// empty, as in the band-limited part of the training data.
var bandStart = [numBands + 2]int{
	0, 2, 4, 6, 8, 10, 12, 15, 18, 21, 24, 28, 32, 36, 41, 47, 53, 60, 68, 77, 87, 98, 110, 124,
	140, 157, 176, 198, 223, 251, 282, 317, 356, bandEnd,
}

// tables holds what depends only on the sample rate. It is read-only.
type tables struct {
	hop        int       // 10 ms
	window     []float32 // one hop, rising; the falling half mirrors it
	fft        *fft
	band       []int     // for each bin, the band that begins at or before it
	frac       []float32 // and how far the bin is towards the next band
	dct        [numBands][numBands]float32
	pole       [2]float64 // high-pass denominator
	pitchScale float32    // converts a period to samples at 48 kHz
}

func newTables(rate int) *tables {
	hop := rate / 100
	t := &tables{
		hop:        hop,
		window:     make([]float32, hop),
		fft:        newFFT(2 * hop),
		pitchScale: 48000 / float32(rate),
	}
	for i := range t.window {
		s := math.Sin(.5 * pi * (float64(i) + .5) / float64(hop))
		t.window[i] = float32(math.Sin(.5 * pi * s * s))
	}
	for b := range numBands + 1 {
		width := bandStart[b+1] - bandStart[b]
		for i := range width {
			if bandStart[b]+i <= hop {
				t.band = append(t.band, b)
				t.frac = append(t.frac, float32(i)/float32(width))
			}
		}
	}
	for i := range t.dct {
		for j := range t.dct[i] {
			v := math.Cos((float64(j)+.5)*float64(i)*pi/numBands) * math.Sqrt(2./22)
			if i == 0 {
				v *= math.Sqrt(.5)
			}
			t.dct[i][j] = float32(v)
		}
	}
	// The poles of RNNoise's 48 kHz high-pass, moved to the same frequency.
	pole := cmplx.Pow((1.99599+cmplx.Sqrt(1.99599*1.99599-4*.99600))/2, complex(48000/float64(rate), 0))
	t.pole = [2]float64{-2 * real(pole), real(pole)*real(pole) + imag(pole)*imag(pole)}
	return t
}

// spectrum is one analysis window: its bins, those of the window one pitch
// period earlier, and the energies and correlation of the two in each band.
type spectrum struct {
	bins, pitch               []complex64
	energy, pitchEnergy, corr [numBands]float32
}

// denoiser is the state of the model for one stream.
type denoiser struct {
	*tables
	model   *Model
	net     network
	tracker pitchTracker

	highPass  [2]float64
	history   []float32 // the longest pitch period and one window, newest last
	now, last *spectrum
	lastGains [numBands]float32

	block  []float32 // result of step: one window, already windowed
	a, b   []complex64
	binVal []float32
}

func newDenoiser(t *tables, m *Model) *denoiser {
	window := 2 * t.hop
	maxPeriod := 8 * t.hop / 5
	newSpectrum := func() *spectrum {
		return &spectrum{bins: make([]complex64, t.hop+1), pitch: make([]complex64, t.hop+1)}
	}
	return &denoiser{
		tables:  t,
		model:   m,
		tracker: newPitchTracker(t.hop/8, maxPeriod, window),
		history: make([]float32, maxPeriod+window),
		now:     newSpectrum(),
		last:    newSpectrum(),
		block:   make([]float32, window),
		a:       make([]complex64, window),
		b:       make([]complex64, window),
		binVal:  make([]float32, t.hop+1),
	}
}

// reset returns the denoiser to its initial state.
func (d *denoiser) reset() {
	d.net = network{}
	d.tracker.reset()
	d.highPass = [2]float64{}
	clear(d.history)
	for _, s := range []*spectrum{d.now, d.last} {
		clear(s.bins)
		clear(s.pitch)
		*s = spectrum{bins: s.bins, pitch: s.pitch}
	}
	d.lastGains = [numBands]float32{}
}

// step takes one hop of input at int16 scale and returns the speech
// probability of the window that ends one hop earlier. If synthesize is set,
// block becomes the denoised audio of that window; overlap-adding consecutive
// blocks gives the output.
func (d *denoiser) step(in []float32, synthesize bool) float32 {
	d.now, d.last = d.last, d.now
	now := d.now

	copy(d.history, d.history[d.hop:])
	d.filter(d.history[len(d.history)-d.hop:], in)
	newest := len(d.history) - 2*d.hop
	d.analyse(now.bins, d.history[newest:])
	d.bandEnergy(&now.energy, now.bins, now.bins)
	period := d.tracker.period(d.history)
	d.analyse(now.pitch, d.history[newest-period:][:2*d.hop])
	d.bandEnergy(&now.pitchEnergy, now.pitch, now.pitch)
	d.bandEnergy(&now.corr, now.bins, now.pitch)
	for i := range now.corr {
		now.corr[i] /= sqrt(.001 + now.energy[i]*now.pitchEnergy[i])
	}

	var speech float32
	var features [numFeatures]float32
	// Digital silence leaves the network as it is.
	if d.features(&features, period) {
		var gains [numBands]float32
		speech = d.net.run(d.model, &features, &gains)
		if synthesize {
			d.enhance(&gains)
		}
	}
	if synthesize {
		d.synthesize()
	}
	return speech
}

// filter removes rumble below about 30 Hz.
func (d *denoiser) filter(out, in []float32) {
	m0, m1 := d.highPass[0], d.highPass[1]
	for i, v := range in {
		x := float64(v)
		y := x + m0
		m0 = m1 - 2*x - d.pole[0]*y
		m1 = x - d.pole[1]*y
		out[i] = float32(y)
	}
	d.highPass = [2]float64{m0, m1}
}

// analyse sets out to the spectrum of one windowed window of x.
func (d *denoiser) analyse(out []complex64, x []float32) {
	last := 2*d.hop - 1
	for i, w := range d.window {
		d.a[i] = complex(x[i]*w, 0)
		d.a[last-i] = complex(x[last-i]*w, 0)
	}
	spec := d.fft.transform(d.a, d.b)
	scale := complex(1/float32(2*d.hop), 0)
	for i := range out {
		out[i] = spec[i] * scale
	}
}

// bandEnergy sets out to the correlation of x and y in each band.
func (d *denoiser) bandEnergy(out *[numBands]float32, x, y []complex64) {
	var sum [numBands + 2]float32
	for i, b := range d.band {
		v := real(x[i])*real(y[i]) + imag(x[i])*imag(y[i])
		sum[b] += (1 - d.frac[i]) * v
		sum[b+1] += d.frac[i] * v
	}
	sum[1] = (sum[0] + sum[1]) * 2 / 3
	sum[numBands] = (sum[numBands] + sum[numBands+1]) * 2 / 3
	copy(out[:], sum[1:])
}

// interpolateBands spreads a value per band over the bins, into d.binVal.
func (d *denoiser) interpolateBands(v *[numBands]float32) []float32 {
	var ext [numBands + 2]float32
	ext[0], ext[numBands+1] = v[0], v[numBands-1]
	copy(ext[1:], v[:])
	for i, b := range d.band {
		d.binVal[i] = (1-d.frac[i])*ext[b] + d.frac[i]*ext[b+1]
	}
	return d.binVal
}

// features fills the input of the network from the newest spectrum. It returns
// false if the window is silent.
func (d *denoiser) features(out *[numFeatures]float32, period int) bool {
	var logEnergy [numBands]float32
	loudest, follow := float32(-2), float32(-2)
	var total float32
	for i, e := range d.now.energy {
		v := float32(math.Log10(1e-2 + float64(e)))
		v = max(loudest-7, follow-1.5, v)
		loudest = max(loudest, v)
		follow = max(follow-1.5, v)
		logEnergy[i] = v
		total += e
	}
	if total < .04 {
		return false
	}
	for i := range numBands {
		out[i] = dot(d.dct[i][:], logEnergy[:])
		out[numBands+i] = dot(d.dct[i][:], d.now.corr[:])
	}
	out[0] -= 12
	out[1] -= 4
	out[2*numBands] = .01 * (float32(period)*d.pitchScale - 300)
	return true
}

// enhance applies the gains to the previous spectrum. The model is trained to
// look one hop ahead, so its gains belong there.
func (d *denoiser) enhance(gains *[numBands]float32) {
	s := d.last
	// Between the harmonics, noise is reduced by adding the signal one pitch
	// period earlier; the energy of each band is then restored.
	var mix, energy, norm [numBands]float32
	for i, g := range gains {
		c := s.corr[i]
		m := float32(1)
		if c <= g {
			m = c * c * (1 - g*g) / (.001 + g*g*(1-c*c))
			m = sqrt(max(0, min(1, m)))
		}
		mix[i] = m * sqrt(s.energy[i]/(1e-8+s.pitchEnergy[i]))
	}
	for i, v := range d.interpolateBands(&mix) {
		s.bins[i] += scale(s.pitch[i], v)
	}
	d.bandEnergy(&energy, s.bins, s.bins)
	for i := range norm {
		norm[i] = sqrt(s.energy[i] / (1e-8 + energy[i]))
	}
	for i, v := range d.interpolateBands(&norm) {
		s.bins[i] = scale(s.bins[i], v)
	}

	for i, g := range gains {
		g = max(g, .6*d.lastGains[i]) // a decay no faster than a small room
		gains[i] = g
		// Carry less gain over if the energy has just risen.
		d.lastGains[i] = min(1, g*(s.energy[i]+1e-3)/(d.now.energy[i]+1e-3))
	}
	for i, v := range d.interpolateBands(gains) {
		s.bins[i] = scale(s.bins[i], v)
	}
}

func scale(c complex64, v float32) complex64 { return complex(real(c)*v, imag(c)*v) }

func sqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }

// synthesize turns the previous spectrum back into audio.
func (d *denoiser) synthesize() {
	n := 2 * d.hop
	for i, c := range d.last.bins {
		d.a[i] = complex(real(c), -imag(c))
		if i > 0 && i < d.hop {
			d.a[n-i] = c
		}
	}
	out := d.fft.transform(d.a, d.b)
	for i, w := range d.window {
		d.block[i] = real(out[i]) * w
		d.block[n-1-i] = real(out[n-1-i]) * w
	}
}
