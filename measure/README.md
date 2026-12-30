# Measurement of RNNoise on telephone uplink audio

The scripts and results behind section 1 of [DESIGN.md](../DESIGN.md). This
directory is a Go module of its own, so neither the audio nor the dependency of
the probe reaches a user of the library.

## Files

| file | purpose |
|---|---|
| `audio/` | source clips, 16 kHz FLAC |
| `prepare.py` | builds `audio/` from the public sources below; needed only to change it |
| `measure.py` | mixes the clips, runs the probes, writes `results/samples.csv` |
| `summary.py` | prints the CSV as the tables in `results/summary.md` |
| `restart.py` | measures convergence after a reset, `results/restart.md` |
| `probe/`, `probe.c` | run raw audio through this library, the Go port and the C reference |
| `v01-native-rate.patch` | lets RNNoise v0.1.1 run at 8 and 16 kHz; BSD-3-Clause like the code it changes |

## Test samples

- Everything passes a 200 Hz high-pass (a handset does not send rumble), is set
  to its level, mixed, resampled to 8 kHz and sent through G.711 A-law. Mu-law
  and 16 kHz linear are run as cross-checks.
- Replies: "好的", "不需要" and a full sentence in four synthetic voices, and two
  sentences by real people. Active level -26 dBFS (normal) or -41 dBFS (low).
- Beds: `tv` (read speech through a 180 Hz to 7 kHz loudspeaker response, 3 m
  away in a simulated 5 x 4 x 2.8 m room), `talkers` (two people taking turns,
  2 m away in the same room), `street`, `keyboard`. Active level `far`: -50 dBFS,
  street -45. `loud`: 12 dB more, as a hands-free phone or automatic gain gives.
  A mouth 10 cm from the microphone is about 25 dB louder than equally loud
  speech 2 to 3 m away, which is where `far` comes from.
- White room noise at -65 dBFS is in every sample.
- A reply starts after 2 s of its bed and is followed by 1 s of it. The first
  second is left out of the figures because the network is still settling.

9 beds alone and 252 replies over beds make 261 samples per chain.

## Chains

| chain | what runs |
|---|---|
| `raw` | nothing |
| `session` | this library, preset `Telephone`, with its small default weights; its probability is also that of `Detect` |
| `v0.2` | current RNNoise weights at the native rate (`rnnoise-go` v0.4.0) |
| `v0.2-floor12` | the same with attenuation limited to 12 dB |
| `v0.2-48k`, `v0.2-little` | C reference, regular and small weights, resampled to 48 kHz and back |
| `v0.1` | RNNoise v0.1.1 weights at the native rate (C, patched) |
| `v0.1-48k` | unpatched C v0.1.1, resampled to 48 kHz and back |
| `gtcrn` | GTCRN, 16 kHz, resampled; has no speech probability |

## Columns of samples.csv

The delay of each chain is removed first. `bed_*` covers the bed alone (before
the reply), `reply_*` the active span of the reply.

| column | meaning |
|---|---|
| `bed_db` | RMS level in dBFS; compare with the `raw` row of the same sample |
| `*_p10`, `_p50`, `_p90` | percentiles of the speech probability per 10 ms frame |
| `bed_over50`, `bed_over90` | share of frames at or over 0.5 and 0.9 |
| `*_run50_ms`, `*_run90_ms` | longest unbroken run at or over 0.5 and 0.9 |
| `*_energy*` | stand-in server VAD: 100 ms over -45 dBFS starts a turn, 500 ms under it ends it |
| `*_silero*` | stand-in server VAD: Silero v4, 96 ms over 0.5 starts a turn, 512 ms under 0.35 ends it |
| `first_loss_db` | mean loss of the reply in the active frames of its first 200 ms, each capped at 40 dB |
| `first_lost_ms` | how much of those 200 ms lost more than 10 dB |
| `clipped` | 1 if `first_lost_ms` is 40 or more |
| `gate_opens_ms` | from the first active frame of the reply until its probability has been at or over 0.9 for 100 ms; empty if never |
| `reply_lost` | share of all active reply frames that lost more than 10 dB |
| `asr_ok`, `asr_text` | whether SenseVoice still finds the words of the reply, and what it heard |

