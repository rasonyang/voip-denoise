// SPDX-License-Identifier: Apache-2.0

//go:build ignore

// Command strip copies a weight file written by dump_weights_blob without the
// arrays that voipdenoise does not read: the float32 copies of quantized
// weights and the biases for unsigned inputs.
//
// Usage: go run strip.go weights_blob.bin telephone.bin
package main

import (
	"encoding/binary"
	"log"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	var out []byte
	for len(data) > 0 {
		n := 64 + int(binary.LittleEndian.Uint32(data[16:]))
		name := strings.TrimRight(string(data[20:64]), "\x00")
		unused := strings.HasSuffix(name, "_subias") ||
			strings.HasSuffix(name, "_weights_float") &&
				(strings.HasPrefix(name, "conv2") || strings.HasPrefix(name, "gru"))
		if !unused {
			out = append(out, data[:n]...)
		}
		data = data[n:]
	}
	if err := os.WriteFile(os.Args[2], out, 0o644); err != nil {
		log.Fatal(err)
	}
}
