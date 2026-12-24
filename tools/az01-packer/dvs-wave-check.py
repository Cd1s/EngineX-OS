"""How wide are the beats of a deck that a control record drives (#506: "the scrolling waveform is stretched by the deck's fader, not by the record")? In the
real Engine, read from its own picture.

    SBX_ASK=tools/az01-packer/dvs-wave-check.py tools/az01-packer/dvs-sandbox.sh <dir> serato_2a

Engine draws the beats of a deck closer together the faster its fader makes it, so two decks in step show them equally far apart. With a record that has to be
the record's speed; the moment the record lets go, the fader's again.
"""
import struct
import time
import zlib

from dvs_ask import steady

WAVE = "named('Deck_Waveform').filter(o => deckOf(o) === %d && o.visible)[0]"


def bars(path):
    """Where the first line of the picture has the red mark of a bar's first beat."""
    data, i, packed = open(path, "rb").read(), 8, b""
    while i < len(data):
        n, kind = struct.unpack(">I4s", data[i:i + 8])
        body = data[i + 8:i + 8 + n]
        if kind == b"IHDR":
            width, _, _, colour = struct.unpack(">IIBB", body[:10])
        elif kind == b"IDAT":
            packed += body
        i += 12 + n
    raw, c = zlib.decompress(packed), {2: 3, 6: 4}[colour]
    size, before = width * c, bytearray(width * c)
    for y in range(3):
        kind, line = raw[y * (size + 1)], bytearray(raw[y * (size + 1) + 1:(y + 1) * (size + 1)])
        for k in range(size):
            a, b, q = line[k - c] if k >= c else 0, before[k], before[k - c] if k >= c else 0
            near = min(((abs(b - q), 0, a), (abs(a - q), 1, b), (abs(a + b - 2 * q), 2, q)))[2]
            line[k] = (line[k] + (0, a, b, (a + b) // 2, near)[kind]) & 255
        before = line
    groups = []
    for x in (x for x in range(width) if line[x * c] > 200 and line[x * c + 1] < 130 and line[x * c + 2] < 130):
        if groups and x - groups[-1][-1] <= 2:
            groups[-1].append(x)
        else:
            groups.append([x])
    return [sum(g) / len(g) for g in groups if len(g) >= 3]


def run(ask):
    d, shot = ask.deck, "/tmp/dvs-wave.png"
    wave = WAVE % d
    ask.song(d, 120, 240)
    ask.seek(d, 60); time.sleep(0.3)

    def fader(percent):  # range 8 %: 0 .. 1
        ask.js('tr("/Engine/Deck%d/Speed").unnormalized = %f' % (d, 0.5 + percent / 16)); time.sleep(0.4)

    def look(name, speed):
        ask.js("(function () { probe.fz = 0; %s.grabToImage(function (r) { probe.fz = r.saveToFile('%s') ? 1 : 2 }); return 1 })()" % (wave, shot))
        ask.until("probe.fz", 5, 0.05)
        x = bars(ask.root + shot)
        wide = (x[-1] - x[0]) / (len(x) - 1)
        if speed is None:
            return wide
        want = look.stock / speed
        ask.check(abs(wide / want - 1) < 0.006, "%-46s a bar is %.1f points wide, %.1f wanted" % (name, wide, want))

    fader(0); look.stock = look("", None)
    look("no record, fader at 0", 1.0)
    fader(4); look("no record, fader at +4 %", 1.04)

    ask.record("serato_2a", [(100.0, steady(1.08, 12)), (112.96, steady(0, 1.6)), (112.96, steady(0.95, 11))]); ask.start()
    ask.at(9.0); look("record at +8 %, fader at +4 %", 1.08)
    fader(-4); look("the fader is moved to -4 %: the record counts", 1.08)
    ask.at(12.7); look("a hand holds the record", 1.08)
    ask.at(22.5); look("record at -5 %, fader at -4 %", 0.95)
    ask.stop(3.0)
    ask.check(not ask.state(d)["held"], "the record has let go")
    look("the record has let go, fader at -4 %", 0.96)
