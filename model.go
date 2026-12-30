// SPDX-License-Identifier: Apache-2.0 AND BSD-3-Clause
//
// The network and its weight format are those of RNNoise (src/rnn.c,
// src/nnet.c, src/write_weights.c); see NOTICE.

package voipdenoise

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

const (
	numBands    = 32
	numFeatures = 2*numBands + 1
	conv1Size   = 128
	layerSize   = 384 // of the second convolution and of each recurrent layer
	outputSize  = 4 * layerSize
)

// Model holds the weights. It is read-only and may be shared by any number of
// concurrent sessions.
type Model struct {
	conv1 dense
	conv2 quantized
	gru   [3]struct{ input, recurrent quantized }
	gains dense
	vad   dense
}

// dense is a matrix of float32, stored row by row, with a bias.
type dense struct {
	weights, bias []float32
}

// quantized is an int8 matrix with a scale per row, a bias and, for recurrent
// layers, a diagonal for each of the three gates.
//
// Rows come in groups of eight. For each group, index holds the number of
// blocks followed by the first column of each block; a block is eight rows by
// four columns, row by row, in weights.
type quantized struct {
	weights           []int8
	index             []int32
	scale, bias, diag []float32
}

// LoadModel reads weights in the little-endian format that the
// dump_weights_blob tool of RNNoise v0.2 writes, and checks their dimensions.
func LoadModel(r io.Reader) (*Model, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("voipdenoise: reading model: %w", err)
	}
	arrays, err := parseArrays(data)
	if err != nil {
		return nil, fmt.Errorf("voipdenoise: %w", err)
	}
	l := loader{arrays: arrays}
	m := &Model{
		conv1: l.dense("conv1", conv1Size, 3*numFeatures),
		conv2: l.quantized("conv2", layerSize, 3*conv1Size, false),
		gains: l.dense("dense_out", numBands, outputSize),
		vad:   l.dense("vad_dense", 1, outputSize),
	}
	for i := range m.gru {
		name := fmt.Sprintf("gru%d", i+1)
		m.gru[i].input = l.quantized(name+"_input", 3*layerSize, layerSize, false)
		m.gru[i].recurrent = l.quantized(name+"_recurrent", 3*layerSize, layerSize, true)
	}
	if l.err != nil {
		return nil, fmt.Errorf("voipdenoise: %w", l.err)
	}
	return m, nil
}

// parseArrays splits a weight file into its named arrays. Each has a 64-byte
// header and is padded to a multiple of 64 bytes.
func parseArrays(data []byte) (map[string][]byte, error) {
	const headerSize, nameOffset = 64, 20
	arrays := map[string][]byte{}
	for len(data) > 0 {
		if len(data) < headerSize || string(data[:4]) != "DNNw" {
			return nil, errors.New("not a weight file")
		}
		if v := binary.LittleEndian.Uint32(data[4:]); v != 0 {
			return nil, fmt.Errorf("weight file version %d is not supported", v)
		}
		size := uint64(binary.LittleEndian.Uint32(data[12:]))
		padded := uint64(binary.LittleEndian.Uint32(data[16:]))
		name := data[nameOffset:headerSize]
		for i, c := range name {
			if c == 0 {
				name = name[:i]
				break
			}
		}
		data = data[headerSize:]
		if size > padded || padded > uint64(len(data)) {
			return nil, fmt.Errorf("weight file is cut off in %q", name)
		}
		arrays[string(name)] = data[:size]
		data = data[padded:]
	}
	return arrays, nil
}

// loader turns arrays into layers and keeps the first error.
type loader struct {
	arrays map[string][]byte
	err    error
}

func (l *loader) array(name string, size int) []byte {
	data, ok := l.arrays[name]
	if l.err == nil && !ok {
		l.err = fmt.Errorf("model has no %s", name)
	} else if l.err == nil && len(data) != size {
		l.err = fmt.Errorf("model has %d bytes of %s, want %d", len(data), name, size)
	}
	if l.err != nil {
		return make([]byte, size)
	}
	return data
}

