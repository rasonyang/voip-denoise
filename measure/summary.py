# SPDX-License-Identifier: Apache-2.0
"""Print results/samples.csv as the Markdown tables kept in results/summary.md."""
import collections
import csv
import pathlib
import statistics

ROWS = list(csv.DictReader(open(pathlib.Path(__file__).resolve().parent / "results/samples.csv")))
BEDS = [("none", "far")] + [(b, g) for b in ("tv", "talkers", "street", "keyboard")
                            for g in ("far", "loud")]
CHAINS = list(dict.fromkeys(r["chain"] for r in ROWS))


def table(head, body):
    print("|" + "|".join(head) + "|")
    print("|" + "---|" * len(head))
    for row in body:
        print("|" + "|".join(str(c) for c in row) + "|")
    print()


def label(bed, gain):
    return "quiet room" if bed == "none" else f"{bed}, {gain}"


def total(rows, key):
    return sum(float(r[key]) for r in rows) if rows[0][key] else None


def mean(rows, key, digits=0):
    return round(statistics.mean(float(r[key]) for r in rows), digits or None)


print("# Summary of samples.csv\n\nWritten by `python summary.py`; do not edit.\n")
print("## Beds alone\n\nLevel in dBFS before and after, speech probability per 10 ms frame, and turns")
print("reported by the two stand-in server VADs in 29 s.\n")
for inp in ("8k-alaw", "8k-ulaw", "16k"):
    print(f"### Input {inp}\n")
    raw = {(r["bed"], r["bed_level"]): r for r in ROWS if r["chain"] == f"{inp}/raw" and not r["reply"]}
    body = []
    for b in BEDS:
        for r in ROWS:
            if r["reply"] or (r["bed"], r["bed_level"]) != b or not r["chain"].startswith(inp + "/"):
                continue
            body.append([label(*b), r["chain"].split("/")[1], raw[b]["bed_db"], r["bed_db"],
                         r["bed_p10"], r["bed_p50"], r["bed_p90"], r["bed_run50_ms"],
                         r["bed_run90_ms"], r["bed_energy_turns"], r["bed_silero_turns"]])
    table(["bed", "chain", "before", "after", "p10", "p50", "p90", "longest >= 0.5 (ms)",
           "longest >= 0.9 (ms)", "energy turns", "Silero turns"], body)

print("## Replies over beds, 8 kHz A-law\n\nFourteen replies per line. Clipped: at least 40 ms of the first 200 ms of the")
print("reply attenuated by more than 10 dB. Lost: share of all active reply frames")
print("attenuated by more than 10 dB. Gate: replies whose probability stays at or over")
print("0.9 for 100 ms.\n")
groups = collections.defaultdict(list)
for r in ROWS:
    if r["reply"] and r["chain"].startswith("8k-alaw/"):
        groups[r["bed"], r["bed_level"], r["reply_level"], r["chain"].split("/")[1]].append(r)
body = []
for b in BEDS:
    for lv in ("normal", "low"):
        for c in CHAINS:
            g = groups.get((*b, lv, c.split("/")[1])) if c.startswith("8k-alaw/") else None
            if not g:
                continue
            gate = sum(int(r["reply_run90_ms"]) >= 100 for r in g) if g[0]["reply_run90_ms"] else ""
            n = [int(total(g, k)) if g[0][k] else "" for k in ("asr_ok", "reply_energy", "reply_silero")]
            body.append([label(*b), lv, c.split("/")[1], int(total(g, "clipped")),
                         mean(g, "first_lost_ms"), f"{100 * mean(g, 'reply_lost', 3):.0f}%",
                         gate, *n])
table(["bed", "reply", "chain", "clipped", "first 200 ms: lost ms", "lost", "gate",
       "recognised", "energy VAD on", "Silero on"], body)

print("## Lead-ins, 8 kHz A-law\n\nThe 2 s of bed before each reply, without the first second for the gate: in how many")
print("a turn starts too early, by each stand-in server VAD, and by a gate that opens after")
print("100 ms at or over a probability of 0.9. Then the replies that open this gate, and how")
print("long after their first active frame: median, 95th percentile, maximum in ms.\n")
body = []
for beds in (("none",), ("tv", "talkers"), ("street", "keyboard")):
    for c in CHAINS:
        g = [r for r in ROWS if r["chain"] == c and r["reply"] and r["bed"] in beds]
        if not c.startswith("8k-alaw/"):
            continue
        cells = [sum(int(r[k]) > 0 for r in g) if g[0][k] else "" for k in ("bed_energy_turns", "bed_silero_turns")]
        cells += [sum(int(r[k]) >= 100 for r in g) if g[0][k] else "" for k in ("bed_run90_ms", "reply_run90_ms")]
        late = sorted(int(r["gate_opens_ms"]) for r in g if r["gate_opens_ms"])
        cells.append(f"{late[len(late) // 2]}, {late[len(late) * 95 // 100]}, {late[-1]}" if late else "")
        body.append([" and ".join(beds).replace("none", "quiet room"), c.split("/")[1], len(g), *cells])
table(["bed", "chain", "samples", "energy", "Silero", "gate", "gate on reply", "opens after"], body)

print("## Clipped first syllables by reply\n\nSpeech beds are tv and talkers, noise beds are street and keyboard; both levels")
print("of bed and reply together.\n")
kinds = {"haode": "好的", "buxuyao": "不需要", "sentence": "sentence (synthetic)", "human": "sentence (human)"}
body = []
for k, text in kinds.items():
    for c in CHAINS:
        if not c.startswith("8k-alaw/"):
            continue
        cells = []
        for beds in (("none",), ("tv", "talkers"), ("street", "keyboard")):
            g = [r for r in ROWS if r["chain"] == c and r["reply"].startswith(k) and r["bed"] in beds]
            cells.append(f"{int(total(g, 'clipped'))}/{len(g)}")
        body.append([text, c.split("/")[1], *cells])
table(["reply", "chain", "quiet room", "speech beds", "noise beds"], body)
