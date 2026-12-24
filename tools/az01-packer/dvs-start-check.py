"""A needle put down on the record (#506), in the real Engine: the lead-in is the start of the track, and the first beat can be scrubbed there.

    SBX_ASK=tools/az01-packer/dvs-start-check.py tools/az01-packer/dvs-sandbox.sh <dir> serato_2a

One record, put down in five places, with a hand on it in between. Looked at is where the track is against where the record is, both read in the same moment:
between two needle drops that must not change, however busy the host.
"""
import time

import numpy as np
from dvs_ask import RATE, UP, ramp, steady

LEAD = 10.0  # s of a control vinyl before the track begins


def run(ask):
    d = ask.deck
    ask.song(d, 120)
    ask.seek(d, 60); time.sleep(0.3)
    t = np.arange(RATE) / RATE
    ask.record("serato_2a", [
        (100.0, steady(1, 3)), (UP, 1),                                                                      # 0
        (1.0, steady(1, 2)), (UP, 1),                                                                        # 4: the outside edge
        (6.0, np.concatenate([steady(1, 0.3), steady(0, 0.9), 0.9 * np.sin(2 * np.pi * 4 * t), steady(1, 1),   # 7: in the lead-in, held, scrubbed, 1 s on
                              steady(-1, 3), steady(0, 0.3), steady(1, 3), steady(0, 0.5)])), (UP, 1),       # 10.2: 3 s back over the start, and on again
        (40.0, steady(1, 2)), (UP, 1),                                                                       # 18
        (26.0, np.concatenate([steady(1, 1.5), ramp(1, -4, 0.15), steady(-4, 4.5), ramp(-4, 1, 0.15), steady(1, 3)])), (UP, 1)])  # 21; spun back 22.5 to 27.3
    ask.js("watch(%d)" % d)
    ask.start(); ask.at(30.2)
    rows = ask.js("watchEnd()")  # [track, record or null, needle drops, speed]
    ask.stop()
    n = rows[0][2]  # what this decoder has counted before
    if rows and any(r[1] is not None and r[1] > 90 for r in rows if r[2] > n):
        n += 1  # the last take's record stood somewhere else: its first place here is a needle drop as well

    def apart(drops, fast=1.5):
        return [r[0] - r[1] for r in rows if r[2] == n + drops and r[1] is not None and abs(r[3]) < fast]

    def told(v):
        return "%d readings, middle %.2f, %.2f to %.2f" % (len(v), np.median(v), min(v), max(v)) if v else "no reading"
    # 0.35 s: how late a very busy host (load 20 on 4 CPUs) carries a needle drop to the deck; about 0.05 s on an idle one
    for drops, want, name in ((0, -40.0, "the first record starts where the deck stands"),
                              (1, -1.1, "needle at the outside edge, 1 s: the track goes to its start"),
                              (2, -6.1, "needle at 6 s, held, scrubbed, 1 s on, 3 s back over the start, 3 s on: the track stays with it"),
                              (3, -LEAD, "needle at 40 s: the track is %d s behind" % LEAD),
                              (4, -LEAD, "needle at 26 s, spun back by hand to 8.6 s and on: the same, no jump to the start")):
        v = apart(drops)
        if drops == 0 and n > rows[0][2]:
            continue
        ask.check(len(v) >= 3 and abs(np.median(v) - want) < (0.9 if drops == 0 else 0.35) and np.mean(np.abs(np.array(v) - np.median(v)) < 0.35) > 0.8, "%s (track - record: %s; should be %.1f)" % (name, told(v), want))
    ask.check(rows[-1][2] == n + 4, "needle drops counted: %d of 4, a hand on the record is none" % (rows[-1][2] - n))
    inside = [r[0] for r in rows if r[2] == n + 2]
    ask.check(inside and -2.5 < min(inside) < -1.0, "turned back 3 s from 1.2 s, the track goes to %.2f s, before its start" % (min(inside) if inside else 0))
    ask.js('tr("/Engine/Deck%d/Track/SetSongPosition").value = -5000 / ms(%d, "TrackLength")' % (d, d)); time.sleep(0.5)
    ask.say("Engine asked for 5 s before the start: the deck stands at %.2f s" % (ask.js('ms(%d, "TrackPosition")' % d) / 1000))
