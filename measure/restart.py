# SPDX-License-Identifier: Apache-2.0
"""How long a freshly reset model needs to agree with one that never stopped.

    python restart.py DELAY PROBE [ARG...]

DELAY is that of the model in 10 ms steps; the probe must run at 8 kHz.

Prints the difference in output level and speech probability against time since
the reset, over restarts spread through the noisy test samples.
"""
import sys
import tempfile

import numpy as np
from scipy.signal import resample_poly

import measure

HOP, SPAN = 80, 150
delay, probe = int(sys.argv[1]), sys.argv[2:]

full, cut = {}, {}
for name, meta, x, clean in measure.build():
    if meta["bed"] == "none" or clean is not None and "sentence" not in name:
        continue
    full[name] = x = measure.alaw(resample_poly(x, 1, 2))
    for s in range(100, len(x) // HOP - SPAN, 97):
        cut[f"{name}@{s}"] = x[s * HOP:(s + SPAN) * HOP]

with tempfile.TemporaryDirectory() as tmp:
    a = measure.run_probe(probe, 8000, full, tmp, delay)
    b = measure.run_probe(probe, 8000, cut, tmp, delay)


def level(x):
    # The floor of -70 dBFS keeps differences between two silences out.
    return 10 * np.log10((measure.frames(x, HOP) ** 2).mean(axis=1) + 1e-7)


dl, dp = [], []
for key, (out, vad) in b.items():
    name, s = key.split("@")
    s = int(s)
    dl.append(np.abs(level(out) - level(a[name][0][s * HOP:(s + SPAN) * HOP])))
    dp.append(np.abs(vad[:SPAN] - a[name][1][s:s + SPAN]))
dl, dp = np.array(dl), np.array(dp)
print(f"{len(dl)} restarts\n\n| ms since reset | level diff mean / p95 (dB) | probability diff mean / p95 |\n|---|---|---|")
for i in (0, 5, 10, 20, 30, 50, 75, 100, 148):
    print(f"| {(i + 1) * 10} | {dl[:, i].mean():.1f} / {np.percentile(dl[:, i], 95):.1f} "
          f"| {dp[:, i].mean():.2f} / {np.percentile(dp[:, i], 95):.2f} |")
