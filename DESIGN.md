# Design: step one

Status: for the owner's decision. No denoising kernel exists yet.

## Summary

1. RNNoise helps with street traffic and, mostly through its speech probability,
   with keyboard clicks. It does not help with a television or with people talking
   nearby: it keeps their speech and is confident that it is speech.
2. The current RNNoise weights also damage real replies. With speech in the
   background they removed part of the first syllable in 81 of 112 replies. The
   older v0.1.1 weights did so in 13 of 112.
3. The speech probability is worth more than the denoised audio. Denoised audio
   never helped the recogniser on speech beds, and it made a neural server VAD
   start more false turns on them (69 of 112 lead-ins instead of 18).
4. If the kernel is built: the v0.1.1 weights, run at the native rate, 10 ms
   delay. Before that, find out how many of the real false turns come from noise
   that is not speech. Only those can be fixed this way.

## 1. Does it help?

Method, definitions and licences: [measure/README.md](measure/README.md). All 261
samples per chain: [samples.csv](measure/results/samples.csv). Complete tables:
[summary.md](measure/results/summary.md). Figures below are for 8 kHz A-law;
mu-law and 16 kHz agree except where noted.

"v0.2" is the current RNNoise model, "v0.1" the model of release v0.1.1. Both ran
at 8 kHz without resampling.

### Beds alone

Level in dBFS; probability is the median and the longest run at or over 0.9.

| bed | before | after v0.2 | after v0.1 | probability v0.2 | probability v0.1 |
|---|---|---|---|---|---|
| quiet room | -67.6 | -96.2 | -75.5 | 0.53, 0 ms | 0.00, 0 ms |
| television, far | -51.0 | -59.1 | -52.6 | 0.60, 1490 ms | 0.89, 890 ms |
| television, loud | -39.1 | -46.7 | -40.3 | 0.71, 2510 ms | 0.86, 860 ms |
| two talkers, far | -50.2 | -54.5 | -51.4 | 0.95, 1580 ms | 0.96, 1310 ms |
| two talkers, loud | -38.3 | -43.8 | -39.5 | 0.92, 1570 ms | 0.95, 740 ms |
| street, far | -45.1 | -75.8 | -68.9 | 0.32, 80 ms | 0.19, 0 ms |
| street, loud | -33.1 | -65.9 | -68.3 | 0.48, 170 ms | 0.25, 40 ms |
| keyboard, far | -56.3 | -74.2 | -59.8 | 0.03, 0 ms | 0.01, 0 ms |
| keyboard, loud | -44.6 | -73.3 | -49.6 | 0.01, 10 ms | 0.01, 0 ms |

The v0.2 probability hovers around 0.5 in a quiet room, so a threshold near 0.5 is
useless with it.

### Replies over beds

112 replies per cell: "好的", "不需要" and full sentences, at normal and low level,
over far and loud beds. Clipped means that at least 40 ms of the first 200 ms lost
more than 10 dB.

| | original | v0.2 | v0.2, attenuation limited to 12 dB | v0.1 | GTCRN |
|---|---|---|---|---|---|
| clipped, speech beds | 0 | 81 | 76 | 13 | 47 |
| clipped, street and keyboard | 0 | 28 | 24 | 30 | 58 |
| words recognised, speech beds | 75 | 39 | 70 | 69 | 57 |
| words recognised, street and keyboard | 82 | 74 | 81 | 76 | 66 |

- This is not a defect of one implementation. The C reference at 48 kHz clips 80
  of 112 on speech beds where the Go port at 8 kHz clips 81.
- With v0.2 the network settles on the far voice and then treats the much louder
  near voice as noise, often for 300 ms. "好的" can vanish entirely.
- With v0.1, 12 of the 13 clipped replies on speech beds are "好的", whose soft
  "h" is taken for noise. The vowel survives.
- A low reply in traffic is lost by every model: v0.1 clips 8 of 14 over the far
  street bed and 13 of 14 over the loud one.

### Effect on a server VAD