Loss is measured on the reply itself: the output is projected on the clean reply
(300 to 3400 Hz, 30 ms window), so noise left in the output does not count as
speech.

## Running it

Python 3.12 with `requirements.txt`. The recorded run took 75 seconds on an
Apple M3 Max (macOS 27.2.1, Go 1.27.5, Apple clang 21).

```sh
W=/tmp/voip-denoise-measure; mkdir -p $W; M=$PWD
go build -o $W/probe_v02 ./probe

git clone https://github.com/xiph/rnnoise $W/v01
cd $W/v01 && git checkout v0.1.1
SRC="src/denoise.c src/rnn.c src/pitch.c src/kiss_fft.c src/celt_lpc.c src/rnn_data.c src/rnn_reader.c"
cc -O3 -Iinclude -Isrc -o $W/probe_v01 $M/probe.c $SRC -lm
git apply $M/v01-native-rate.patch
for r in 8000 16000; do cc -O3 -DRATE=$r -Iinclude -Isrc -o $W/probe_v01_$r $M/probe.c $SRC -lm; done

git clone https://github.com/xiph/rnnoise $W/v02
cd $W/v02 && git checkout 70f1d256acd4b34a572f999a05c87bf00b67730d && ./download_model.sh
SRC="src/denoise.c src/rnn.c src/pitch.c src/kiss_fft.c src/celt_lpc.c src/nnet.c src/nnet_default.c src/parse_lpcnet_weights.c src/rnnoise_tables.c"
cc -O3 -Iinclude -Isrc -o $W/probe_c $M/probe.c $SRC src/rnnoise_data.c -lm
cc -O3 -Iinclude -Isrc -o $W/probe_little $M/probe.c $SRC src/rnnoise_data_little.c -lm

cd $M
python measure.py --go $W/probe_v02 --c $W/probe_c --little $W/probe_little \
    --v01 $W/probe_v01 --v01-8k $W/probe_v01_8000 --v01-16k $W/probe_v01_16000 \
    --gtcrn gtcrn_simple.onnx --silero silero_vad.onnx --asr SENSEVOICE_DIR
python summary.py > results/summary.md
python restart.py 2 $W/probe_v02 8000 session > results/restart.md
```

The three models are optional and come from the
[sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx/releases) releases
`speech-enhancement-models` and `asr-models`. They are used to measure and are
not redistributed here.

| file | SHA-256 |
|---|---|
| `gtcrn_simple.onnx` | `e77603ac0c23dac3227dd2d7135b3a585cbee2679048aecfa886657d3ae1b534` |
| `silero_vad.onnx` | `9e2449e1087496d8d4caba907f23e0bd3f78d91fa552479bb9c23ac09cbb1fd6` |
| `sherpa-onnx-sense-voice-zh-en-ja-ko-yue-int8-2024-07-17.tar.bz2` | `7d1efa2138a65b0b488df37f8b89e3d91a60676e416f515b952358d83dfd347e` |

## Sources and licences of the audio

No recording of a real call is used.

| clips | source | licence |
|---|---|---|
| `reply_{haode,buxuyao,sentence}_*` | generated here with Kokoro-82M-v1.1-zh, speakers 3, 30, 58, 65 | model Apache-2.0 |
| `reply_human_*`, `bed_tv`, `bed_talkers` | [FLEURS](https://huggingface.co/datasets/google/fleurs), `cmn_hans_cn`, validation split; rows listed in `prepare.py`; trimmed, levelled, room simulated | CC BY 4.0 |
| `bed_street` | [DEMAND](https://zenodo.org/records/1227121), STRAFFIC channel 1, 60 to 90 s | CC BY 4.0 |
| `bed_keyboard` | FSD50K clips [417549](https://freesound.org/s/417549/) and [417548](https://freesound.org/s/417548/) by rui_aires | CC0 1.0 |
