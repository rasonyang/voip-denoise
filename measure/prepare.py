# SPDX-License-Identifier: Apache-2.0
"""Build the source clips in measure/audio (16 kHz mono FLAC).

Run only to regenerate them; measure.py needs nothing but the committed clips.
Sources and licences are listed in measure/README.md.

    python prepare.py CACHE_DIR
"""
import json
import pathlib
import subprocess
import sys
import tarfile
import urllib.request
import zipfile

import numpy as np
import soundfile as sf
from scipy.signal import butter, fftconvolve, resample_poly, sosfilt

FS = 16000
OUT = pathlib.Path(__file__).resolve().parent / "audio"
CACHE = pathlib.Path(sys.argv[1]).resolve()

KOKORO = "kokoro-int8-multi-lang-v1_1"
KOKORO_URL = f"https://github.com/k2-fsa/sherpa-onnx/releases/download/tts-models/{KOKORO}.tar.bz2"
DEMAND_URL = "https://zenodo.org/api/records/1227121/files/STRAFFIC_16k.zip/content"
FSD_URL = "https://huggingface.co/datasets/Fhrozen/FSD50k/resolve/main/clips/dev/%d.wav"
FLEURS_URL = ("https://datasets-server.huggingface.co/rows?dataset=google/fleurs"
              "&config=cmn_hans_cn&split=validation&offset=0&length=40")

# Kokoro speaker ids: two female and two male Mandarin voices.
VOICES = {"f1": 3, "f2": 30, "m1": 58, "m2": 65}
REPLIES = {"haode": "好的。", "buxuyao": "不需要。",
           "sentence": "我现在不太方便，你明天下午再打过来吧。"}

# Row offsets in the FLEURS validation split.
TV_ROWS = [4, 20, 9, 18, 5]             # news-like read sentences, both genders
TALKER_A = [11, 37, 2, 35]              # male
TALKER_B = [34, 22, 39, 1]              # female
HUMAN = {"human_f": 24, "human_m": 36}  # real people saying a full sentence


def fetch(url, name):
    path = CACHE / name
    if not path.exists():
        subprocess.run(["curl", "-sfL", "-o", str(path), url], check=True)
    return path


