// SPDX-License-Identifier: Apache-2.0

// Command voipdenoise-replay runs a WAV file (mono, 16-bit, 8 or 16 kHz)
// through a session in 20 ms frames and measures what that costs.
//
// Usage: voipdenoise-replay [flags] input.wav
package main

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	voipdenoise "github.com/rasonyang/voip-denoise"
	"github.com/rasonyang/voip-denoise/weights"
)

const frameTime = 20 * time.Millisecond

type options struct {
	input, output, model, preset string
	runs, calls, rounds          int
}

func main() {
	log.SetFlags(0)
	var o options
	flag.StringVar(&o.output, "o", "", "write the processed audio to this WAV file")
	flag.StringVar(&o.model, "model", "", "read weights from this file instead of the embedded ones")
	flag.StringVar(&o.preset, "preset", "detect", "off, detect or telephone")
	flag.IntVar(&o.runs, "runs", 5, "timing runs")
	flag.IntVar(&o.calls, "calls", 5000, "frames per timing run")
	flag.IntVar(&o.rounds, "rounds", 300, "rounds per number of concurrent calls; 0 skips the search")
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	o.input = flag.Arg(0)
	if err := replay(os.Stdout, o); err != nil {
		log.Fatal("voipdenoise-replay: ", err)
	}
}

func replay(w io.Writer, o options) error {
	presets := map[string]voipdenoise.Preset{
		"off": voipdenoise.Off, "detect": voipdenoise.Detect, "telephone": voipdenoise.Telephone,
	}
	preset, ok := presets[o.preset]
	if !ok {
		return fmt.Errorf("unknown preset %q", o.preset)
	}
	if o.runs < 1 || o.calls < 1 || o.rounds < 0 {
		return fmt.Errorf("need at least one run of one call")
	}
	file, err := os.ReadFile(o.input)
	if err != nil {
		return err
	}
	audio, rate, err := decodeWAV(file)
	if err != nil {
		return err
	}
	m, modelName := weights.Telephone(), "embedded"
	if o.model != "" {
		modelName = o.model
		f, err := os.Open(o.model)
		if err != nil {
			return err
		}
		m, err = voipdenoise.LoadModel(f)
		f.Close()
		if err != nil {
			return err
		}
	}
	b := bench{model: m, cfg: voipdenoise.Config{SampleRate: rate, Preset: preset}, size: rate / 50}
	b.audio = audio[:len(audio)/b.size*b.size]
	if len(b.audio) == 0 {
		return fmt.Errorf("%s is shorter than one frame", o.input)
	}
	runtime.GOMAXPROCS(1)

	fmt.Fprintf(w, "command       %s\n", strings.Join(os.Args, " "))
	fmt.Fprintf(w, "machine       %s, %s/%s, %s\n", cpuName(), runtime.GOOS, runtime.GOARCH, runtime.Version())
	fmt.Fprintf(w, "commit        %s\n", commit())
	fmt.Fprintf(w, "input         %s, %d Hz, sha256 %x\n", o.input, rate, sha256.Sum256(file))
	fmt.Fprintf(w, "model         %s, preset %s\n", modelName, o.preset)

	out, speech, err := b.process()
	if err != nil {
		return err
	}
	encoded := encodeWAV(out, rate)
	fmt.Fprintf(w, "output        sha256 %x\n", sha256.Sum256(encoded))
	fmt.Fprintf(w, "speech        %.0f%% of frames at or over 0.9\n", 100*speech)
	if o.output != "" {
		if err := os.WriteFile(o.output, encoded, 0o644); err != nil {
			return err
		}
	}

	var medians []time.Duration
	for run := range o.runs {
		r, err := b.time(o.calls)
		if err != nil {
			return err
		}
		medians = append(medians, r.p50)
		fmt.Fprintf(w, "run %d         P50 %v, P99 %v, max %v per 20 ms frame; %d allocations, %d bypassed in %d calls\n",
			run+1, r.p50, r.p99, r.max, r.allocs, r.bypassed, o.calls)
	}
	slices.Sort(medians)
	spread := 100 * float64(medians[len(medians)-1]-medians[0]) / float64(medians[0])
	fmt.Fprintf(w, "median P50    %v, spread %.1f%%\n", medians[len(medians)/2], spread)

	if o.rounds > 0 && preset != voipdenoise.Off { // Off runs no model
		n, err := b.concurrent(o.rounds)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "concurrent    %d calls on one core with P99 of a round within 20 ms, nothing else running\n", n)
	}
	return nil
}

