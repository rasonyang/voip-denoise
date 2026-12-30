# SPDX-License-Identifier: Apache-2.0
"""Measure what RNNoise does to telephone uplink audio.

    python measure.py --go PROBE_GO [--c PROBE_C] [--little PROBE_LITTLE]
        [--v01 PROBE_V01] [--v01-8k PROBE] [--v01-16k PROBE]
        [--gtcrn MODEL] [--silero MODEL] [--asr DIR]

Mixes the clips in audio/ into test samples, runs them through the probes and
writes results/samples.csv, one row per sample and chain. summary.py turns it
into tables; README.md defines the columns.
"""
import argparse
import concurrent.futures as cf
import csv
import functools
import hashlib
import pathlib
import subprocess
import tempfile

import numpy as np
import soundfile as sf
from scipy.signal import butter, resample_poly, sosfilt, sosfiltfilt

HERE = pathlib.Path(__file__).resolve().parent
LEAD = 2.0   # seconds of noise before the reply
TAIL = 1.0   # and after it
NEAR = {"normal": -26, "low": -41}
# Level of the bed at the phone: "far" follows from distance, "loud" is a
# hands-free phone or automatic gain adding 12 dB.
BEDS = {"tv": -50, "talkers": -50, "street": -45, "keyboard": -50}
BED_GAIN = {"far": 0, "loud": 12}
ROOM = -65   # noise floor of the quiet room, present in every sample


def dbfs(x):
    return 10 * np.log10(np.mean(np.square(x)) + 1e-12)


