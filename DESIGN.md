# Design

What this library is for, what was measured before and after it was built, and how it
works. How to use it is in [README.md](README.md).

## Summary

- **Scope.** Noise that is not speech: traffic, keyboards, hum. A television or people
  nearby are out of scope: the model keeps their speech and is confident that it is
  speech.
- **Model.** RNNoise with the weights of v0.2, run at the native 8 or 16 kHz.
- **Recommended preset: `Detect`**, the original audio with its speech probability.
  `Telephone`, which returns denoised audio, clips the start of one reply in four over
  noise.
- **Delay.** 20 ms, always.

## 1. Measurements

Method, definitions and licences: [measure/README.md](measure/README.md). All 261
samples per chain: [samples.csv](measure/results/samples.csv). Complete tables:
[summary.md](measure/results/summary.md). Figures below are for 8 kHz A-law unless
stated otherwise.

"This library" is a `Telephone` session. "v0.1" is RNNoise with the model of release
v0.1.1, for comparison.

### Noise alone

Level in dBFS; probability is the median and the longest run at or over 0.9.

| bed | before | this library | v0.1 | probability, this library | probability, v0.1 |
|---|---|---|---|---|---|
| quiet room | -67.6 | -95.3 | -75.5 | 0.53, 0 ms | 0.00, 0 ms |
| street, far | -45.1 | -75.8 | -68.9 | 0.32, 80 ms | 0.19, 0 ms |
| street, loud | -33.1 | -65.8 | -68.3 | 0.48, 170 ms | 0.25, 40 ms |
| keyboard, far | -56.3 | -74.2 | -59.8 | 0.03, 0 ms | 0.01, 0 ms |
| keyboard, loud | -44.6 | -73.6 | -49.6 | 0.01, 10 ms | 0.01, 0 ms |

The probability hovers around 0.5 in a quiet room, so a threshold near 0.5 is useless.

### Replies

112 replies over street and keyboard, 28 in the quiet room: "好的", "不需要" and full
sentences, at normal and low level. Clipped means that at least 40 ms of the first
200 ms lost more than 10 dB. The gate leaves the original audio alone and opens after
100 ms at or over 0.9.

| | original | this library | v0.1 |
|---|---|---|---|
| clipped, noise | 0 | 28 | 30 |
| clipped, quiet room | 0 | 2 | 0 |
| words recognised, noise | 82 | 74 | 76 |
| words recognised, quiet room | 26 | 25 | 28 |
| false turns before the reply: energy VAD, noise | 42 | 0 | 4 |
| false turns before the reply: Silero VAD, noise | 1 | 1 | 0 |
| gate opens before the reply, noise | | 0 | 5 |
| gate opens on the reply, noise | | 110 | 98 |
| gate opens on the reply, quiet room | | 28 | 28 |

- **Why `Detect`.** Denoised audio did not help the recogniser, and it clips replies.
  The probability gives the same protection from noise without touching the audio.
- **How late the gate opens.** After the first active frame of the reply: 120 ms in the
  median over noise. Within 250 ms it has opened on 133 of the 140 replies. The other
  seven are all low replies over the street; two of them never open it.
- **Limits of the gate.** On the loud street bed alone (28 s) it opened by mistake once,
  after a 170 ms run; at 16 kHz the longest run there is 370 ms.
- **Which VAD follows matters.** A neural VAD ignores traffic and keyboards without
  help. An energy VAD benefits greatly. Silero v4 and a threshold of -45 dBFS stood in
  for the real engine, which was not available.
- Mu-law gives the same picture. At 16 kHz the gate opens on 109 of the 112 replies
  over noise, and 37 instead of 28 are clipped.

### Speech in the background

Out of scope, and this is why. Over a television or two talkers, `Telephone` clips 81 of
112 replies; the network settles on the far voice and treats the near one as noise. The
gate opens before 74 of the 112 replies. The C reference at 48 kHz does the same, so
this is the model and not the port.

### Limits

- Beds and replies are mixed, not recorded together.
- The short replies are synthetic voices; only two full sentences are human.
- A mobile phone's own noise suppression and codec come before G.711 in a real call
  and are not modelled.
- One 30 s recording per bed, 14 replies per condition: good for differences this
  large, not for a few percent.

## 2. Weights

| option | on noise | cost | licence |
|---|---|---|---|
| **v0.2** | gate: 0 false, 110 of 112 replies | 3.5 MB | CC0 or BSD-3-Clause, stated by a maintainer on 2026-12-19 in xiph/rnnoise#284 |
| v0.2, small variant | gate: 1 false, 110 of 112 replies (C reference at 48 kHz) | section 5 | as above |
| v0.1.1 | gate: 5 false, 98 of 112 replies | 88 KB, 10 ms delay | BSD-3-Clause |
| GTCRN | 58 of 112 replies clipped; no speech probability | 16 kHz only | MIT |

The v0.1.1 weights would have been the choice for speech in the background, where they
clip 13 replies instead of 81. With that out of scope, v0.2 is better where it counts,
the gate, at the price of 10 ms more delay and a larger model.

`LoadModel` reads both variants of v0.2 as RNNoise writes them. `weights` embeds the
regular one without the arrays that the kernel does not use
([strip.go](weights/strip.go)).

RNNoise was trained at 48 kHz. It works at 8 and 16 kHz because a 10 ms hop and a 20 ms
window put the bins 50 Hz apart at any rate, so the bands of the model keep their
frequencies. The bands above half the sample rate are empty.

