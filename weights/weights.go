// SPDX-License-Identifier: Apache-2.0

// Package weights embeds the default model. Only programs that import it carry
// the 1.5 MB of weights.
//
// telephone.bin is the small model of RNNoise at commit 70f1d256
// (rnnoise_data_little.c in rnnoise_data 0a8755f8...), written by its
// dump_weights_blob tool and reduced by strip.go.
// It is distributed under the BSD-3-Clause licence in NOTICE.
package weights

import (
	"bytes"
	_ "embed"
	"sync"

	voipdenoise "github.com/rasonyang/voip-denoise"
)

//go:embed telephone.bin
var telephone []byte

// Telephone returns the default model, which all callers share.
var Telephone = sync.OnceValue(func() *voipdenoise.Model {
	m, err := voipdenoise.LoadModel(bytes.NewReader(telephone))
	if err != nil {
		panic(err) // the embedded file is part of the build
	}
	return m
})