The real engine was not available, so two stand-ins were used: an energy threshold
(-45 dBFS for 100 ms) and Silero VAD v4. Cells count the 2 s lead-ins, out of 112,
in which a false turn started before the reply.

| | original | v0.2 | v0.1 |
|---|---|---|---|
| energy, speech beds | 71 | 49 | 70 |
| energy, street and keyboard | 42 | 0 | 4 |
| Silero, speech beds | 18 | 49 | 69 |
| Silero, street and keyboard | 1 | 0 | 0 |

A neural VAD ignores traffic and keyboards without help. An energy VAD benefits
greatly. Which of the two the engine resembles decides what this library is worth.

### Gating on the probability

A caller that leaves the original audio alone and opens a gate after 100 ms at or
over 0.9 would see this with v0.1:

- quiet room, street, keyboard: the gate stays shut on every bed alone and in 107
  of the 112 noise lead-ins. The five others are all over the far keyboard bed. At
  16 kHz that bed also opens the gate when alone, with a 410 ms run.
- television and talkers: it opens on every bed alone and in 109 of 112 lead-ins.
- replies: it opens for all 14 in every condition but low replies in traffic
  (11 of 14 far, 3 of 14 loud).

The gate needs 100 ms to open, so the caller has to hold that much audio back or
send it late, or the gate itself clips the reply.

### Verdict

| noise | helps? |
|---|---|
| street traffic | Yes, in level (24 to 35 dB) and probability. A low reply in loud traffic is lost with it. |
| keyboard clicks | Mostly, through the probability, with the exceptions above. v0.1 lowers the clicks by only 3 to 5 dB, v0.2 by 18 to 29 dB. |
| television speech | No. 1 to 2 dB with v0.1, 8 dB with v0.2 at the price of the reply. The probability says speech. |
| two people talking nearby | No, for the same reasons: 1 dB with v0.1, 4 to 6 dB with v0.2. |

What separates far speech from the caller is level, 12 to 24 dB for a normal reply
here. A caller could gate on level and probability together. That margin is an
assumption of these samples, not something they show, and it is gone for a low reply
over a loud bed.

### Limits

- Beds and replies are mixed, not recorded together, and the room is simulated.
- The short replies are synthetic voices; only two full sentences are human.
- A mobile phone's own noise suppression and codec come before G.711 in a real call
  and are not modelled.
- One 30 s recording per bed, 14 replies per condition: good for differences this
  large, not for a few percent.

## 2. Weights

