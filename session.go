// SPDX-License-Identifier: Apache-2.0

// Package voipdenoise tells speech from noise in telephone audio, frame by
// frame, and can remove the noise.
//
// It handles noise that is not speech: traffic, keyboards, hum. Speech from a
// television or from people nearby is speech to the model and passes.
package voipdenoise

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"time"
)

// Delay is the algorithmic delay of every session, whatever its preset and
// whether or not it is in bypass: 160 samples at 8 kHz, 320 at 16 kHz.
const Delay = 20 * time.Millisecond

// Preset selects what a session does to the audio.
type Preset int

const (
	// Off returns the original audio and runs no model.
	Off Preset = iota
	// Detect returns the original audio with its speech probability.
	Detect
	// Telephone also removes noise from the audio. It can damage the start of
	// a reply, above all when other people speak in the background.
	Telephone
)

// Config describes a session.
type Config struct {
	// SampleRate is 8000 or 16000.
	SampleRate int
	Preset     Preset
	// Budget is the longest a Process call may take. What is late is bypassed;
	// after five late calls in a row the model rests for 1.5 s. Time that a
	// frame waited before the call does not count. Zero means half the
	// duration of the audio in the call.
	Budget time.Duration
}

// Result describes the samples that Process has just written.
type Result struct {
	// Speech is the speech probability, 0 to 1: the highest of the 10 ms
	// steps in the frame. It is 1 when no model result is available (preset
	// Off, or bypass), so a gate that looks only at Speech stays open. A call
	// that is merely late still has a result.
	Speech float32
	// Bypassed is true if a fault made any part of the frame original audio.
	Bypassed bool
}

// Stats counts calls to Process since the session was built.
type Stats struct {
	Frames    uint64 // all calls
	Bypassed  uint64 // calls that returned Bypassed
	Overruns  uint64 // calls over budget
	NonFinite uint64 // calls in which the model produced NaN or Inf
	BadLength uint64 // calls with an invalid length
}

const (
	// A call is late now and then on any machine. Only maxLate late calls in a
	// row are a fault.
	maxLate = 5

	// After a fault other than a bad length, the model rests for holdSteps.
	// It then runs unheard for warmUpSteps, until its state has settled.
	// A step is 10 ms.
	holdSteps   = 100
	warmUpSteps = 50
)

// Session is the state of one audio stream. Its methods must not be called
// concurrently.
type Session struct {
	preset Preset
	budget time.Duration
	hop    int       // samples in 10 ms
	window []float32 // of the model, one step long, rising
	now    func() time.Time

	// The original audio, Delay samples of it, as a ring.
	original []int16
	oldest   int

	model *denoiser // nil for Off and after Close
	in    []float32

	// The second half of the model's last block, still to be added to the
	// output. Its first len(tail)-tailLeft samples have been.
	tail     []float32
	tailLeft int

	late         int // calls over budget in a row
	hold, warmUp int // steps left
	stats        Stats
}

var tables8k, tables16k = sync.OnceValue(func() *tables { return newTables(8000) }),
	sync.OnceValue(func() *tables { return newTables(16000) })

// NewSession allocates everything the session will need. The model may be nil
// if the preset is Off.
func NewSession(m *Model, cfg Config) (*Session, error) {
	var t *tables
	switch cfg.SampleRate {
	case 8000:
		t = tables8k()
	case 16000:
		t = tables16k()
	default:
		return nil, fmt.Errorf("voipdenoise: sample rate %d is not 8000 or 16000", cfg.SampleRate)
	}
	if cfg.Preset < Off || cfg.Preset > Telephone {
		return nil, fmt.Errorf("voipdenoise: unknown preset %d", cfg.Preset)
	}
	if cfg.Budget < 0 {
		return nil, fmt.Errorf("voipdenoise: negative budget %v", cfg.Budget)
	}
	s := &Session{
		preset:   cfg.Preset,
		budget:   cfg.Budget,
		hop:      t.hop,
		window:   t.window,
		now:      time.Now,
		original: make([]int16, 2*t.hop),
	}
	if cfg.Preset != Off {
		if m == nil {
			return nil, errors.New("voipdenoise: this preset needs a model")
		}
		s.model = newDenoiser(t, m)
		s.in = make([]float32, t.hop)
		s.tail = make([]float32, t.hop)
		s.tailLeft = t.hop
	}
	return s, nil
}

