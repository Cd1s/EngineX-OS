"""The Stems helper on a real computer, from nothing (.github/workflows/stems-helper.yml): a stick with an Engine library, the starter that installs
what is needed, the real model, and the finished files. No test of the suites: it fetches several hundred MB.

  real_run.py stick DRIVE           a library with three songs of 15 seconds
  real_run.py check DRIVE SONGS     so many of them have Stems, and all parts together are the song
  real_run.py ask DRIVE COMMAND...  takes one away again, starts COMMAND at a keyboard and presses Enter at its question
  real_run.py twice COMMAND...      two windows at once: one installs, the other one waits for it
  real_run.py network DRIVE HOST:PORT COMMAND...  starts the helper with COMMAND and sends it two songs at once, as a unit does
  real_run.py file STEMS NUMBER     this file is the Stems of the stick's song with that number
"""
import os
from pathlib import Path
import shutil
import signal
import sqlite3
import subprocess
import sys
import tempfile
import time
import wave

UUID = '11111111-aaaa-bbbb-cccc-222222222222'
NAMES = {1: 'Se\u00f1or \u5317\u4eac.wav', 2: 'plain.wav', 3: 'a b & c (100%).wav'}


def music(seed, seconds=15, rate=44100):
    import numpy as np
    t = np.arange(seconds * rate) / rate
    g = np.random.default_rng(seed)
    beat = (t * 2.1) % 1
    kick = np.sin(2 * np.pi * 55 * beat * np.exp(-beat * 6)) * np.exp(-beat * 9)
    hat = g.standard_normal(len(t)) * np.exp(-((t * 4.2) % 1) * 25)
    bass = np.sin(2 * np.pi * 82.4 * t) * 0.6
    pad = sum(np.sin(2 * np.pi * f * t + 0.3 * np.sin(2 * np.pi * 5 * t)) for f in (330, 415, 494)) / 3
    x = 0.4 * kick + 0.05 * hat + 0.2 * bass + 0.25 * pad
    return np.stack([x, x * 0.9 + 0.02 * g.standard_normal(len(t))]).astype(np.float32)


def stick(root):
    import numpy as np
    root = Path(root)
    (root / 'Engine Library' / 'Database2').mkdir(parents=True)
    (root / 'Music').mkdir()
    here = Path(tempfile.mkdtemp()) / 'm.db'  # written here and copied: a Mac refused SQLite's journal on a drive it had just met
    db = sqlite3.connect(here)
    db.executescript('''CREATE TABLE Information (id INTEGER PRIMARY KEY, uuid TEXT);
CREATE TABLE Track (id INTEGER PRIMARY KEY, length INTEGER, path TEXT, filename TEXT, title TEXT, artist TEXT, streamingSource TEXT, uri TEXT, dateAdded INTEGER,
                    originDatabaseUuid TEXT, originTrackId INTEGER);''')
    db.execute('INSERT INTO Information VALUES (1, ?)', (UUID,))
    for i, name in NAMES.items():
        x = (music(i) * 30000).clip(-32768, 32767).astype('<i2')
        with wave.open(str(root / 'Music' / name), 'wb') as w:
            w.setnchannels(2)
            w.setsampwidth(2)
            w.setframerate(44100)
            w.writeframes(x.T.tobytes())
        db.execute('INSERT INTO Track VALUES (?, 15, ?, ?, ?, ?, NULL, NULL, ?, NULL, NULL)', (i, '../Music/' + name, name, name[:-4], 'Artist', i))
    db.commit()
    db.close()
    shutil.copyfile(here, root / 'Engine Library' / 'Database2' / 'm.db')
    print('stick:', sorted(os.listdir(root / 'Music')))


def measure(path, seed):
    """A finished file against the song it was made from: our packets, eight channels, and all parts together are the song."""
    import av
    import numpy as np
    out = []
    with av.open(str(path), format='mp4') as c:  # closed again: Windows does not delete an open file
        s = c.streams.audio[0]
        dec = av.CodecContext.create('aac', 'r')
        dec.extradata = s.codec_context.extradata
        for pkt in c.demux(s):
            b = bytes(pkt)
            if not b:
                continue
            assert b[:16] == b'EngineX plain 1\0', b[:16]
            out += [f.to_ndarray() for f in dec.decode(av.Packet(b[16:]))]
    got = np.concatenate(out, 1)
    song = music(int(seed))
    got = got[:, 1024:1024 + song.shape[1]]
    n = min(got.shape[1], song.shape[1])
    both = got[0::2, :n].sum(0), got[1::2, :n].sum(0)
    rest = np.sqrt(np.mean((np.stack(both) - song[:, :n] * 30000 / 32768) ** 2)) / np.sqrt(np.mean(song ** 2))
    each = [round(float(np.sqrt(np.mean(got[k:k + 2] ** 2))), 4) for k in range(0, 8, 2)]
    print('%s: %d channels, %.2f s, all parts together against the song: %.1f dB, each part %s' % (os.path.basename(path), got.shape[0], n / 44100, 20 * np.log10(rest), each))
    assert got.shape[0] == 8 and abs(n - song.shape[1]) < 3000 and rest < 0.2 and sum(e > 0.001 for e in each) >= 2