func (l *loader) floats(name string, n int) []float32 {
	data := l.array(name, 4*n)
	out := make([]float32, n)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[4*i:]))
	}
	return out
}

func (l *loader) dense(name string, rows, cols int) dense {
	byColumn := l.floats(name+"_weights_float", rows*cols)
	d := dense{weights: make([]float32, rows*cols), bias: l.floats(name+"_bias", rows)}
	for r := range rows {
		for c := range cols {
			d.weights[r*cols+c] = byColumn[c*rows+r]
		}
	}
	return d
}

func (l *loader) quantized(name string, rows, cols int, recurrent bool) quantized {
	q := quantized{
		scale: l.floats(name+"_scale", rows),
		bias:  l.floats(name+"_bias", rows),
	}
	if recurrent {
		q.diag = l.floats(name+"_weights_diag", rows)
	}
	blocks := 0
	if data, ok := l.arrays[name+"_weights_idx"]; ok {
		q.index = make([]int32, len(data)/4)
		for i := range q.index {
			q.index[i] = int32(binary.LittleEndian.Uint32(data[4*i:]))
		}
		var valid bool
		if blocks, valid = checkIndex(q.index, rows, cols); !valid && l.err == nil {
			l.err = fmt.Errorf("model has an invalid index in %s", name)
		}
	} else {
		for range rows / 8 {
			q.index = append(q.index, int32(cols/4))
			for c := 0; c < cols; c += 4 {
				q.index = append(q.index, int32(c))
			}
		}
		blocks = rows / 8 * cols / 4
	}
	data := l.array(name+"_weights_int8", 32*blocks)
	q.weights = make([]int8, len(data))
	for i, b := range data {
		q.weights[i] = int8(b)
	}
	return q
}

// checkIndex returns the number of blocks that index describes and whether all
// of them lie inside a matrix of the given size.
func checkIndex(index []int32, rows, cols int) (blocks int, valid bool) {
	for range rows / 8 {
		if len(index) == 0 {
			return 0, false
		}
		n := int(index[0])
		if n < 0 || n > cols/4 || n >= len(index) {
			return 0, false
		}
		for _, c := range index[1 : 1+n] {
			if c < 0 || int(c) > cols-4 {
				return 0, false
			}
		}
		blocks += n
		index = index[1+n:]
	}
	return blocks, len(index) == 0
}

// mul sets out to the product of the matrix and x, plus the bias.
func (d *dense) mul(out, x []float32) {
	w, n := d.weights, len(x)
	r := 0
	for ; r+4 <= len(out); r += 4 {
		w0, w1, w2, w3 := w[:n], w[n:2*n], w[2*n:3*n], w[3*n:4*n]
		var s0, s1, s2, s3 float32
		for i, v := range x {
			s0 += w0[i] * v
			s1 += w1[i] * v
			s2 += w2[i] * v
			s3 += w3[i] * v
		}
		out[r], out[r+1], out[r+2], out[r+3] = s0, s1, s2, s3
		w = w[4*n:]
	}
	for ; r < len(out); r++ {
		out[r] = dot(x, w)
		w = w[n:]
	}
	for i, b := range d.bias {
		out[i] += b
	}
}