// bench measures one configuration on one recording.
type bench struct {
	model *voipdenoise.Model
	cfg   voipdenoise.Config
	audio []int16
	size  int // samples per frame
}

// process returns the output for the recording and the share of frames that are
// very likely speech. Timing cannot influence it.
func (b *bench) process() (out []int16, speech float64, err error) {
	cfg := b.cfg
	cfg.Budget = time.Hour
	s, err := voipdenoise.NewSession(b.model, cfg)
	if err != nil {
		return nil, 0, err
	}
	defer s.Close()
	out = slices.Clone(b.audio)
	for i := 0; i < len(out); i += b.size {
		if s.Process(out[i:i+b.size]).Speech >= .9 {
			speech++
		}
	}
	return out, speech * float64(b.size) / float64(len(out)), nil
}

type timing struct {
	p50, p99, max    time.Duration
	allocs, bypassed uint64
}

// time replays the recording in a loop until it has timed the given number of
// calls, after one second of audio to warm up.
func (b *bench) time(calls int) (timing, error) {
	const warmUp = 50
	s, err := voipdenoise.NewSession(b.model, b.cfg)
	if err != nil {
		return timing{}, err
	}
	defer s.Close()
	frame := make([]int16, b.size)
	took := make([]time.Duration, calls)
	at := 0
	next := func() time.Duration {
		copy(frame, b.audio[at:])
		at = (at + b.size) % len(b.audio)
		start := time.Now()
		s.Process(frame)
		return time.Since(start)
	}
	for range warmUp {
		next()
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for i := range took {
		took[i] = next()
	}
	runtime.ReadMemStats(&after)
	slices.Sort(took)
	return timing{
		p50:      percentile(took, 50),
		p99:      percentile(took, 99),
		max:      took[calls-1],
		allocs:   after.Mallocs - before.Mallocs,
		bypassed: s.Stats().Bypassed,
	}, nil
}

// percentile returns the nearest-rank percentile of sorted values.
func percentile(sorted []time.Duration, p int) time.Duration {
	return sorted[(len(sorted)*p+99)/100-1]
}

// concurrent finds the largest number of sessions of which all frames of a
// round, due at the same time, are done within 20 ms in 99 of 100 rounds.
func (b *bench) concurrent(rounds int) (int, error) {
	low, high := 0, 1
	for {
		ok, err := b.sustains(high, rounds)
		if err != nil {
			return 0, err
		}
		if !ok {
			break
		}
		low, high = high, 2*high
	}
	for high-low > 1 {
		n := (low + high) / 2
		ok, err := b.sustains(n, rounds)
		if err != nil {
			return 0, err
		}
		if ok {
			low = n
		} else {
			high = n
		}
	}
	return low, nil
}

func (b *bench) sustains(n, rounds int) (bool, error) {
	cfg := b.cfg
	cfg.Budget = time.Hour // a bypassed frame would be cheap
	sessions := make([]*voipdenoise.Session, n)
	for i := range sessions {
		s, err := voipdenoise.NewSession(b.model, cfg)
		if err != nil {
			return false, err
		}
		defer s.Close()
		sessions[i] = s
	}
	frame := make([]int16, b.size)
	took := make([]time.Duration, rounds)
	for r := range took {
		start := time.Now()
		for i, s := range sessions {
			// Every call is at a different place in the recording.
			copy(frame, b.audio[(r+7*i)*b.size%len(b.audio):])
			s.Process(frame)
		}
		took[r] = time.Since(start)
	}
	slices.Sort(took)
	return percentile(took, 99) <= frameTime, nil
}

func cpuName() string {
	if runtime.GOOS == "darwin" {
		if out, err := exec.Command("sysctl", "-n", "machdep.cpu.brand_string").Output(); err == nil {
			return strings.TrimSpace(string(out))
		}
	}
	if info, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		for line := range strings.Lines(string(info)) {
			if key, value, _ := strings.Cut(line, ":"); strings.TrimSpace(key) == "model name" {
				return strings.TrimSpace(value)
			}
		}
	}
	return "unknown CPU"
}

func commit() string {
	revision, dirty := "unknown, build with go build", ""
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			switch {
			case s.Key == "vcs.revision":
				revision = s.Value
			case s.Key == "vcs.modified" && s.Value == "true":
				dirty = ", modified"
			}
		}
	}
	return revision + dirty
}
