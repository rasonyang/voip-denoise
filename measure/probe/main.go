// SPDX-License-Identifier: Apache-2.0

// Command probe runs raw mono float32 little-endian files (int16 scale)
// through a denoiser at their native rate: a Telephone session of this library
// (ENGINE is "session") or github.com/VoiceBlender/rnnoise-go (ENGINE is its gain
// floor in dB, 0 for none). For each NAME.f32 it writes NAME.out (samples, delay
// not removed) and NAME.vad (one float32 per 10 ms frame).
//
// Usage: probe RATE ENGINE FILE...
package main

import (
	"encoding/binary"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	rnnoise "github.com/VoiceBlender/rnnoise-go"
	"github.com/VoiceBlender/rnnoise-go/model"
	voipdenoise "github.com/rasonyang/voip-denoise"
	"github.com/rasonyang/voip-denoise/weights"
)

func main() {
	rate, err := strconv.Atoi(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	newEngine := newSession
	if os.Args[2] != "session" {
		floor, err := strconv.ParseFloat(os.Args[2], 64)
		if err != nil {
			log.Fatal(err)
		}
		m := model.MustLoad()
		newEngine = func(rate int) (engine, error) {
			d, err := rnnoise.New(rnnoise.Options{SampleRate: rate, Model: m, GainFloorDB: floor})
			if err != nil {
				return nil, err
			}
			return func(x []float32) (float32, error) { return d.Process(x, x) }, nil
		}
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for _, f := range os.Args[3:] {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			if err := run(newEngine, rate, f); err != nil {
				log.Fatal(f, ": ", err)
			}
		})
	}
	wg.Wait()
}

// engine processes 10 ms in place and returns the speech probability.
type engine func([]float32) (float32, error)

func newSession(rate int) (engine, error) {
	s, err := voipdenoise.NewSession(weights.Telephone(), voipdenoise.Config{
		SampleRate: rate, Preset: voipdenoise.Telephone, Budget: time.Hour,
	})
	if err != nil {
		return nil, err
	}
	pcm := make([]int16, rate/100)
	return func(x []float32) (float32, error) {
		for i, v := range x {
			pcm[i] = int16(max(math.MinInt16, min(math.MaxInt16, math.Round(float64(v)))))
		}
		r := s.Process(pcm)
		for i, v := range pcm {
			x[i] = float32(v)
		}
		return r.Speech, nil
	}, nil
}

func run(newEngine func(rate int) (engine, error), rate int, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	x := make([]float32, len(raw)/4)
	if _, err := binary.Decode(raw, binary.LittleEndian, x); err != nil {
		return err
	}
	process, err := newEngine(rate)
	if err != nil {
		return err
	}
	var vad []float32
	n := rate / 100
	for i := 0; i+n <= len(x); i += n {
		p, err := process(x[i : i+n])
		if err != nil {
			return err
		}
		vad = append(vad, p)
	}
	base := strings.TrimSuffix(path, ".f32")
	for ext, v := range map[string][]float32{".out": x, ".vad": vad} {
		b, _ := binary.Append(nil, binary.LittleEndian, v)
		if err := os.WriteFile(base+ext, b, 0o644); err != nil {
			return err
		}
	}
	return nil
}
