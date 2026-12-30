// SPDX-License-Identifier: Apache-2.0

package voipdenoise

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"strings"
	"testing"
	"testing/iotest"
)

// array returns one array of a weight file.
func array(name string, data []byte) []byte {
	head := make([]byte, 64)
	copy(head, "DNNw")
	padded := (len(data) + 63) / 64 * 64
	binary.LittleEndian.PutUint32(head[12:], uint32(len(data)))
	binary.LittleEndian.PutUint32(head[16:], uint32(padded))
	copy(head[20:], name)
	return append(append(head, data...), make([]byte, padded-len(data))...)
}

func TestLoadModelErrors(t *testing.T) {
	good, err := os.ReadFile("weights/telephone.bin")
	if err != nil {
		t.Fatal(err)
	}
	with := func(name string, data []byte) []byte {
		return append(bytes.Clone(good), array(name, data)...)
	}
	version := bytes.Clone(good)
	version[4] = 1
	for _, c := range []struct {
		name string
		data []byte
		want string
	}{
		{"empty", nil, "has no conv1"},
		{"not weights", []byte("RIFF, or something else that is longer than one header of 64 bytes"), "not a weight file"},
		{"version", version, "version 1"},
		{"cut in data", good[:1000], "cut off"},
		{"cut in header", good[:len(good)-64-32], "not a weight file"},
		{"size", with("vad_dense_bias", make([]byte, 8)), "8 bytes of vad_dense_bias"},
		{"short index", with("gru1_input_weights_idx", make([]byte, 8)), "invalid index"},
		{"long index", with("gru1_input_weights_idx", make([]byte, 4*145)), "invalid index"},
		{"column", with("gru1_input_weights_idx", bytes.Repeat([]byte{1, 0, 0, 0, 125, 1, 0, 0}, 144)), "invalid index"},
		{"negative", with("gru1_input_weights_idx", bytes.Repeat([]byte{255}, 4*144)), "invalid index"},
	} {
		if _, err := LoadModel(bytes.NewReader(c.data)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want %q", c.name, err, c.want)
		}
	}
	if _, err := LoadModel(bytes.NewReader(good)); err != nil {
		t.Errorf("good file: %v", err)
	}
	broken := errors.New("broken")
	if _, err := LoadModel(iotest.ErrReader(broken)); !errors.Is(err, broken) {
		t.Errorf("read error: %v", err)
	}
}