| option | evidence | cost | licence |
|---|---|---|---|
| **v0.1.1 weights at the native rate** | 13 of 112 clipped on speech beds; within 3 samples of the 48 kHz path on both bed groups | port of a small C kernel; 87,503 int8 weights, about 88 KB; C scalar 98 µs per 10 ms | BSD-3-Clause, in the source tree under `COPYING` |
| v0.2 weights at the native rate | 81 of 112 clipped; probability near 0.5 in silence | larger kernel; 3.5 MB; Go port with NEON 147 µs per 10 ms | CC0 or BSD-3-Clause, stated by a maintainer on 2026-12-19 in xiph/rnnoise#284 |
| either, resampled to 48 kHz and back | no better than native | full 48 kHz work plus two resamplers and their delay | as above |
| GTCRN | 47 of 112 clipped on speech beds, 58 on noise; no speech probability | 16 kHz only, 32 ms window; needs a second model for the probability | MIT |
| retrain | the only route that could reject far speech, by labelling it as noise | training data, GPU time and a new evaluation; not costed here | the speech sets are mostly CC BY-SA 4.0; the origin of two noise and room files is an open question upstream (xiph/rnnoise#287) |

Timings: Apple M3 Max, one thread, 580 s of the street bed through
`probe_v01_8000` and `probe_v02`, best of five, process start subtracted. They are
measurement records, not capacity claims.

**Recommendation: the v0.1.1 weights at the native rate.** Why this works at 8 kHz:
with a 10 ms hop and a 20 ms window the bins are 50 Hz apart at any rate, so the
model's bands keep their frequencies. Bands above 4 kHz are empty, and v0.1.1 was
trained with a random low-pass whose cutoff starts at 3 kHz
(`src/denoise.c`, `lowpass`). The same weights serve 8 and 16 kHz.

### Licence of VoiceBlender/rnnoise-go

Read at v0.4.0 (`f374c45`). `LICENSE` is the BSD-3-Clause text of upstream RNNoise,
preceded by a title and an SPDX line, which is probably why GitHub does not
recognise it. `NOTICE` credits the upstream authors. It is compatible with
Apache-2.0 if the notice is kept. The measurement module depends on it. The library
should not: it needs `golang.org/x/sys`, contains assembly and carries only the v0.2
weights.

The kernel would be ported from RNNoise v0.1.1 in C. The BSD-3-Clause text and
copyright lines then go into a `NOTICE` file and the ported files.

## 3. Interface

```go
// Package voipdenoise removes noise from telephone audio frame by frame and
// reports how likely each frame is to contain speech.
package voipdenoise

// Delay is the algorithmic delay of every session, whatever its preset and
// whether or not it is in bypass: 80 samples at 8 kHz, 160 at 16 kHz.
const Delay = 10 * time.Millisecond

// Preset selects what a session does to the audio.
type Preset int

const (
	// Off returns the original audio and runs no model.
	Off Preset = iota
	// Telephone denoises narrowband telephone speech.
	Telephone
	// Detect returns the original audio with the speech probability that
	// Telephone would report.
	Detect
)

// Config describes a session.
type Config struct {
	// SampleRate is 8000 or 16000.
	SampleRate int
	Preset     Preset
	// Budget is the longest a Process call may take before the session goes
	// into bypass. Zero means half the duration of the audio in the call.
	Budget time.Duration
}

// Model holds the weights. It is read-only and may be shared by any number of
// concurrent sessions.
type Model struct{ /* unexported */ }

// LoadModel reads a model and checks its version and dimensions.
func LoadModel(r io.Reader) (*Model, error)

// Session is the state of one audio stream. Its methods must not be called
// concurrently.
type Session struct{ /* unexported */ }

// NewSession allocates everything the session will need. The model may be nil
// if the preset is Off.
func NewSession(m *Model, cfg Config) (*Session, error)

// Process replaces frame with the output for it, which is Delay behind the
// input. The length should be a multiple of 10 ms; any other length is passed
// through in bypass. Process does not allocate, lock, start goroutines or do
// I/O.
func (s *Session) Process(frame []int16) Result

// Stats returns the counters of the session.
func (s *Session) Stats() Stats

// Close releases the model and its state. It may be called more than once.
// Process remains safe after Close and passes the original audio through in
// bypass.
func (s *Session) Close()

// Result describes the samples that Process has just written.
type Result struct {
	// Speech is the speech probability, 0 to 1: the highest of the 10 ms
	// steps in the frame. It is 1 when no model result is available (preset
	// Off, or bypass), so a gate that looks only at Speech stays open.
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
```

```go
// Package weights embeds the default model. Only programs that import it carry
// the weights.
package weights

// Telephone returns the shared default model.
func Telephone() *voipdenoise.Model
```

`Process` works in place, so input and output cannot differ in length. A caller
that needs the original keeps a copy or uses `Detect`.

`Detect` is a third preset, which the brief allows only if a measurement shows a
difference. It does: 0 clipped replies instead of 43 of 224, and 18 false Silero turns on
speech beds instead of 69.

### Data flow

H is 10 ms, 80 samples at 8 kHz. A 160-sample frame is two hops, so framing adds no
delay of its own.

```
frame ──┬─> last H original samples ───────────────> original hop, H late ──┐
        └─> high-pass ─> window over the last 2H ─> FFT ─> features ─> RNN   ├─> overlap-add ─> frame
                                    └─> x band gains ─> inverse FFT ─> window ┘
```

For each hop the model turns the last 2H samples into a windowed block. The output
is the first half of this block plus the second half of the previous one, which is
the audio of the previous hop. **The algorithmic delay is therefore exactly H:
10 ms, 80 samples at 8 kHz, 160 at 16 kHz.** The probability returned with a hop
describes that same delayed hop. The first H samples of a session are silence.

The original path delays the input by the same H samples and always runs. Bypass
only changes which path is read, so no sample is added, dropped or moved.

### Bypass and recovery

The model's window satisfies w²(i) + w²(i+H) = 1. An original hop can therefore take
the place of a model block in the overlap-add, which gives a 10 ms crossfade without
extra delay:

- entering: out(i) = tail of the last good block(i) + w²(i) · original(i)
- leaving: out(i) = first half of the new block(i) + w²(i+H) · original(i)
- between two original hops the output is the original, bit for bit.

| state | what runs | ends |
|---|---|---|
| normal | model | on a fault |
| hold | original path only | after 1 s |
| warm-up | model, output discarded, original returned | after 500 ms, with the crossfade |

- **Over budget.** Time is measured around the whole call. The late frame itself is
  returned as original audio, then hold. Hold keeps an overloaded machine from being
  loaded further.
- **NaN or Inf.** The output is checked before it is written. The model state is
  reset, then hold.
- **Invalid length.** The samples go through the original path, the hop grid restarts
  at the next frame and warm-up begins at once.

500 ms comes from a measurement: after a reset the model needs about that long until
its output is on average within 2.3 dB of one that never stopped, and its probability
within 0.09 ([restart.md](measure/results/restart.md)). It is not fully converged
then; the 95th percentile is still 10 dB. The 1 s hold is a choice, not a measurement.

Tests that have to prove this: an impulse comes out exactly H samples late in every
state and at both rates; a sine through each transition has no sample step larger
than the sine and the crossfade explain; random fault sequences keep the number and
position of samples; bypass is bit-identical to the delayed input; 0 allocs/op in
every state; concurrent sessions on one model under `-race`.

## 4. Benchmark tool

`cmd/voipdenoise-replay` replays a WAV file (16-bit mono, 8 or 16 kHz) and writes the
processed WAV on request.

| figure | how it is measured | accepted when |
|---|---|---|
| allocs/op | difference of `runtime.MemStats.Mallocs` around the timed calls, divided by the calls, with `GOMAXPROCS(1)` | exactly 0 |
| P50, P99, max per frame | monotonic clock around each 20 ms `Process` call; file looped to 100,000 calls after 1,000 untimed ones; times kept in a preallocated slice; nearest rank | P99 below the default budget of 10 ms |
| concurrent calls on one core | N sessions, all with a frame due at once, processed in turn for 3,000 rounds; the largest N, found by bisection, whose P99 round takes at most 20 ms | recorded; the owner sets the target |
| bypassed frames | `Stats` | 0 |
| SHA-256 of the output | budget set to one hour so that timing cannot change the audio | equal between runs on the same architecture |

For a rerun to give the same figures:

- The input is a file committed to the repository. The report gives its SHA-256.
- The report also gives the CPU, OS, Go version, commit, weights hash and the exact
  command.
- Timing is repeated five times. The report gives the median and the spread. A run
  counts only if the P50 values lie within 5% of each other.
- On Linux the tool runs under `taskset -c`. macOS cannot pin a thread, so figures
  from there are for development only.

The number of calls is measured with back-to-back rounds, so it leaves no room for
anything else on that core. It is an upper bound, not a capacity.

## 5. Decisions for the owner

1. **Build the kernel or not?** Recommended first: classify a sample of real false
   turns, outside this repository, as speech or not speech, and find out whether the
   engine ignores traffic noise by itself. If most are television or people nearby,
   do not build it.
2. **Weights:** v0.1.1, as recommended in section 2.
3. **`Detect` as a third preset**, and as the default advice to callers.
4. **`Off` with the same 10 ms delay** as the other presets. This keeps one fixed
   delay for every session. The alternative is `Off` without delay.
