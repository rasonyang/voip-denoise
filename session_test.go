// SPDX-License-Identifier: Apache-2.0

package voipdenoise

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
	"time"
)

var rates = []int{8000, 16000}

// unityModel passes audio unchanged except for the high-pass filter: with all
// weights at zero, the biases alone set every gain to 1 and the speech
// probability to that of speech.
func unityModel() *Model {
	zero := func(rows int) quantized {
		q := quantized{scale: make([]float32, rows), bias: make([]float32, rows)}
		for range rows / 8 {
			q.index = append(q.index, 0)
		}
		return q
	}
	m := &Model{
		conv1: dense{make([]float32, conv1Size*3*numFeatures), make([]float32, conv1Size)},
		conv2: zero(layerSize),
		gains: dense{make([]float32, numBands*outputSize), slices.Repeat([]float32{40}, numBands)},
		vad:   dense{make([]float32, outputSize), []float32{1}},
	}
	for i := range m.gru {
		m.gru[i].input, m.gru[i].recurrent = zero(3*layerSize), zero(3*layerSize)
	}
	return m
}

func newTestSession(t testing.TB, m *Model, cfg Config) *Session {
	t.Helper()
	if cfg.Budget == 0 {
		cfg.Budget = time.Hour // a slow test machine must not cause bypass
	}
	s, err := NewSession(m, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// slow makes the next n calls of s run over budget. Such a call reads the
// clock twice: when it starts and when it finds that it is late.
func slow(s *Session, n int) {
	reads := 0
	s.now = func() time.Time {
		reads++
		if reads == 2*n {
			s.now = time.Now
		}
		return time.Now().Add(time.Duration(reads%2) * -2 * time.Hour)
	}
}

// resample repeats samples to turn 8 kHz audio into audio of the given rate.
func resample(x []int16, rate int) []int16 {
	var out []int16
	for _, v := range x {
		for range rate / 8000 {
			out = append(out, v)
		}
	}
	return out
}

func sine(rate, n int, frequency, amplitude float64) []int16 {
	x := make([]int16, n)
	for i := range x {
		x[i] = int16(amplitude * math.Sin(2*math.Pi*frequency*float64(i)/float64(rate)))
	}
	return x
}

func delaySamples(rate int) int { return int(Delay * time.Duration(rate) / time.Second) }

// delayed returns x behind d samples of silence, cut to its length.
func delayed(x []int16, d int) []int16 {
	return append(make([]int16, d), x...)[:len(x)]
}

func TestNewSessionErrors(t *testing.T) {
	for _, c := range []struct {
		m   *Model
		cfg Config
	}{
		{testModel(), Config{SampleRate: 48000, Preset: Detect}},
		{testModel(), Config{SampleRate: 8000, Preset: 3}},
		{testModel(), Config{SampleRate: 8000, Preset: -1}},
		{testModel(), Config{SampleRate: 8000, Preset: Detect, Budget: -1}},
		{nil, Config{SampleRate: 8000, Preset: Detect}},
	} {
		if _, err := NewSession(c.m, c.cfg); err == nil {
			t.Errorf("%+v: no error", c.cfg)
		}
	}
	if _, err := NewSession(nil, Config{SampleRate: 8000}); err != nil {
		t.Errorf("Off without a model: %v", err)
	}
}

// TestDelay finds the lag at which the output of Telephone best matches its
// input. TestOriginal covers the other presets sample by sample.
func TestDelay(t *testing.T) {
	t.Parallel()
	for _, rate := range rates {
		in := resample(testAudio(t), rate)
		out := slices.Clone(in)
		newTestSession(t, testModel(), Config{SampleRate: rate, Preset: Telephone}).Process(out)
		best, lag := 0., 0
		for d := range 2 * delaySamples(rate) {
			var sum float64
			for i, v := range out[d:] {
				sum += float64(v) * float64(in[i])
			}
			if sum > best {
				best, lag = sum, d
			}
		}
		if lag != delaySamples(rate) {
			t.Errorf("%d Hz: delay is %d samples, want %d", rate, lag, delaySamples(rate))
		}
	}
}

// TestOriginal sends frames of random, often invalid lengths, with random
// overruns, and checks that the original audio always comes out bit for bit
// and Delay late.
func TestOriginal(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	for _, rate := range rates {
		for _, preset := range []Preset{Off, Detect} {
			in := make([]int16, 5*rate)
			for i := range in {
				in[i] = int16(random.IntN(1 << 16))
			}
			out := slices.Clone(in)
			s := newTestSession(t, unityModel(), Config{SampleRate: rate, Preset: preset})
			for rest := out; len(rest) > 0; {
				n := s.hop * random.IntN(4)
				if random.IntN(20) == 0 {
					n = random.IntN(3 * s.hop)
				}
				if random.IntN(20) == 0 {
					slow(s, 1)
				}
				n = min(n, len(rest))
				s.Process(rest[:n])
				rest = rest[n:]
			}
			if !slices.Equal(out, delayed(in, delaySamples(rate))) {
				t.Errorf("%d Hz, preset %d: output is not the delayed input", rate, preset)
			}
			if preset == Detect && s.Stats().Overruns*s.Stats().BadLength == 0 {
				t.Errorf("test caused no faults: %+v", s.Stats())
			}
		}
	}
}

// TestTransitions runs a sine through random faults of every kind. The output
// must keep the length and phase of the sine and never jump: the model's
// high-pass shifts a tone this low enough for an abrupt switch to show.
func TestTransitions(t *testing.T) {
	t.Parallel()
	const frequency, amplitude = 100, 8000
	random := rand.New(rand.NewPCG(3, 4))
	for _, rate := range rates {
		in := sine(rate, 60*rate, frequency, amplitude)
		out := slices.Clone(in)
		s := newTestSession(t, unityModel(), Config{SampleRate: rate, Preset: Telephone})
		transitions, before := 0, false
		for rest := out; len(rest) > 0; {
			n := 2 * s.hop
			switch random.IntN(150) {
			case 0:
				n = 1 + random.IntN(2*s.hop-1)
			case 1:
				slow(s, 1)
			case 2:
				s.model.net.gru[0][0] = float32(math.NaN())
			}
			n = min(n, len(rest))
			r := s.Process(rest[:n])
			if r.Bypassed != before {
				transitions++
			}
			before = r.Bypassed
			rest = rest[n:]
		}
		st := s.Stats()
		if transitions < 20 || st.Overruns == 0 || st.BadLength == 0 || st.NonFinite == 0 {
			t.Fatalf("test caused too few faults: %d transitions, %+v", transitions, st)
		}

		// A fade adds a little to the steepest slope of the sine.
		steepest := amplitude * (2*math.Pi*frequency + 200) / float64(rate)
		d := delaySamples(rate)
		for i := d + rate/10; i < len(out); i++ {
			if jump := math.Abs(float64(out[i]) - float64(out[i-1])); jump > steepest {
				t.Fatalf("%d Hz: jump of %.0f at sample %d, want at most %.0f", rate, jump, i, steepest)
			}
			if diff := math.Abs(float64(out[i]) - float64(in[i-d])); diff > .5*amplitude {
				t.Fatalf("%d Hz: sample %d is off by %.0f", rate, i, diff)
			}
		}
	}
}

// TestRecovery checks how long each fault keeps the session in bypass, and
// what the counters and results say.
func TestRecovery(t *testing.T) {
	const second = 50 // frames
	for _, preset := range []Preset{Detect, Telephone} {
		fade := 0
		if preset == Telephone {
			fade = 1 // the frame in which the model fades back in
		}
		for _, c := range []struct {
			name  string
			fault func(s *Session)
			bad   int // length of the faulty frame
			want  int // frames in bypass
			stats Stats
		}{
			// The overrun shows after the first of two steps.
			{"overrun", func(s *Session) { s.late = maxLate - 1; slow(s, 1) }, 160, second*3/2 + 1, Stats{Overruns: 1}},
			{"NaN", func(s *Session) { s.model.net.gru[0][0] = float32(math.NaN()) }, 160, second*3/2 + 1, Stats{NonFinite: 1}},
			{"length", func(*Session) {}, 161, second/2 + 1, Stats{BadLength: 1}},
			{"empty", func(*Session) {}, 0, second/2 + 1, Stats{BadLength: 1}},
		} {
			t.Run(fmt.Sprint(preset, c.name), func(t *testing.T) {
				s := newTestSession(t, unityModel(), Config{SampleRate: 8000, Preset: preset})
				in := sine(8000, 8000*5, 200, 8000)
				run := func(n int) Result {
					frame := in[:n]
					in = in[n:]
					return s.Process(frame)
				}
				for range 10 {
					if r := run(160); r.Bypassed || r.Speech == 1 {
						t.Fatalf("before the fault: %+v", r)
					}
				}
				c.fault(s)
				r, bypassed := run(c.bad), 0
				for ; r.Bypassed; r = run(160) {
					if bypassed < c.want-1 && r.Speech != 1 {
						t.Fatalf("speech is %v in bypass, want 1", r.Speech)
					}
					bypassed++
				}
				if want := c.want + fade; bypassed < want-1 || bypassed > want {
					t.Errorf("%d frames in bypass, want %d", bypassed, want)
				}
				if r.Speech == 1 {
					t.Error("no model result after recovery")
				}
				c.stats.Frames, c.stats.Bypassed = uint64(10+bypassed+1), uint64(bypassed)
				if s.Stats() != c.stats {
					t.Errorf("stats are %+v, want %+v", s.Stats(), c.stats)
				}
			})
		}
	}
}

// TestLate checks that a few late calls cost no more than themselves, and
// that maxLate of them in a row stop the model.
func TestLate(t *testing.T) {
	for _, preset := range []Preset{Detect, Telephone} {
		s := newTestSession(t, unityModel(), Config{SampleRate: 8000, Preset: preset})
		in := sine(8000, 8000, 200, 8000)
		run := func() Result {
			frame := in[:160]
			in = in[160:]
			return s.Process(frame)
		}
		run()
		for range 2 {
			slow(s, maxLate-1)
			for i := range maxLate - 1 {
				if r := run(); !r.Bypassed || r.Speech == 1 {
					t.Fatalf("preset %d, late call %d: %+v", preset, i, r)
				}
			}
			// Telephone needs a step to fade the model back in.
			if r := run(); r.Bypassed != (preset == Telephone) || r.Speech == 1 {
				t.Fatalf("preset %d, first call on time: %+v", preset, r)
			}
			if r := run(); r.Bypassed || r.Speech == 1 {
				t.Fatalf("preset %d, second call on time: %+v", preset, r)
			}
		}
		slow(s, maxLate)
		for range maxLate - 1 {
			run()
		}
		for i := range 2 {
			if r := run(); r != (Result{Speech: 1, Bypassed: true}) {
				t.Errorf("preset %d, call %d after too many late ones: %+v", preset, i, r)
			}
		}
		if got := s.Stats().Overruns; got != 3*maxLate-2 {
			t.Errorf("preset %d: %d overruns, want %d", preset, got, 3*maxLate-2)
		}
	}
}

func TestBudget(t *testing.T) {
	s, err := NewSession(testModel(), Config{SampleRate: 8000, Preset: Detect, Budget: 1})
	if err != nil {
		t.Fatal(err)
	}
	frame := testAudio(t)[8000:8160]
	if r := s.Process(frame); !r.Bypassed || s.Stats().Overruns != 1 {
		t.Errorf("a budget of 1 ns was met: %+v", s.Stats())
	}

	// By default a call may take half as long as its audio.
	for _, c := range []struct {
		steps int
		took  time.Duration
		want  uint64
	}{{1, 5, 0}, {1, 6, 1}, {2, 10, 0}, {2, 11, 1}} {
		s, _ := NewSession(unityModel(), Config{SampleRate: 8000, Preset: Detect})
		start, calls := time.Now(), 0
		s.now = func() time.Time {
			calls++
			if calls == 1 {
				return start
			}
			return start.Add(c.took * time.Millisecond)
		}
		// Only the time after the last step counts for a passing frame.
		s.Process(make([]int16, c.steps*80))
		if got := s.Stats().Overruns; got != c.want {
			t.Errorf("%d steps in %d ms: %d overruns, want %d", c.steps, c.took, got, c.want)
		}
	}
}

// TestPresetsAgree checks that Detect reports what Telephone does, and that
// the probability tells the reply in the second half from the street before.
func TestPresetsAgree(t *testing.T) {
	t.Parallel()
	audio := testAudio(t)
	detect := newTestSession(t, testModel(), Config{SampleRate: 8000, Preset: Detect})
	telephone := newTestSession(t, testModel(), Config{SampleRate: 8000, Preset: Telephone})
	for i := 0; i < len(audio); i += 160 {
		a := detect.Process(slices.Clone(audio[i : i+160]))
		b := telephone.Process(slices.Clone(audio[i : i+160]))
		if a != b {
			t.Fatalf("frame %d: Detect says %+v, Telephone %+v", i/160, a, b)
		}
		if i >= 4000 && i < 7840 && a.Speech > .9 {
			t.Errorf("street at sample %d has speech probability %.2f", i, a.Speech)
		}
		if i >= 8800 && i < 11200 && a.Speech < .9 {
			t.Errorf("reply at sample %d has speech probability %.2f", i, a.Speech)
		}
	}
}

func TestClose(t *testing.T) {
	in := sine(8000, 8000, 200, 8000)
	out := slices.Clone(in)
	s := newTestSession(t, unityModel(), Config{SampleRate: 8000, Preset: Telephone})
	s.Process(out[:4000])
	s.Close()
	s.Close()
	if r := s.Process(out[4000:]); r != (Result{Speech: 1, Bypassed: true}) {
		t.Errorf("after Close: %+v", r)
	}
	if !slices.Equal(out[4080:], delayed(in, 160)[4080:]) {
		t.Error("after Close the output is not the delayed input")
	}
}

func TestAllocs(t *testing.T) {
	for _, rate := range rates {
		for _, preset := range []Preset{Off, Detect, Telephone} {
			frame := sine(rate, rate/50, 300, 8000)
			for name, prepare := range map[string]func(s *Session){
				"normal":  func(*Session) {},
				"hold":    func(s *Session) { s.hold = 1 << 30 },
				"warm-up": func(s *Session) { s.warmUp = 1 << 30 },
				"length":  func(*Session) { frame = frame[:len(frame)-1] },
				"closed":  (*Session).Close,
			} {
				s := newTestSession(t, unityModel(), Config{SampleRate: rate, Preset: preset})
				prepare(s)
				if n := testing.AllocsPerRun(20, func() { s.Process(frame) }); n != 0 {
					t.Errorf("%d Hz, preset %d, %s: %v allocations", rate, preset, name, n)
				}
				frame = frame[:rate/50]
			}
		}
	}
}

// TestConcurrent runs sessions that share a model at the same time and expects
// what one alone produces.
func TestConcurrent(t *testing.T) {
	t.Parallel()
	audio := testAudio(t)
	run := func() []int16 {
		out := slices.Clone(audio)
		s := newTestSession(t, testModel(), Config{SampleRate: 8000, Preset: Telephone})
		defer s.Close()
		for i := 0; i < len(out); i += 160 {
			s.Process(out[i : i+160])
		}
		return out
	}
	want := run()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if !slices.Equal(run(), want) {
				t.Error("concurrent session differs")
			}
		})
	}
	wg.Wait()
}
