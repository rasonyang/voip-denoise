// SPDX-License-Identifier: Apache-2.0

package voipdenoise

import "math/cmplx"

// fft is an unscaled forward transform of a fixed size whose prime factors are
// small. It is read-only once built.
type fft struct {
	factors []int
	tw      []complex64 // tw[i] = exp(-2*pi*i/n)
}

func newFFT(n int) *fft {
	f := &fft{tw: make([]complex64, n)}
	for i := range f.tw {
		f.tw[i] = complex64(cmplx.Rect(1, -2*pi*float64(i)/float64(n)))
	}
	for p := 2; n > 1; p++ {
		for ; n%p == 0; n /= p {
			f.factors = append(f.factors, p)
		}
	}
	return f
}

// transform computes the transform of x and returns it in either x or y; both
// are overwritten. It is the Stockham algorithm, which needs no reordering.
func (f *fft) transform(x, y []complex64) []complex64 {
	total := len(f.tw)
	n, stride := total, 1
	for _, p := range f.factors {
		m := n / p
		for q := range m {
			for u := range p {
				w := f.tw[q*u*stride]
				out := y[stride*(p*q+u):][:stride]
				if p == 2 {
					a, b := x[stride*q:][:stride], x[stride*(q+m):][:stride]
					if u == 0 {
						for k := range out {
							out[k] = a[k] + b[k]
						}
					} else {
						for k := range out {
							out[k] = (a[k] - b[k]) * w
						}
					}
					continue
				}
				clear(out)
				for v := range p {
					wv := f.tw[u*v%p*(total/p)] * w
					in := x[stride*(q+m*v):][:stride]
					for k := range out {
						out[k] += in[k] * wv
					}
				}
			}
		}
		n, stride = m, stride*p
		x, y = y, x
	}
	return x
}
