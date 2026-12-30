// SPDX-License-Identifier: Apache-2.0

package voipdenoise

import (
	"encoding/binary"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"os"
	"sync"
	"testing"
)

// testModel is the default model; the weights package cannot be imported here.
var testModel = sync.OnceValue(func() *Model {
	f, err := os.Open("weights/telephone.bin")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	m, err := LoadModel(f)
	if err != nil {
		panic(err)
	}
	return m
})

func readData[T int16 | float32](t testing.TB, name string, skip int) []T {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	b = b[skip:]
	var zero T
	out := make([]T, len(b)/binary.Size(zero))
	if _, err := binary.Decode(b, binary.LittleEndian, out); err != nil {
		t.Fatal(err)
	}
	return out
}

func testAudio(t testing.TB) []int16 { return readData[int16](t, "street_reply_8k.wav", 44) }

// TestReference compares the kernel with two other implementations. They agree
// with each other to about 55 dB; the rest is rounding.
func TestReference(t *testing.T) {
	t.Parallel()
	audio := testAudio(t)
	for _, c := range []struct {
		name string
		rate int
	}{{"8k", 8000}, {"48k", 48000}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			wantAudio := readData[int16](t, "reference_"+c.name+".audio", 0)
			wantSpeech := readData[float32](t, "reference_"+c.name+".speech", 0)
			d := newDenoiser(newTables(c.rate), testModel())
			in, tail := make([]float32, d.hop), make([]float32, d.hop)
			var out []float32
			for h, want := range wantSpeech {
				for i := range in {
					in[i] = float32(audio[(h*d.hop+i)*8000/c.rate])
				}
				got := d.step(in, true)
				if diff := math.Abs(float64(got - want)); diff > .05 {
					t.Errorf("step %d: speech %.3f, want %.3f", h, got, want)
				}
				for i, v := range tail {
					out = append(out, v+d.block[i])
				}
				copy(tail, d.block[d.hop:])
			}
			var signal, noise float64
			for i, v := range out[len(out)-len(wantAudio):] {
				w := float64(wantAudio[i])
				signal += w * w
				noise += (float64(v) - w) * (float64(v) - w)
			}
			if snr := 10 * math.Log10(signal/noise); snr < 45 {
				t.Errorf("audio matches to %.1f dB, want 45", snr)
			}
		})
	}
}

func TestFFT(t *testing.T) {
	for _, n := range []int{160, 320, 960} {
		x := make([]complex64, n)
		want := make([]complex128, n)
		for i := range x {
			x[i] = complex(rand.Float32()-.5, rand.Float32()-.5)
			for k := range want {
				want[k] += complex128(x[i]) * cmplx.Rect(1, -2*pi*float64(i*k%n)/float64(n))
			}
		}
		for k, got := range newFFT(n).transform(x, make([]complex64, n)) {
			if cmplx.Abs(complex128(got)-want[k]) > 1e-4 {
				t.Fatalf("size %d, bin %d: %v, want %v", n, k, got, want[k])
			}
		}
	}
}

// TestQuantizedMul checks the paired multiplication against a plain one, for
// sparse and full matrices and for the largest possible sums.
func TestQuantizedMul(t *testing.T) {
	const rows, cols = 16, layerSize
	for name, value := range map[string]func() int8{
		"random":   func() int8 { return int8(rand.IntN(256) - 128) },
		"smallest": func() int8 { return -128 },
		"largest":  func() int8 { return 127 },
	} {
		for _, step := range []int{4, 12} {
			var q quantized
			var plain [rows][cols]float32
			for group := range rows / 8 {
				q.index = append(q.index, int32((cols+step-4)/step))
				for c := 0; c < cols; c += step {
					q.index = append(q.index, int32(c))
					for r := range 8 {
						for k := range 4 {
							w := value()
							q.weights = append(q.weights, w)
							plain[group*8+r][c+k] = float32(w)
						}
					}
				}
			}
			for r := range rows {
				q.scale = append(q.scale, float32(r+1))
				q.bias = append(q.bias, float32(-r))
			}
			for _, sign := range []float32{1, -1, 0} {
				x := make([]float32, cols)
				for i := range x {
					x[i] = sign
					if sign == 0 {
						x[i] = float32(rand.IntN(255)-127) / 127
					}
				}
				out := make([]float32, rows)
				q.mul(out, x)
				for r, got := range out {
					var sum float32
					for c, w := range plain[r] {
						sum += w * float32(math.Round(float64(127*x[c])))
					}
					if want := sum*q.scale[r] + q.bias[r]; got != want {
						t.Fatalf("%s, step %d, row %d: %v, want %v", name, step, r, got, want)
					}
				}
			}
		}
	}
}

func BenchmarkStep(b *testing.B) {
	audio := testAudio(b)
	for _, c := range []struct {
		name string
		rate int
	}{{"8k", 8000}, {"16k", 16000}} {
		b.Run(c.name, func(b *testing.B) {
			d := newDenoiser(newTables(c.rate), testModel())
			in := make([]float32, d.hop)
			at := 0
			b.ReportAllocs()
			for b.Loop() {
				for i := range in {
					in[i] = float32(audio[at%len(audio)])
					at++
				}
				d.step(in, true)
			}
		})
	}
}