def check(root, wanted):
    ours = Path(root) / 'Engine Library' / '.enginex' / 'stems'
    print(sorted(os.listdir(ours)))
    for line in (ours / 'made.tsv').read_text().splitlines():
        print('  ', line)
    good = 0
    for i in NAMES:
        p = ours / ('%d %s.stems' % (i, UUID))
        if not p.exists():
            print(p.name, 'is not there')
            continue
        measure(p, i)
        good += 1
    assert good == int(wanted), good
    print('CHECK OK:', good, 'songs')


def ask(root, *command):
    """Somebody sits at the keyboard: one song has no Stems; the question comes, Enter is pressed."""
    (Path(root) / 'Engine Library' / '.enginex' / 'stems' / ('2 %s.stems' % UUID)).unlink()
    if os.name == 'nt':
        import winpty
        p = winpty.PtyProcess.spawn(list(command), dimensions=(50, 200))
        read, write = (lambda: p.read(4096)), p.write
        alive = p.isalive
    else:
        import pexpect
        q = pexpect.spawn(command[0], list(command[1:]), encoding='utf-8', timeout=900, dimensions=(50, 200))
        read, write, alive = (lambda: q.read_nonblocking(4096, 900)), q.send, q.isalive
    seen, sent, end = '', False, time.time() + 1200
    try:
        while time.time() < end:
            seen += read()
            if not sent and 'Choose [1]:' in seen:
                sent = True
                time.sleep(1)
                write('\r')
            if 'Eject the drive' in seen or 'Press Enter to close' in seen:
                break
    except Exception as e:
        print('ended:', type(e).__name__, e)
    print(seen[-3000:])
    assert sent and '1 song made' in seen, (sent, seen[-500:])
    print('ASK OK')


def twice(*command):
    with tempfile.TemporaryDirectory() as d:
        logs = [open(os.path.join(d, str(i)), 'w+b') for i in range(2)]
        for p in [subprocess.Popen(command, stdin=subprocess.DEVNULL, stdout=f, stderr=subprocess.STDOUT) for f in logs]:
            assert p.wait(1800) == 0, p.returncode
        said = []
        for f in logs:
            f.seek(0)
            said.append(f.read().decode('utf-8', 'replace'))
            f.close()
            print('--- one window:\n' + said[-1][-4000:])
    assert sorted('another window' in t for t in said) == [False, True] and all('without Stems' in t for t in said)
    print('TWICE OK')


def network(root, address, *command):
    """COMMAND is the helper in its network way. A unit sends it two songs at the same moment and gets the Stems of both."""
    here = Path(__file__).resolve().parent
    with tempfile.TemporaryDirectory() as d:
        log = open(os.path.join(d, 'helper.txt'), 'w+b')
        helper = subprocess.Popen(command, stdin=subprocess.DEVNULL, stdout=log, stderr=subprocess.STDOUT, start_new_session=os.name != 'nt')
        try:
            sent = []
            for i in (1, 2):
                out = os.path.join(d, '%d.stems' % i)
                sent.append((i, out, subprocess.Popen([sys.executable, str(here / 'real_song.py'), address, str(Path(root) / 'Music' / NAMES[i]), out, '--wait', '600'])))
            for i, out, p in sent:
                assert p.wait(1200) == 0, (NAMES[i], p.returncode)
                measure(out, i)
        finally:
            if os.name == 'nt':
                subprocess.run(['taskkill', '/F', '/T', '/PID', str(helper.pid)], capture_output=True)
            else:
                os.killpg(helper.pid, signal.SIGTERM)
            helper.wait(60)
            log.seek(0)
            print('--- the helper:\n' + log.read().decode('utf-8', 'replace')[-4000:])
            log.close()
    print('NETWORK OK')


if __name__ == '__main__':
    {'stick': stick, 'check': check, 'ask': ask, 'twice': twice, 'file': measure, 'network': network}[sys.argv[1]](*sys.argv[2:])