def mono16k(path):
    x, fs = sf.read(path, always_2d=True)
    x = x.mean(axis=1)
    g = np.gcd(fs, FS)
    return resample_poly(x, FS // g, fs // g)


def trim(x, db=-40):
    """Cut leading and trailing silence, ignoring low-frequency rumble."""
    y = sosfilt(butter(4, 150, "highpass", fs=FS, output="sos"), x)
    env = np.sqrt(np.convolve(y**2, np.ones(160) / 160, "same"))
    idx = np.flatnonzero(env > env.max() * 10 ** (db / 20))
    return x[max(idx[0] - 160, 0):idx[-1] + 160]


def norm(x, db=-26.0):
    """Scale to db dBFS RMS over the frames within 30 dB of the loudest."""
    f = x[:len(x) // 320 * 320].reshape(-1, 320)
    p = (f**2).mean(axis=1)
    return x * 10 ** (db / 20) / np.sqrt(p[p > p.max() * 1e-3].mean())


def room(src, mic, dims=(5.0, 4.0, 2.8), rt60=0.45, order=24):
    """Shoebox image-source impulse response with uniform wall absorption."""
    dims = np.array(dims)
    vol, surf = dims.prod(), 2 * (dims[0]*dims[1] + dims[1]*dims[2] + dims[0]*dims[2])
    beta = np.sqrt(max(1 - 0.161 * vol / (surf * rt60), 0))
    h = np.zeros(int(FS * rt60 * 1.2))
    n = np.arange(-order, order + 1)
    axes = []
    for d in range(3):
        pos = np.concatenate([2 * n * dims[d] + src[d], 2 * n * dims[d] - src[d]])
        refl = np.concatenate([np.abs(2 * n), np.abs(2 * n - 1)])
        axes.append(((pos - mic[d]) ** 2, refl))
    d2 = axes[0][0][:, None, None] + axes[1][0][None, :, None] + axes[2][0][None, None, :]
    refl = axes[0][1][:, None, None] + axes[1][1][None, :, None] + axes[2][1][None, None, :]
    dist = np.sqrt(d2).ravel()
    t = np.round(dist / 343 * FS).astype(int)
    keep = t < len(h)
    np.add.at(h, t[keep], beta ** refl.ravel()[keep] / dist[keep])
    return h / np.sqrt((h**2).sum())


def place(x, src, mic=(2.5, 2.0, 1.2)):
    return fftconvolve(x, room(src, mic))[:len(x) + FS // 2]


def fleurs():
    meta = fetch(FLEURS_URL, "fleurs_rows.json")
    rows = json.loads(meta.read_text())["rows"]

    def get(i):
        path = CACHE / f"fleurs_{i}.wav"
        if not path.exists():
            urllib.request.urlretrieve(rows[i]["row"]["audio"][0]["src"], path)
        print(f"fleurs row {i}: id {rows[i]['row']['id']} gender {rows[i]['row']['gender']}")
        return norm(trim(mono16k(path), -28))
    return get


def replies():
    import sherpa_onnx
    d = CACHE / KOKORO
    if not d.exists():
        with tarfile.open(fetch(KOKORO_URL, KOKORO + ".tar.bz2")) as t:
            t.extractall(CACHE, filter="data")
    tts = sherpa_onnx.OfflineTts(sherpa_onnx.OfflineTtsConfig(
        model=sherpa_onnx.OfflineTtsModelConfig(
            kokoro=sherpa_onnx.OfflineTtsKokoroModelConfig(
                model=str(d / "model.int8.onnx"), voices=str(d / "voices.bin"),
                tokens=str(d / "tokens.txt"), data_dir=str(d / "espeak-ng-data"),
                dict_dir=str(d / "dict"),
                lexicon=f"{d}/lexicon-us-en.txt,{d}/lexicon-zh.txt"),
            num_threads=4)))
    for v, sid in VOICES.items():
        for name, text in REPLIES.items():
            a = tts.generate(text, sid=sid, speed=1.0)
            x = resample_poly(np.array(a.samples), 2, 3)  # 24 kHz to 16 kHz
            save(f"reply_{name}_{v}", norm(trim(x)))


def save(name, x):
    sf.write(OUT / f"{name}.flac", np.clip(x, -1, 1), FS, subtype="PCM_16")
    print(f"{name}: {len(x) / FS:.2f} s")


def fit(x, seconds):
    return x[:int(seconds * FS)]


def beds(get, seconds=30):
    pause = np.zeros(int(0.35 * FS))
    # Television: a small loudspeaker (180 Hz to 7 kHz) 3 m away.
    tv = np.concatenate([p for i in TV_ROWS for p in (get(i), pause)])
    tv = sosfilt(butter(2, [180, 7000], "bandpass", fs=FS, output="sos"), tv)
    save("bed_tv", norm(fit(place(tv, (0.3, 3.5, 1.0)), seconds)))
    # Two people 2 m from the phone on different sides, taking turns, with
    # each turn overlapping the previous one by 0.3 s.
    a, b, pos = np.zeros(60 * FS), np.zeros(60 * FS), 0
    for ia, ib in zip(TALKER_A, TALKER_B):
        for buf, i in ((a, ia), (b, ib)):
            x = get(i)
            buf[pos:pos + len(x)] += x
            pos += len(x) - int(0.3 * FS)
    t = place(a, (0.8, 3.0, 1.5)) + place(b, (4.3, 2.8, 1.5))
    save("bed_talkers", norm(fit(t[:pos], seconds)))
    with zipfile.ZipFile(fetch(DEMAND_URL, "STRAFFIC_16k.zip")) as z:
        with z.open("STRAFFIC/ch01.wav") as f:
            x, _ = sf.read(f)
    save("bed_street", norm(x[60 * FS:(60 + seconds) * FS]))
    kb = np.concatenate([mono16k(fetch(FSD_URL % i, f"{i}.wav")) for i in (417549, 417548)])
    save("bed_keyboard", norm(fit(kb, seconds)))


if __name__ == "__main__":
    CACHE.mkdir(parents=True, exist_ok=True)
    OUT.mkdir(exist_ok=True)
    get = fleurs()
    for name, i in HUMAN.items():
        save(f"reply_{name}", get(i))
    replies()
    beds(get)
