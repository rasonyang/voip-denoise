# Test data

`street_reply_8k.wav`: 2 s of a synthetic reply (Kokoro-82M-v1.1-zh, Apache-2.0)
over street noise (DEMAND, STRAFFIC, CC BY 4.0) after G.711 A-law, cut from the test
samples of [measure](../measure/README.md).

`reference_*.speech` (float32, one per 10 ms) and `reference_*.audio` (int16, the last
second) are what other implementations of the same model make of it, delay not removed:

- `8k`: github.com/VoiceBlender/rnnoise-go v0.4.0 at 8 kHz
- `48k`: the C code of RNNoise at 70f1d256 without vector instructions, with every
  input sample repeated six times
