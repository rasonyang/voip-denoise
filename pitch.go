// SPDX-License-Identifier: Apache-2.0 AND BSD-3-Clause
//
// Ported from RNNoise (src/pitch.c, src/celt_lpc.c); see NOTICE.

package voipdenoise

import "math"

// pitchTracker finds the pitch period of the most recent window of a signal.
// Its buffers run at half the sample rate.
type pitchTracker struct {
	minPeriod, maxPeriod int // in samples at the full rate
	lp                   []float32
	xcorr                []float32
	x4, y4               []float32 // decimated once more
	energy               []float32 // energy of the window at each lag
	lastPeriod           int
	lastGain             float32
}

func newPitchTracker(minPeriod, maxPeriod, window int) pitchTracker {
	return pitchTracker{
		minPeriod: minPeriod,
		maxPeriod: maxPeriod,
		lp:        make([]float32, (maxPeriod+window)/2),
		xcorr:     make([]float32, maxPeriod/2),
		x4:        make([]float32, window/4),
		y4:        make([]float32, (maxPeriod+window)/4),
		energy:    make([]float32, maxPeriod/2+1),
	}
}

func (t *pitchTracker) reset() { t.lastPeriod, t.lastGain = 0, 0 }

// period returns the pitch period in buf, whose length is maxPeriod plus one
// window.
func (t *pitchTracker) period(buf []float32) int {
	t.whiten(buf)
	period := t.maxPeriod - t.search()
	return t.removeDoubling(period)
}

func dot(x, y []float32) float32 {
	var sum float32
	y = y[:len(x)]
	for i, v := range x {
		sum += v * y[i]
	}
	return sum
}

// whiten decimates x by two into t.lp and flattens its spectrum with a short
// linear prediction filter.
func (t *pitchTracker) whiten(x []float32) {
	lp := t.lp
	lp[0] = .5 * (.5*x[1] + x[0])
	for i := 1; i < len(lp); i++ {
		lp[i] = .5 * (.5*(x[2*i-1]+x[2*i+1]) + x[2*i])
	}

	var ac [5]float32
	for i := range ac {
		ac[i] = dot(lp[i:], lp)
		lag := .008 * float32(i)
		ac[i] -= ac[i] * lag * lag
	}
	ac[0] *= 1.0001 // noise floor at -40 dB
	lpc := levinson(&ac)
	bandwidth := float32(1)
	for i := range lpc {
		bandwidth *= .9
		lpc[i] *= bandwidth
	}
	const zero = .8
	fir := [5]float32{
		lpc[0] + zero,
		lpc[1] + zero*lpc[0],
		lpc[2] + zero*lpc[1],
		lpc[3] + zero*lpc[2],
		zero * lpc[3],
	}
	var mem [5]float32
	for i, v := range lp {
		lp[i] = v + fir[0]*mem[0] + fir[1]*mem[1] + fir[2]*mem[2] + fir[3]*mem[3] + fir[4]*mem[4]
		mem = [5]float32{v, mem[0], mem[1], mem[2], mem[3]}
	}
}

// levinson solves for linear prediction coefficients from an autocorrelation.
func levinson(ac *[5]float32) (lpc [4]float32) {
	if ac[0] == 0 {
		return lpc
	}
	residual := ac[0]
	for i := range lpc {
		r := ac[i+1]
		for j := range i {
			r += lpc[j] * ac[i-j]
		}
		r /= -residual
		prev := lpc
		lpc[i] = r
		for j := range i {
			lpc[j] = prev[j] + r*prev[i-1-j]
		}
		residual -= r * r * residual
		if residual < .001*ac[0] {
			break
		}
	}
	return lpc
}

// search returns the offset from the longest period at which the whitened
// window correlates best with the past.
func (t *pitchTracker) search() int {
	maxLag := t.maxPeriod - 3*t.minPeriod
	x, y := t.lp[t.maxPeriod/2:], t.lp
	for i := range t.x4 {
		t.x4[i] = x[2*i]
	}
	for i := range t.y4 {
		t.y4[i] = y[2*i]
	}

	coarse := t.xcorr[:maxLag/4]
	for i := range coarse {
		coarse[i] = dot(t.x4, t.y4[i:])
	}
	best, second := bestLags(coarse, t.y4, len(t.x4))

	fine := t.xcorr[:maxLag/2]
	for i := range fine {
		fine[i] = 0
		if abs(i-2*best) <= 2 || abs(i-2*second) <= 2 {
			fine[i] = max(-1, dot(x, y[i:]))
		}
	}
	best, _ = bestLags(fine, y, len(x))
	if best > 0 && best < len(fine)-1 {
		return 2*best - interpolate(fine[best-1], fine[best], fine[best+1])
	}
	return 2 * best
}