// mul sets out to the product of the matrix and x, plus the bias. x is
// quantized to 1/127 first, so it must lie in [-1, 1].
//
// Two rows share each multiplication: with a and b in the low and high halves
// of a 64-bit word, (a + b<<32)*x is a*x + (b*x)<<32. A sum of 384 products of
// two int8 stays below 2^23, so the halves cannot run into each other beyond
// the borrow that split undoes.
func (q *quantized) mul(out, x []float32) {
	var quant [layerSize]int64
	for i, v := range x {
		quant[i] = int64(math.Floor(float64(.5 + 127*v)))
	}
	weights, index := q.weights, q.index
	for r := 0; r < len(out); r += 8 {
		n := int(index[0])
		var s0, s1, s2, s3 int64
		for _, c := range index[1 : 1+n] {
			v := quant[c:][:4]
			x0, x1, x2, x3 := v[0], v[1], v[2], v[3]
			w := (*[32]int8)(weights)
			s0 += pair(w[0], w[16])*x0 + pair(w[1], w[17])*x1 + pair(w[2], w[18])*x2 + pair(w[3], w[19])*x3
			s1 += pair(w[4], w[20])*x0 + pair(w[5], w[21])*x1 + pair(w[6], w[22])*x2 + pair(w[7], w[23])*x3
			s2 += pair(w[8], w[24])*x0 + pair(w[9], w[25])*x1 + pair(w[10], w[26])*x2 + pair(w[11], w[27])*x3
			s3 += pair(w[12], w[28])*x0 + pair(w[13], w[29])*x1 + pair(w[14], w[30])*x2 + pair(w[15], w[31])*x3
			weights = weights[32:]
		}
		index = index[1+n:]
		o := out[r:][:8]
		o[0], o[4] = split(s0)
		o[1], o[5] = split(s1)
		o[2], o[6] = split(s2)
		o[3], o[7] = split(s3)
	}
	for i := range out {
		out[i] = out[i]*q.scale[i] + q.bias[i]
	}
	if q.diag != nil {
		for i := range out {
			out[i] += q.diag[i] * x[i%len(x)]
		}
	}
}

func pair(a, b int8) int64 { return int64(a) + int64(b)<<32 }

func split(s int64) (a, b float32) {
	low := int64(int32(s))
	return float32(low), float32((s - low) >> 32)
}

// network is the recurrent state of one stream.
type network struct {
	conv1 [3 * numFeatures]float32 // the last three inputs
	conv2 [3 * conv1Size]float32
	gru   [3][layerSize]float32

	// Scratch.
	output          [outputSize]float32
	gate, recurrent [3 * layerSize]float32
}

// run advances the network by one hop. It sets gains to the gain of each band
// and returns the speech probability.
func (n *network) run(m *Model, features *[numFeatures]float32, gains *[numBands]float32) float32 {
	copy(n.conv1[:], n.conv1[numFeatures:])
	copy(n.conv1[2*numFeatures:], features[:])
	copy(n.conv2[:], n.conv2[conv1Size:])
	hidden := n.conv2[2*conv1Size:]
	m.conv1.mul(hidden, n.conv1[:])
	tanh(hidden)
	out := n.output[:layerSize]
	m.conv2.mul(out, n.conv2[:])
	tanh(out)
	for i := range n.gru {
		n.recur(&m.gru[i].input, &m.gru[i].recurrent, &n.gru[i], out)
		out = n.output[(i+1)*layerSize:][:layerSize]
		copy(out, n.gru[i][:])
	}
	m.gains.mul(gains[:], n.output[:])
	sigmoid(gains[:])
	var speech [1]float32
	m.vad.mul(speech[:], n.output[:])
	sigmoid(speech[:])
	return speech[0]
}

// recur advances one gated recurrent layer.
func (n *network) recur(input, recurrent *quantized, state *[layerSize]float32, x []float32) {
	input.mul(n.gate[:], x)
	recurrent.mul(n.recurrent[:], state[:])
	update, reset, candidate := n.gate[:layerSize], n.gate[layerSize:2*layerSize], n.gate[2*layerSize:]
	for i := range update {
		update[i] += n.recurrent[i]
		reset[i] += n.recurrent[layerSize+i]
	}
	sigmoid(update)
	sigmoid(reset)
	for i := range candidate {
		candidate[i] += n.recurrent[2*layerSize+i] * reset[i]
	}
	tanh(candidate)
	for i, z := range update {
		state[i] = z*state[i] + (1-z)*candidate[i]
	}
}

// tanhApprox is the rational approximation the weights were quantized with.
func tanhApprox(x float32) float32 {
	x2 := x * x
	num := (.60863042*x2+96.39235687)*x2 + 952.52801514
	den := (11.88600922*x2+413.36801147)*x2 + 952.72399902
	return max(-1, min(1, num*x/den))
}

func tanh(x []float32) {
	for i, v := range x {
		x[i] = tanhApprox(v)
	}
}

func sigmoid(x []float32) {
	for i, v := range x {
		x[i] = .5 + .5*tanhApprox(.5*v)
	}
}
