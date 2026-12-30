# voip-denoise

A Go package that tells speech from noise in telephone audio, frame by frame, and
can remove the noise. It takes 16-bit mono PCM at 8 or 16 kHz and is written in pure
Go, with nothing but the standard library.

It handles noise that is not speech: traffic, keyboards, hum. **It does not help
against a television or people talking nearby.** That is speech, and is reported as
speech.

## Use

```go
import (
	voipdenoise "github.com/rasonyang/voip-denoise"
	"github.com/rasonyang/voip-denoise/weights"
)

// One session per call; all sessions share the weights.
s, err := voipdenoise.NewSession(weights.Telephone(), voipdenoise.Config{
	SampleRate: 8000,
	Preset:     voipdenoise.Detect,
})
if err != nil {
	return err
}
defer s.Close()

for frame := range frames { // []int16, 160 samples for 20 ms
	r := s.Process(frame) // in place
	// r.Speech is the probability, 0 to 1, that frame now holds speech.
}
```

| preset | audio | `Speech` |
|---|---|---|
| `Detect`, recommended | original | from the model |
| `Telephone` | noise removed; can clip the start of a reply | from the model |
| `Off` | original | always 1 |

- **Delay.** The output is 20 ms behind the input (`voipdenoise.Delay`) with every
  preset, `Off` included, and does not change during a call. `Speech` belongs to the
  audio in the frame after the call.
- **Gate.** A gate on `Speech` that waited for 100 ms at or over 0.9 stayed shut on
  almost all noise in our samples. Half the replies took it 120 ms or longer to open,
  and 6% more than 250 ms, so keep the last 250 ms of audio and send them first when it
  opens. A low voice in loud traffic may not open it at all.
- **Faults.** If the model yields NaN or infinity, or the length of a frame is not a
  multiple of 10 ms, the original audio passes, `Bypassed` is set and `Speech` is 1. The
  model returns by itself, after 1.5 s or, for a wrong length, 0.5 s. `Stats` counts all
  of this.
- **Late frames.** A frame that takes longer than `Config.Budget` is original audio too,
  and `Bypassed`, but `Speech` is still the model's. Five late frames in a row are a
  fault. A CPU that saves power by clocking down can cause this at low load; on Linux,
  the `performance` governor should avoid it.
- **Too many calls.** The budget does not see how long a frame waited before `Process`.
  Limit the number of calls yourself, to what your machine has been measured to sustain;
  beyond that, frames fall further and further behind while most are not bypassed.
- **Weights.** Only programs that import `weights` carry them (1.5 MB). They are
  the small model of RNNoise v0.2. `LoadModel` reads the regular one, or any other in
  the format of its `dump_weights_blob`.

What was measured, and how it works, is in [DESIGN.md](DESIGN.md). To replay a
recording and see what it costs on your machine:

```sh
go build ./cmd/voipdenoise-replay
./voipdenoise-replay -preset telephone -o out.wav in.wav
```

## Licence

Apache-2.0. The model and the code ported from
[RNNoise](https://github.com/xiph/rnnoise) are under BSD-3-Clause; programs that
include them have to reproduce [NOTICE](NOTICE).
