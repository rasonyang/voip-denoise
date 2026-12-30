// SPDX-License-Identifier: Apache-2.0

// Command probe runs raw mono float32 little-endian files (int16 scale)
// through github.com/VoiceBlender/rnnoise-go at their native rate. For each
// NAME.f32 it writes NAME.out (samples, delay not removed) and NAME.vad (one
// float32 per 10 ms frame).
//
// Usage: probe RATE GAIN_FLOOR_DB FILE...
package main

import (
	"encoding/binary"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"

	rnnoise "github.com/VoiceBlender/rnnoise-go"
	"github.com/VoiceBlender/rnnoise-go/model"
)

func main() {
	rate, err := strconv.Atoi(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	floor, err := strconv.ParseFloat(os.Args[2], 64)
	if err != nil {
		log.Fatal(err)
	}
	m := model.MustLoad()
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for _, f := range os.Args[3:] {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			if err := run(m, rate, floor, f); err != nil {
				log.Fatal(f, ": ", err)
			}
		})
	}
	wg.Wait()
}

func run(m *rnnoise.Model, rate int, floor float64, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	x := make([]float32, len(raw)/4)
	if _, err := binary.Decode(raw, binary.LittleEndian, x); err != nil {
		return err
	}
	d, err := rnnoise.New(rnnoise.Options{SampleRate: rate, Model: m, GainFloorDB: floor})
	if err != nil {
		return err
	}
	var vad []float32
	n := d.FrameSize()
	for i := 0; i+n <= len(x); i += n {
		p, err := d.Process(x[i:i+n], x[i:i+n])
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