## 3. Kernel

The kernel is a port of RNNoise 70f1d256 in pure Go, without assembly. It is checked
against two other implementations on two seconds of audio (`TestReference`):

| reference | difference in the audio | largest difference in the probability |
|---|---|---|
| rnnoise-go v0.4.0 at 8 kHz | -67.8 dB | 0.0065 |
| C code without vector instructions, 48 kHz | -54.8 dB | 0.029 |

The two references differ from each other by at least as much as the second row. Over the whole
measurement set at 8 kHz A-law the library and rnnoise-go clip the same number of
replies, and the gate opens on equally many. At 16 kHz with identical input the audio
differs by -52.7 dB and the probability by 0.001 on average, 0.11 at most.

Nearly all of the time goes into the int8 matrix products. One 64-bit multiplication
handles two rows at once (`quantized.mul`).

### Data flow

H is 10 ms, 80 samples at 8 kHz. A 160-sample frame is two steps, so framing adds no
delay of its own.

```
frame ─┬─> last 2H original samples ─────────────────> original, 2H late ──┐
       └─> high-pass ─> window over the last 2H ─> FFT ─┬─> features ─> RNN  ├─> frame
                                                        └─> one step ─> x gains ─> inverse FFT
                                                                         ─> window ─> overlap-add
```

The gains found in a step are applied to the spectrum of the step before, so that the
network has seen 10 ms of what follows. Overlap-add takes another step. **The algorithmic
delay is therefore exactly 2H: 20 ms, 160 samples at 8 kHz, 320 at 16 kHz.** The
probability returned with a step describes the audio returned with it. The first 2H
samples of a session are silence.

The original path delays the input by the same 2H samples and always runs. Bypass only
changes which path is read, so no sample is added, dropped or moved. `Off` has the same
delay, so that a caller can switch presets between calls without a change in timing.

### Bypass and recovery

The model's window satisfies w²(i) + w²(i+H) = 1. An original step can therefore take
the place of a model block in the overlap-add, which gives a 10 ms crossfade without
extra delay:

- entering: out(i) = tail of the last good block(i) + w²(i) · original(i)
- leaving: out(i) = first half of the new block(i) + w²(i+H) · original(i)
- between two original steps the output is the original, bit for bit.

| state | what runs | ends |
|---|---|---|
| normal | model | on a fault |
| hold | original path only | after 1 s |
| warm-up | model, output discarded, original returned | after 500 ms, with the crossfade |

- **Over budget.** The time since the start of the call is checked after every 10 ms
  step. The late step itself is returned as original audio, then hold. Hold keeps an
  overloaded machine from being loaded further.
- **NaN or Inf.** The output is checked before it is written. The state of the model is
  reset, then hold.
- **Invalid length.** The samples go through the original path, the steps restart at the
  next frame and warm-up begins at once.

500 ms comes from a measurement: after a reset the output needs about that long to be on
average within 2 dB of a model that never stopped
([restart.md](measure/results/restart.md)). The probability is then 0.11 off on average,
which does not improve with more time. The 1 s hold is a choice, not a measurement.

The tests prove that the delay is exact in every state, that bypass is bit-identical to
the delayed input, that transitions do not click, that random faults never move a
sample, and that no state allocates.

## 4. Interface

`go doc` has the details. Decisions that are not obvious from it:

- `Process` works in place, so input and output cannot differ in length.
- `Speech` is 1 when there is no model result, so a gate that looks only at `Speech`
  fails open.
- `Detect` exists besides `Telephone` because the measurement shows a difference: 0
  clipped replies instead of 30 of 140.
- The weights are a package of their own, so that programs that load a file do not carry
  them.

## 5. Benchmark

`cmd/voipdenoise-replay` replays a WAV file and reports on it. It runs on one thread.

| figure | how it is measured |
|---|---|
| allocations | difference of `runtime.MemStats.Mallocs` around the timed calls; has to be 0 |
| P50, P99, max per frame | monotonic clock around each 20 ms `Process` call; 5,000 calls on the looped file after one second to warm up; five runs, whose P50 should lie within 5% |
| concurrent calls on one core | N sessions, all with a frame due at once, processed in turn; the largest N whose 99th percentile of 300 rounds is at most 20 ms |
| SHA-256 of the output | budget of one hour, so that timing cannot change the audio |

The number of calls leaves no room for anything else on that core. It is an upper bound,
not a capacity. On Linux, run the tool under `taskset -c`. macOS cannot pin a thread, so
figures from there are for development only.

### Record

Apple M3 Max, darwin/arm64, Go 1.27.5, commit 6dc21de, input
`testdata/street_reply_8k.wav`, preset `Detect`. The small variant is
`weights_blob.bin` of upstream's little model, SHA-256 `3f67a34f...`.

```sh
./voipdenoise-replay testdata/street_reply_8k.wav
./voipdenoise-replay -model little.bin testdata/street_reply_8k.wav
```

| per 20 ms frame | v0.2 | v0.2, small variant |
|---|---|---|
| median P50, spread over five runs | 1.245 ms, 0.3% | 0.512 ms, 0.1% |
| highest P99 | 1.389 ms | 0.576 ms |
| highest maximum | 4.105 ms | 0.633 ms |
| allocations, bypassed frames | 0, 0 | 0, 0 |
| concurrent calls on one core | 14 | 36 |

There is no figure from a Linux server yet.