func abs(x int) int { return max(x, -x) }

// interpolate returns which way the true peak lies from the middle of three
// correlations: 1 if towards c, -1 if towards a.
func interpolate(a, b, c float32) int {
	switch {
	case c-a > .7*(b-a):
		return 1
	case a-c > .7*(b-c):
		return -1
	}
	return 0
}

// bestLags returns the two lags with the highest normalised correlation, given
// the correlation of an n-sample window with y at each lag.
func bestLags(xcorr, y []float32, n int) (best, second int) {
	second = 1
	bestNum, secondNum := float32(-1), float32(-1)
	var bestDen, secondDen float32
	energy := 1 + dot(y[:n], y)
	for i, c := range xcorr {
		if c > 0 {
			c *= 1e-12 // keeps the square in range
			num := c * c
			if num*secondDen > secondNum*energy {
				if num*bestDen > bestNum*energy {
					second, secondNum, secondDen = best, bestNum, bestDen
					best, bestNum, bestDen = i, num, energy
				} else {
					second, secondNum, secondDen = i, num, energy
				}
			}
		}
		energy = max(1, energy+y[i+n]*y[i+n]-y[i]*y[i])
	}
	return best, second
}

// secondCheck[k] is the multiple of period/k at which a true period of
// period/k must correlate too.
var secondCheck = [16]int{0, 0, 3, 2, 3, 2, 5, 2, 3, 2, 3, 2, 5, 2, 3, 2}

// removeDoubling returns period, or a fraction of it if that explains the
// signal as well.
func (t *pitchTracker) removeDoubling(period int) int {
	maxPeriod, minPeriod, prev := t.maxPeriod/2, t.minPeriod/2, t.lastPeriod/2
	x := t.lp[maxPeriod:]
	past := func(lag int) []float32 { return t.lp[maxPeriod-lag:][:len(x)] }
	gainOf := func(xy, yy float32) float32 {
		return xy / float32(math.Sqrt(float64(1+t.energy[0]*yy)))
	}

	t0 := min(period/2, maxPeriod-1)
	t.energy[0] = dot(x, x)
	yy := t.energy[0]
	for i := 1; i <= maxPeriod; i++ {
		first, last := t.lp[maxPeriod-i], x[len(x)-i]
		yy += first*first - last*last
		t.energy[i] = max(0, yy)
	}

	best := t0
	bestXY, bestYY := dot(x, past(t0)), t.energy[t0]
	g0 := gainOf(bestXY, bestYY)
	gain := g0
	for k := 2; k <= 15; k++ {
		t1 := (2*t0 + k) / (2 * k)
		if t1 < minPeriod {
			break
		}
		t2 := (2*secondCheck[k]*t0 + k) / (2 * k)
		if k == 2 {
			t2 = t0 + t1
			if t2 > maxPeriod {
				t2 = t0
			}
		}
		xy := .5 * (dot(x, past(t1)) + dot(x, past(t2)))
		yy := .5 * (t.energy[t1] + t.energy[t2])
		g1 := gainOf(xy, yy)

		var continuity float32
		switch d := abs(t1 - prev); {
		case d <= 1:
			continuity = t.lastGain
		case d <= 2 && 5*k*k < t0:
			continuity = .5 * t.lastGain
		}
		// Very short periods need more evidence.
		threshold := max(.3, .7*g0-continuity)
		if t1 < 3*minPeriod {
			threshold = max(.4, .85*g0-continuity)
		}
		if g1 > threshold {
			best, bestXY, bestYY, gain = t1, xy, yy, g1
		}
	}

	bestXY = max(0, bestXY)
	if bestYY > bestXY {
		gain = min(gain, bestXY/(bestYY+1))
	} else {
		gain = min(gain, 1)
	}
	offset := interpolate(dot(x, past(best-1)), dot(x, past(best)), dot(x, past(best+1)))
	t.lastPeriod = max(2*best+offset, t.minPeriod)
	t.lastGain = gain
	return t.lastPeriod
}