def frames(x, n):
    return x[:len(x) // n * n].reshape(-1, n)


def active(x, fs):
    """RMS level over the 20 ms frames within 30 dB of the loudest."""
    p = (frames(x, fs // 50) ** 2).mean(axis=1)
    return 10 * np.log10(p[p > p.max() * 1e-3].mean())


def alaw(x):
    """A-law encode and decode (G.711)."""
    v = np.clip(np.round(x * 32768), -32768, 32767).astype(int)
    m = np.where(v < 0, ~v, v) >> 4
    seg = np.maximum(np.floor(np.log2(np.maximum(m, 1))).astype(int) - 3, 0)
    step = 1 << np.maximum(seg - 1, 0)
    y = (m // step * step * 2 + step) * 8
    return np.where(v < 0, -y, y) / 32768


def ulaw(x):
    """Mu-law encode and decode (G.711)."""
    v = np.clip(np.round(x * 32768), -32768, 32767).astype(int)
    m = np.minimum(np.abs(v), 32635) + 132
    seg = np.floor(np.log2(m)).astype(int) - 7
    y = (((m >> (seg + 3)) & 15) * 8 + 132 << seg) - 132
    return np.where(v < 0, -y, y) / 32768


def load(name):
    x, fs = sf.read(HERE / "audio" / f"{name}.flac")
    # A telephone does not send rumble; without this, street level is set by it.
    return sosfilt(butter(4, 200, "highpass", fs=fs, output="sos"), x)


def rng(name):
    return np.random.default_rng(int(hashlib.sha256(name.encode()).hexdigest()[:8], 16))


def build():
    """Yield (name, meta, mixture, clean reply or None) at 16 kHz."""
    fs = 16000
    beds = {b: load(f"bed_{b}") for b in BEDS}
    beds = {b: x * 10 ** ((BEDS[b] - active(x, fs)) / 20) for b, x in beds.items()}
    replies = {p.stem[6:]: load(p.stem) for p in sorted((HERE / "audio").glob("reply_*"))}
    conds = [("none", "far")] + [(b, g) for b in BEDS for g in BED_GAIN]

    def noise(name, bed, gain, n, alone):
        r = rng(name)
        out = r.standard_normal(n) * 10 ** (ROOM / 20)
        if bed != "none":
            x = beds[bed]
            at = 0 if alone else r.integers(0, len(x))
            out += np.roll(x, -at)[:n] * 10 ** (BED_GAIN[gain] / 20)
        return out

    for bed, gain in conds:
        name = f"alone_{bed}_{gain}"
        yield name, dict(bed=bed, bed_level=gain, reply="", reply_level=""), \
            noise(name, bed, gain, 29 * fs, True), None
        for r, x in replies.items():
            for lv, target in NEAR.items():
                name = f"{r}_{lv}_{bed}_{gain}"
                n = int(LEAD * fs) + len(x) + int(TAIL * fs)
                clean = np.zeros(n)
                clean[int(LEAD * fs):][:len(x)] = x * 10 ** ((target - active(x, fs)) / 20)
                yield name, dict(bed=bed, bed_level=gain, reply=r, reply_level=lv), \
                    clean + noise(name, bed, gain, n, False), clean


def run_probe(cmd, rate, todo, tmp, delay=2):
    """Run {name: samples at rate} through a probe; return {name: (out, vad)}.

    delay is the model's delay in 10 ms frames, removed from both.
    """
    hop = rate // 100
    paths = []
    for name, x in todo.items():
        # Extra frames flush the delay, which is removed below.
        y = np.concatenate([x, np.zeros(-len(x) % hop + delay * hop)])
        p = pathlib.Path(tmp) / f"{name}.f32"
        (y * 32768).astype("<f4").tofile(p)
        paths.append(str(p))
    chunks = [paths[i::8] for i in range(8)]
    with cf.ThreadPoolExecutor(8) as ex:
        list(ex.map(lambda c: subprocess.run([*cmd, *c], check=True), chunks))
    res = {}
    for name, x in todo.items():
        base = str(pathlib.Path(tmp) / name)
        out = np.fromfile(base + ".out", "<f4") / 32768
        # The probability returned with an output frame describes that frame.
        res[name] = out[delay * hop:][:len(x)], np.fromfile(base + ".vad", "<f4")[delay:]
    return res


def turns(on_frames, off_frames, need, hang, dt):
    """Turns as (start, end) seconds: need frames on to start, hang off to end."""
    out, above, below = [], 0, 0
    speaking = False
    for i, (up, down) in enumerate(zip(on_frames, off_frames)):
        above = above + 1 if up else 0
        below = below + 1 if down else 0
        if not speaking and above >= need:
            speaking, below = True, 0
            out.append([(i + 1) * dt, np.inf])
        elif speaking and below >= hang:
            speaking = False
            out[-1][1] = (i + 1) * dt
    return out


def silero_turns(session, x, fs):
    """Stand-in for a neural server VAD: Silero v4, 96 ms over 0.5 starts a
    turn, 512 ms under 0.35 ends it."""
    y = resample_poly(x, 16000 // fs, 1).astype(np.float32)
    h = c = np.zeros((2, 1, 64), np.float32)
    p = []
    for f in frames(y, 512):
        q, h, c = session.run(None, {"x": f[None], "h": h, "c": c})
        p.append(q[0, 0])
    p = np.array(p)
    return turns(p >= 0.5, p < 0.35, 3, 16, 0.032)


def energy_turns(x, fs):
    """Stand-in for an energy server VAD: 100 ms over -45 dBFS starts a turn,
    500 ms under it ends it."""
    p = 10 * np.log10((frames(x, fs // 50) ** 2).mean(axis=1) + 1e-12)
    return turns(p >= -45, p < -45, 5, 25, 0.02)


def longest(mask):
    best = run = 0
    for m in mask:
        run = run + 1 if m else 0
        best = max(best, run)
    return best * 10


def speech_loss(clean, out, fs):
    """Gain in dB of the reply inside out, per 10 ms frame, and its active frames.

    out is projected on the clean reply over 30 ms, so noise left in out does
    not count as speech.
    """
    sos = butter(4, [300, min(3400, fs / 2 - 200)], "bandpass", fs=fs, output="sos")
    a, b = sosfiltfilt(sos, clean), sosfiltfilt(sos, out)
    hop = fs // 100
    ab, aa = (np.convolve(frames(v, hop).sum(axis=1), np.ones(3), "same") for v in (a * b, a * a))
    return 20 * np.log10(np.maximum(ab / (aa + 1e-12), 1e-3)), aa > aa.max() * 10 ** -2.5


TEXT = {"haode": "好的", "buxuyao": "不需要", "sentence": "我现在不太方便你明天下午再打过来吧",
        "human_f": "内陆水道可以作为假期游玩的一个不错的主题", "human_m": "绘图分析的结果将发布在公网上"}


def recognise(asr, x, fs):
    s = asr.create_stream()
    s.accept_waveform(16000, resample_poly(x, 16000 // fs, 1).astype(np.float32))
    asr.decode_stream(s)
    # The two replacements are homophones the recogniser prefers on clean input.
    return s.result.text.replace("稻", "道").replace("汇", "绘")


def analyse(name, meta, chain, clean, out, vad, fs, silero, asr):
    row = dict(sample=name, chain=chain, **meta)
    n0 = int(LEAD * fs) if clean is not None else len(out)
    skip, hop = fs, fs // 100  # the first second is the network settling
    row["bed_db"] = round(dbfs(out[skip:n0]), 1)
    if vad is not None:
        v = vad[skip // hop:n0 // hop]
        for q in (10, 50, 90):
            row[f"bed_p{q}"] = round(float(np.percentile(v, q)), 3)
        for t in (50, 90):
            row[f"bed_over{t}"] = round(float((v >= t / 100).mean()), 3)
            row[f"bed_run{t}_ms"] = longest(v >= t / 100)
    vads = {"energy": energy_turns(out, fs)}
    if silero:
        vads["silero"] = silero_turns(silero, out, fs)
    for k, t in vads.items():
        row[f"bed_{k}_turns"] = sum(s <= n0 / fs for s, _ in t)
    if clean is None:
        return row
    gain, act = speech_loss(clean, out, fs)
    idx = np.flatnonzero(act)
    first = idx[idx < idx[0] + 20]  # active frames of the first 200 ms
    row["first_loss_db"] = round(-float(np.mean(np.maximum(gain[first], -40))), 1)
    row["first_lost_ms"] = int((gain[first] < -10).sum() * 10)
    row["clipped"] = int(row["first_lost_ms"] >= 40)
    row["reply_lost"] = round(float((gain[idx] < -10).mean()), 3)
    if vad is not None:
        v = vad[idx[0]:idx[-1] + 1]
        for q in (10, 50, 90):
            row[f"reply_p{q}"] = round(float(np.percentile(v, q)), 3)
        for t in (50, 90):
            row[f"reply_run{t}_ms"] = longest(v >= t / 100)
        opened = np.flatnonzero(np.convolve(v >= 0.9, np.ones(10), "valid") > 9.5)
        if len(opened):
            row["gate_opens_ms"] = int(opened[0] + 10) * 10
    start, end = idx[0] / 100, idx[-1] / 100
    for k, t in vads.items():
        row[f"reply_{k}"] = int(any(s <= end and e >= start for s, e in t))
    if asr:
        cut = out[max(idx[0] * hop - fs // 10, 0):idx[-1] * hop + fs // 5]
        want = next(v for k, v in TEXT.items() if name.startswith(k))
        got = recognise(asr, cut, fs)
        row["asr_ok"] = int(want in got)
        row["asr_text"] = got
    return row


def denoise_gtcrn(job):
    """GTCRN (16 kHz) through sherpa-onnx, for {name: samples at 8 kHz}."""
    import sherpa_onnx
    path, items = job
    d = sherpa_onnx.OfflineSpeechDenoiser(sherpa_onnx.OfflineSpeechDenoiserConfig(
        model=sherpa_onnx.OfflineSpeechDenoiserModelConfig(
            gtcrn=sherpa_onnx.OfflineSpeechDenoiserGtcrnModelConfig(model=path))))
    out = {}
    for n, x in items:
        y = np.array(d.run(resample_poly(x, 2, 1).astype(np.float32), 16000).samples)
        y = resample_poly(np.pad(y, (0, max(2 * len(x) - len(y), 0)))[:2 * len(x)], 1, 2)
        out[n] = y, None
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--go", required=True, help="built measure/probe")
    ap.add_argument("--c", help="probe.c with RNNoise at 70f1d256")
    ap.add_argument("--little", help="the same with rnnoise_data_little.c")
    ap.add_argument("--v01", help="probe.c with RNNoise v0.1.1")
    ap.add_argument("--v01-8k", help="the same with v01-native-rate.patch, RATE=8000")
    ap.add_argument("--v01-16k", help="and RATE=16000")
    ap.add_argument("--gtcrn", help="gtcrn_simple.onnx")
    ap.add_argument("--silero", help="silero_vad.onnx, 16 kHz v4 export")
    ap.add_argument("--asr", help="SenseVoice model directory")
    ap.add_argument("--dump", help="also write the audio to this directory")
    a = ap.parse_args()

    samples = list(build())
    down = {n: resample_poly(x, 1, 2) for n, _, x, _ in samples}
    alaw8 = {n: alaw(x) for n, x in down.items()}
    ulaw8 = {n: ulaw(x) for n, x in down.items()}
    lin16 = {n: x for n, _, x, _ in samples}

    def raw(xs):
        return {n: (x, None) for n, x in xs.items()}

    def at48k(cmd, fs, xs, tmp, delay=2):
        k = 48000 // fs
        up = {n: resample_poly(x, k, 1) for n, x in xs.items()}
        res = run_probe([cmd], 48000, up, tmp, delay)
        return {n: (resample_poly(o, 1, k)[:len(xs[n])], v) for n, (o, v) in res.items()}

    chains = {}  # name: (rate, {sample: (audio, probabilities or None)})
    with tempfile.TemporaryDirectory() as tmp, cf.ProcessPoolExecutor(12) as ex:
        for inp, fs, xs in (("8k-alaw", 8000, alaw8), ("8k-ulaw", 8000, ulaw8),
                            ("16k", 16000, lin16)):
            chains[f"{inp}/raw"] = fs, raw(xs)
            chains[f"{inp}/session"] = fs, run_probe([a.go, str(fs), "session"], fs, xs, tmp)
            chains[f"{inp}/v0.2"] = fs, run_probe([a.go, str(fs), "0"], fs, xs, tmp)
        chains["8k-alaw/v0.2-floor12"] = 8000, run_probe([a.go, "8000", "-12"], 8000, alaw8, tmp)
        if a.c:
            chains["8k-alaw/v0.2-48k"] = 8000, at48k(a.c, 8000, alaw8, tmp)
            chains["16k/v0.2-48k"] = 16000, at48k(a.c, 16000, lin16, tmp)
        if a.little:
            chains["8k-alaw/v0.2-little"] = 8000, at48k(a.little, 8000, alaw8, tmp)
        if a.v01:
            chains["8k-alaw/v0.1-48k"] = 8000, at48k(a.v01, 8000, alaw8, tmp, 1)
            chains["16k/v0.1-48k"] = 16000, at48k(a.v01, 16000, lin16, tmp, 1)
        if a.v01_8k:
            chains["8k-alaw/v0.1"] = 8000, run_probe([a.v01_8k], 8000, alaw8, tmp, 1)
            chains["8k-ulaw/v0.1"] = 8000, run_probe([a.v01_8k], 8000, ulaw8, tmp, 1)
        if a.v01_16k:
            chains["16k/v0.1"] = 16000, run_probe([a.v01_16k], 16000, lin16, tmp, 1)
        if a.gtcrn:
            items = list(alaw8.items())
            res = {}
            for part in ex.map(denoise_gtcrn, [(a.gtcrn, items[i::12]) for i in range(12)]):
                res |= part
            chains["8k-alaw/gtcrn"] = 8000, res

        work = []
        for chain, (fs, res) in chains.items():
            full = chain.startswith("8k-alaw") and not chain.endswith(("48k", "little"))
            for n, meta, _, clean in samples:
                c = None if clean is None else resample_poly(clean, 1, 16000 // fs)
                work.append((n, meta, chain, c, *res[n], fs,
                             a.silero if full else None, a.asr if full else None))
                if a.dump:
                    d = pathlib.Path(a.dump) / chain.replace("/", "-")
                    d.mkdir(parents=True, exist_ok=True)
                    sf.write(d / f"{n}.wav", np.clip(res[n][0], -1, 1), fs, subtype="PCM_16")
        rows = list(ex.map(analyse_job, work, chunksize=16))

    fields = list(dict.fromkeys(k for r in rows for k in r))
    (HERE / "results").mkdir(exist_ok=True)
    with open(HERE / "results" / "samples.csv", "w", newline="") as f:
        w = csv.DictWriter(f, fields, restval="", lineterminator="\n")
        w.writeheader()
        w.writerows(rows)
    print(f"{len(rows)} rows")


@functools.cache
def silero_session(path):
    import onnxruntime as ort
    o = ort.SessionOptions()
    o.intra_op_num_threads = o.inter_op_num_threads = 1
    return ort.InferenceSession(path, o)


@functools.cache
def asr_session(path):
    import sherpa_onnx
    return sherpa_onnx.OfflineRecognizer.from_sense_voice(
        model=f"{path}/model.int8.onnx", tokens=f"{path}/tokens.txt", language="zh", num_threads=1)


def analyse_job(w):
    *args, silero, asr = w
    return analyse(*args, silero and silero_session(silero), asr and asr_session(asr))


if __name__ == "__main__":
    main()