// Process replaces frame with the output for it, which is Delay behind the
// input. The length should be a multiple of 10 ms; any other length is passed
// through in bypass. Process does not allocate, lock, start goroutines or do
// I/O.
func (s *Session) Process(frame []int16) Result {
	s.stats.Frames++
	if s.preset == Off {
		s.pass(frame)
		return Result{Speech: 1}
	}

	var r Result
	switch {
	case s.model == nil:
		s.pass(frame)
		r = Result{Speech: 1, Bypassed: true}
	case len(frame) == 0 || len(frame)%s.hop != 0:
		s.stats.BadLength++
		s.pass(frame)
		// The steps of the model no longer line up with its past.
		s.restart()
		r = Result{Speech: 1, Bypassed: true}
	default:
		r = s.steps(frame)
	}
	if r.Bypassed {
		s.stats.Bypassed++
	}
	return r
}

// steps processes a frame that is a whole number of steps.
func (s *Session) steps(frame []int16) (r Result) {
	budget := s.budget
	if budget == 0 {
		budget = 5 * time.Millisecond * time.Duration(len(frame)/s.hop)
	}
	start, late := s.now(), false
	for ; len(frame) > 0; frame = frame[s.hop:] {
		step := frame[:s.hop]
		if s.hold > 0 {
			s.hold--
			s.pass(step)
			r = Result{Speech: 1, Bypassed: true}
			continue
		}

		for i, v := range step {
			s.in[i] = float32(v)
		}
		speech := s.model.step(s.in, s.preset == Telephone)
		switch {
		case !s.finite(speech):
			s.stats.NonFinite++
			s.fault()
		case !late && s.now().Sub(start) > budget:
			late = true
			s.stats.Overruns++
			s.late++
			if s.late == maxLate {
				s.fault()
			}
		}
		if s.hold > 0 || s.warmUp > 0 {
			if s.hold == 0 {
				s.warmUp--
			}
			s.pass(step)
			r = Result{Speech: 1, Bypassed: true}
			continue
		}
		r.Speech = max(r.Speech, speech)
		if late {
			// The model has kept up with the audio, so the next call can use it.
			s.pass(step)
			r.Bypassed = true
		} else if s.preset == Detect {
			s.pass(step)
		} else if s.mix(step) {
			r.Bypassed = true
		}
	}
	if !late {
		s.late = 0
	}
	return r
}

// finite reports whether the last model step gave usable numbers.
func (s *Session) finite(speech float32) bool {
	sum := speech
	if s.preset == Telephone {
		for _, v := range s.model.block {
			sum += v
		}
	}
	return !math.IsNaN(float64(sum)) && !math.IsInf(float64(sum), 0)
}

// fault stops the model for a while.
func (s *Session) fault() {
	s.restart()
	s.hold = holdSteps
}

// restart clears the model and lets it warm up from the next step on.
func (s *Session) restart() {
	s.model.reset()
	s.warmUp = warmUpSteps
}

// exchange stores v as the newest original sample and returns the one that is
// now Delay old.
func (s *Session) exchange(v int16) int16 {
	old := s.original[s.oldest]
	s.original[s.oldest] = v
	s.oldest++
	if s.oldest == len(s.original) {
		s.oldest = 0
	}
	return old
}

// pass writes original audio. What is left of the model's last block fades
// out over it: the squared window and its mirror image add up to one.
func (s *Session) pass(frame []int16) {
	for i, v := range frame {
		old := s.exchange(v)
		if s.tailLeft > 0 {
			k := s.hop - s.tailLeft
			w := s.window[k]
			old = toInt16(s.tail[k] + w*w*float32(old))
			s.tailLeft--
		}
		frame[i] = old
	}
}

// mix writes the model's output for one step. If the previous step was
// original audio, that fades out under it, and mix returns true.
func (s *Session) mix(step []int16) (faded bool) {
	block, w := s.model.block, s.window
	faded = s.tailLeft == 0
	for i, v := range step {
		old := s.exchange(v)
		if faded {
			f := w[s.hop-1-i]
			s.tail[i] = f * f * float32(old)
		}
		step[i] = toInt16(s.tail[i] + block[i])
	}
	copy(s.tail, block[s.hop:])
	s.tailLeft = s.hop
	return faded
}

func toInt16(v float32) int16 {
	return int16(max(math.MinInt16, min(math.MaxInt16, math.Round(float64(v)))))
}

// Stats returns the counters of the session.
func (s *Session) Stats() Stats { return s.stats }

// Close releases the model and its state. It may be called more than once.
// Process remains safe after Close and passes the original audio through in
// bypass.
func (s *Session) Close() { s.model = nil }
