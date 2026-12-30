// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

const recording = "../../testdata/street_reply_8k.wav"

func TestReplay(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.wav")
	run := func() string {
		var report strings.Builder
		err := replay(&report, options{input: recording, output: out, preset: "telephone", runs: 2, calls: 20, rounds: 2})
		if err != nil {
			t.Fatal(err)
		}
		return report.String()
	}
	report := run()
	for _, want := range []string{
		`P50 .*, P99 .*, max .* 0 allocations`, `concurrent +\d+ calls`,
		`input .* 8000 Hz, sha256 [0-9a-f]{64}`, `speech +[1-9]\d%`,
	} {
		if !regexp.MustCompile(want).MatchString(report) {
			t.Errorf("report does not match %q:\n%s", want, report)
		}
	}
	hash := regexp.MustCompile(`output +sha256 .*`)
	if a, b := hash.FindString(report), hash.FindString(run()); a == "" || a != b {
		t.Errorf("output differs between runs: %q, %q", a, b)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if audio, rate, err := decodeWAV(b); err != nil || rate != 8000 || len(audio) != 16000 {
		t.Errorf("output has %d samples at %d Hz, %v", len(audio), rate, err)
	}
	if err := replay(&strings.Builder{}, options{input: recording, preset: "loud", runs: 1, calls: 1}); err == nil {
		t.Error("no error for an unknown preset")
	}
}

func TestWAV(t *testing.T) {
	good := encodeWAV([]int16{1, -2, 32767, -32768}, 16000)
	got, rate, err := decodeWAV(good)
	if err != nil || rate != 16000 || !slices.Equal(got, []int16{1, -2, 32767, -32768}) {
		t.Errorf("got %v at %d Hz, %v", got, rate, err)
	}
	// An odd chunk before the data is padded to an even length.
	extra := slices.Concat(good[:36], []byte("LIST\x03\x00\x00\x00abc\x00"), good[36:])
	if got, _, err := decodeWAV(extra); err != nil || len(got) != 4 {
		t.Errorf("with an extra chunk: %v, %v", got, err)
	}
	stereo := slices.Clone(good)
	stereo[22] = 2
	for name, b := range map[string][]byte{
		"empty": nil, "not WAV": make([]byte, 100), "no data": good[:36], "cut off": good[:46],
		"stereo": stereo, "short format": slices.Concat(good[:16], make([]byte, 4)),
		"no format": slices.Concat(good[:12], good[36:]),
	} {
		if _, _, err := decodeWAV(b); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestPercentile(t *testing.T) {
	var v []time.Duration
	for i := range 200 {
		v = append(v, time.Duration(i+1))
	}
	if a, b, c := percentile(v, 50), percentile(v, 99), percentile(v[:1], 99); a != 100 || b != 198 || c != 1 {
		t.Errorf("got %d, %d, %d", a, b, c)
	}
}
