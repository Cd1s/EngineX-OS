"""A needle that skips, a deck that hums, and a needle put back beside its groove (#506), in the real Engine.

    SBX_ASK=tools/az01-packer/dvs-skip-check.py tools/az01-packer/dvs-sandbox.sh <dir> serato_2a

A needle that skips some grooves moves the track by as much, however far the track is from its record at that moment: it started in the lead-in, or went to a
hot cue; also when a hand holds the record. A needle that was lifted is a new place, 10 s behind the record, also right beside the old one after a long while, and
where it hops right after it came down. And while a record stands with the needle on it, the hum of a badly earthed deck is no needle drop. Track and record are
read in the same moment.
"""
import json
import os
import time
import wave

import numpy as np
from dvs_ask import RATE, UP, ramp, steady

GROOVE = 1.8  # s
NEAR = 0.35  # s: Engine takes a moment to go there and the record goes on; on a very busy host this long, on an idle one 0.05


def hum(ask, start, end, size, hz, apart, name="/tmp/dvs-scenario.wav"):
    """On both channels of the record that ask.record() wrote, the right one behind by `apart`."""
    path = ask.root + name
    with wave.open(path) as w:
        pcm = np.frombuffer(w.readframes(w.getnframes()), "<i2").astype(float).reshape(-1, 2)
    a, b = int(start * ask.rate_in), int(end * ask.rate_in)
    t = 2 * np.pi * hz * np.arange(len(pcm[a:b])) / ask.rate_in
    pcm[a:b] += size * np.stack([np.sin(t), np.sin(t - apart)], 1)
    with wave.open(path + ".new", "wb") as w:
        w.setnchannels(2); w.setsampwidth(2); w.setframerate(RATE); w.writeframes(np.clip(np.rint(pcm), -32768, 32767).astype("<i2").tobytes())
    os.rename(path + ".new", path)


def takes(rows):
    """[needle drops so far, track - record in the middle of it, how much that moved] for every needle count, and for every jump of the track in between."""
    out = []
    for track, rec, drops, speed, _ in rows:
        if rec is None or abs(speed) < 0.5:
            continue
        apart = track - rec
        if not out or out[-1][0] != drops or abs(apart - np.median(out[-1][1][-5:])) > 0.5:
            out.append((drops, []))
        out[-1][1].append(apart)
    return [(n, float(np.median(v)), max(v) - min(v)) for n, v in out if len(v) >= 5]


def play(ask, moves, seconds, act=None, noise=None):
    ask.record("serato_2a", moves)
    if noise:
        hum(ask, *noise)
    ask.js("watch(%d)" % ask.deck)
    ask.start()
    if act:
        ask.at(act[0]); act[1]()
    ask.at(seconds)
    rows = ask.js("watchEnd()")
    ask.stop()
    with open(ask.work + "/skip-rows.jsonl", "a") as f:
        f.write(json.dumps(rows) + "\n")
    return rows


def run(ask):
    d = ask.deck
    ask.song(d, 120, 240)
    ask.seek(d, 60); time.sleep(0.3)

    rows = play(ask, [(100.0, steady(1, 1.5)), (UP, 0.6),
                      (1.5, steady(1, 6)), (7.5 - GROOVE, steady(1, 3)), (8.7 + 2 * GROOVE, steady(1, 3)), (15.3 - 3 * GROOVE, steady(1, 5)),  # 2.1, 8.1, 11.1, 14.1
                      (14.9 + GROOVE, steady(1, 3)), (UP, 1), (40.0, steady(1, 2)), (42.0 - GROOVE, steady(1, 4))], 28.5,                       # 19.1, 22.1, 23.1, 25.1
                act=(16.5, lambda: ask.seek(d, 100)))
    got = takes(rows)
    ask.say("needle drops, track - record, spread:", "; ".join("%d %.2f %.2f" % g for g in got))
    first = [g for g in got if -2.2 < g[1] < -1.3]
    ask.check(len(first) >= 4 and max(g[1] for g in first) - min(g[1] for g in first) < NEAR,
              "started in the lead-in, then one groove back, two on, three back: the track stays as far from its record (%s)" % ", ".join("%.2f" % g[1] for g in first))
    cue = [g[1] for g in got if g[1] > 50]
    ask.check(len(cue) == 2 and abs(cue[0] - cue[1]) < NEAR, "after a hot cue, one groove on: the same (%s)" % ", ".join("%.2f" % v for v in cue))
    last = [g[1] for g in got if g[0] >= got[-1][0] - 1 and g[1] < 0]
    ask.check(last and got[-1][0] - got[0][0] >= 6 and all(abs(v + 10) < NEAR for v in last), "lifted and put down at 40 s: 10 s behind the record, and after another groove back still (%s)" % ", ".join("%.2f" % v for v in last))

    stood = np.concatenate([steady(1, 5), ramp(1, 0, 0.4), steady(0, 20), ramp(0, 1, 0.4), steady(1, 4)])
    got = takes(play(ask, [(100.0, steady(1, 1.5)), (UP, 0.5), (1.5, stood)], 31.5, noise=(2.0, 31.8, 180, 100, 0.3)))
    ask.say("needle drops, track - record, spread:", "; ".join("%d %.2f %.2f" % g for g in got))
    last = [g for g in got if g[1] > -5]
    ask.check(last and last[-1] is got[-1] and max(g[1] for g in last) - min(g[1] for g in last) < 0.3 and last[0][0] == last[-1][0],
              "a record stands for 20 s, its needle on it, while the deck hums (100 Hz, -48 dBFS): no needle drop, the track goes on from there (%s)" % ", ".join("%.2f" % g[1] for g in last))

    got = takes(play(ask, [(100.0, steady(1, 1.5)), (UP, 0.5), (30.0, steady(1, 4)), (UP, 15), (34.6, steady(1, 3))], 24.0))
    ask.say("needle drops, track - record, spread:", "; ".join("%d %.2f %.2f" % g for g in got))
    ask.check(len(got) >= 2 and got[-1][0] == got[-2][0] + 1 and abs(got[-1][1] - got[-2][1]) < NEAR and abs(got[-1][1] + 10) < NEAR,
              "up for 15 s and put down 0.6 s further on: seen, the track is where the record is (%.2f, before %.2f)" % (got[-1][1], got[-2][1] if len(got) > 1 else 0))

    # A hand stops the record, the needle jumps a groove under it, and the hand lets go; then the needle is lifted, put down at 40 s and hops a groove back at once.
    stops = 1.5 + 4 + 0.03
    held = [(1.5, np.concatenate([steady(1, 4), ramp(1, 0, 0.06), steady(0, 0.5)])), (stops - GROOVE, np.concatenate([steady(0, 0.2), ramp(0, 1, 0.1), steady(1, 3)]))]
    got = takes(play(ask, [(100.0, steady(1, 1.5)), (UP, 0.6)] + held + [(UP, 0.8), (40.0, steady(1, 0.15)), (40.15 - GROOVE, steady(1, 4))], 14.6))
    ask.say("needle drops, track - record, spread:", "; ".join("%d %.2f %.2f" % g for g in got))
    first = [g[1] for g in got if g[1] > -5]
    ask.check(len(first) >= 2 and max(first) - min(first) < NEAR, "a groove skipped under a hand that holds the record: the track stays as far from its record (%s)" % ", ".join("%.2f" % v for v in first))
    ask.check(abs(got[-1][1] + 10) < NEAR, "put down at 40 s and hopped a groove back 0.15 s later: 10 s behind the record (%.2f)" % got[-1][1])
