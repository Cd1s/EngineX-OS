#!/usr/bin/env python3
"""pick-host: survey the allowed build hosts and name the least busy one for a kind of job.

  tools/dev/pick-host                       survey of every host, plus the winner for each kind
  tools/dev/pick-host --kind image          survey, then `picked: <host>` (exit 1 when no host qualifies)
  tools/dev/pick-host --kind go-race -q     only the alias, for scripts: host=$(tools/dev/pick-host --kind armhf -q)
  tools/dev/pick-host --json                machine-readable survey

Kinds (what a host must have, which lock the job takes):
  go-race   pure Go tests (`go test -race`): an ARM host with Go; no lock (plain unit tests need none). An x86 host
            only with --x86-ok: three pkg/webui tests depend on the host (socket buffer sizes, a LAN address) and
            fail on the x86 host measured on 2026-11-29 (handbook 5.7); the other packages passed there
  armhf     armhf-native tests and Engine sandboxes: aarch64 + enginex-run; `enginex-run sandbox` (shared, 3 slots)
  twin      the shadow twin: aarch64 + enginex-run + its cached base image or the firmware lab; `enginex-run sandbox`
  image     image builds, the release gate, replays, timing tests: aarch64 + gcc 14 + the firmware lab;
            `enginex-run exclusive` (the host runs the job alone)

Hosts: --hosts a,b,c, else ENGINEX_BUILD_HOSTS (environment, else ~/.config/enginex/dev.env). The list is yours to
keep: the aliases never go into this repository, and the list must not hold a host that may not run EngineX work.
Every probe is one read-only `sshctl run` (no lock taken, nothing written). A host that fails to answer (timeout,
host-key mismatch, authentication) is listed with the reason and never picked; this tool does not retry or repair it.

Score (lower wins): 10 per job queued ahead on the lock the kind uses, plus 3 per unit of load per core
((load1 + load5) / 2 / cores), plus 1 when the disk is within twice the kind's minimum. Without a lock a running
exclusive job still counts 0.4 (do not disturb its timing). A holder whose process is gone is listed as such: the
lock survives in an inherited descriptor, and it still blocks.
"""
import argparse
import concurrent.futures
import json
import os
import re
import shlex
import shutil
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
LOCK_DIR = '/var/lock'
SLOTS = 3          # default ENGINEX_SLOTS of enginex-run
MASK = re.compile(r'(?i)\b((?:[\w-]*(?:token|secret|passw(?:or)?d|apikey|api-key|key))=)\S+')

KINDS = {
    'go-race': dict(arch=None, need=('go',), lock=None, min_free=4,
                    about='pure Go tests, an ARM host with Go (x86 with --x86-ok), no lock'),
    'armhf': dict(arch='aarch64', need=('enginex_run',), lock='sandbox', min_free=5,
                  about='armhf-native tests and sandboxes, enginex-run sandbox'),
    'twin': dict(arch='aarch64', need=('enginex_run', 'twin|lab_fw'), lock='sandbox', min_free=8,
                 about='shadow twin (cached base image, or unpacks it from the lab), enginex-run sandbox'),
    'image': dict(arch='aarch64', need=('enginex_run', 'gcc14', 'lab_fw'), lock='exclusive', min_free=20,
                  about='image builds, gate, replays, timing tests, enginex-run exclusive'),
}

# One read-only sh script per host (dash-safe). Output: key=value lines and `lock=name|state|rw|pid|etimes args`.
PROBE = r'''
[ -r /etc/profile.d/buildtools.sh ] && . /etc/profile.d/buildtools.sh
echo "arch=$(uname -m)"
echo "cores=$(nproc)"
echo "load=$(cut -d' ' -f1-3 /proc/loadavg)"
echo "mem_mb=$(awk '/MemAvailable/{print int($2/1024)}' /proc/meminfo)"
for p in /root/build /tmp; do
  df -P "$p" 2>/dev/null | awk -v p="$p" 'NR==2{gsub("%","",$5); print "disk" (p=="/tmp"?"_tmp":"_build") "=" int($4/1048576) ":" $5}'
done
echo "gcc=$(gcc -dumpversion 2>/dev/null)"
echo "go=$(go env GOVERSION 2>/dev/null)"
[ -x /usr/local/bin/enginex-run ] && echo "enginex_run=1"
[ -f @TWIN@ ] && echo "twin=1"
[ -d @LAB@/fw-5.3.0 ] && echo "lab_fw=1"
dev_id() {
  [ -e "$1" ] || return 1
  d=$(stat -L -c %d "$1"); i=$(stat -L -c %i "$1")
  printf '%02x:%02x:%s' $(( (d >> 8) & 4095 )) $(( (d & 255) | ((d >> 12) & 1048320) )) "$i"
}
for n in heavy turnstile slot1 slot2 slot3; do
  id=$(dev_id "/var/lock/enginex-$n.lock") || continue
  awk -v id="$id" -v n="$n" '{ s = ($2 == "->") ? 1 : 0; if ($(6 + s) == id) print n, (s ? "wait" : "held"), $(4 + s), $(5 + s) }' /proc/locks
done | while read -r name state rw pid; do
  info=$(ps -o etimes= -o args= -p "$pid" 2>/dev/null | head -n 1 | cut -c1-200)
  echo "lock=$name|$state|$rw|$pid|${info:-gone}"
done
@EXTRA@
exit 0
'''

ERROR_WORDS = {'dial_timeout': 'timeout', 'host_key_mismatch': 'host-key mismatch', 'auth_failed': 'authentication failed'}


def load_env_file():
    path = os.environ.get('ENGINEX_DEV_ENV', os.path.expanduser('~/.config/enginex/dev.env'))
    if os.path.isfile(path):
        with open(path) as fh:
            for line in fh:
                m = re.match(r'\s*(?:export\s+)?(\w+)=(.*?)\s*$', line)
                if m and m.group(1) not in os.environ:
                    os.environ[m.group(1)] = m.group(2).strip('\'"')


def mask(text):
    return MASK.sub(r'\1***', text)


def parse_probe(out):
    """Probe output -> facts dict. Unknown lines are ignored; a missing key stays missing."""
    f = {'locks': [], 'extra': set()}
    for line in out.splitlines():
        if line.startswith('x:') and line.endswith('=1'):
            f['extra'].add(line[2:-2])
        elif line.startswith('lock='):
            parts = line[5:].split('|', 4)
            if len(parts) == 5:
                name, state, rw, pid, info = parts
                age, _, args = info.strip().partition(' ')
                gone = info.strip() == 'gone'
                f['locks'].append({'name': name, 'state': state, 'rw': rw.upper(), 'pid': pid, 'gone': gone,
                                   'age': int(age) if age.isdigit() else None,
                                   'cmd': '' if gone else mask(args.strip())[:110]})
        elif '=' in line:
            k, v = line.split('=', 1)
            f[k.strip()] = v.strip()
    try:
        l1, l5, l15 = (float(x) for x in f.get('load', '').split())
        f['load'] = (l1, l5, l15)
    except ValueError:
        f['load'] = None
    for k in ('cores', 'mem_mb'):
        f[k] = int(f[k]) if str(f.get(k, '')).isdigit() else None
    for k in ('disk_build', 'disk_tmp'):
        m = re.match(r'(\d+):(\d+)$', f.get(k, ''))
        f[k] = (int(m.group(1)), int(m.group(2))) if m else None
    for k in ('enginex_run', 'twin', 'lab_fw'):
        f[k] = f.get(k) == '1'
    f['gcc14'] = f.get('gcc', '').split('.')[0] == '14'
    f['go'] = f.get('go', '').replace('go', '', 1) if f.get('go', '').startswith('go') else ''
    return f


def queue_counts(facts):
    """Jobs on the heavy lock: exclusive (held or waiting, plus whoever waits on the turnstile) and sandbox holders."""
    ex, sb = set(), set()
    for lk in facts['locks']:
        if lk['name'] == 'heavy':
            (sb if (lk['state'] == 'held' and lk['rw'] == 'READ') else ex).add(lk['pid'])
        elif lk['name'] == 'turnstile' and lk['state'] == 'wait':
            ex.add(lk['pid'])
    return len(ex), len(sb)


def evaluate(facts, kind, lock=False, want=(), x86_ok=False):
    """(score, why-not): score is None when the host cannot run this kind.

    lock: None, 'sandbox' or 'exclusive' replaces the kind's own lock (a caller that runs the job one way or the other);
    want: extra probe names (see probe_script) the host must have;
    x86_ok: a kind without an arch of its own (go-race) also takes an x86 host.
    """
    k = dict(KINDS[kind])
    if lock is not False:
        k['lock'] = lock
    if k['arch'] and facts.get('arch') != k['arch']:
        return None, 'not %s (%s)' % (k['arch'], facts.get('arch'))
    if kind == 'go-race' and facts.get('arch') != 'aarch64' and not x86_ok:
        return None, 'x86: only with --x86-ok (three pkg/webui tests depend on the host)'
    names = {'go': 'Go', 'enginex_run': 'enginex-run (never run unlocked)', 'twin': 'cached twin base image',
             'gcc14': 'gcc 14', 'lab_fw': 'firmware lab (fw-5.3.0)'}
    for need in k['need']:
        if not any(facts.get(n) for n in need.split('|')):
            return None, 'no ' + ' or '.join(names[n] for n in need.split('|'))
    missing = [n for n in want if n not in facts.get('extra', ())]
    if missing:
        return None, 'no ' + ', '.join(missing)
    free = facts['disk_build'][0] if facts.get('disk_build') else None
    if free is not None and free < k['min_free']:
        return None, 'disk: %d GB free, needs %d' % (free, k['min_free'])
    if facts.get('load') is None or not facts.get('cores'):
        return None, 'load unreadable'
    ex, sb = queue_counts(facts)
    if k['lock'] == 'exclusive':
        ahead = float(ex + sb)
    elif k['lock'] == 'sandbox':
        ahead = float(ex + max(0, sb - (SLOTS - 1)))
    else:
        ahead = 0.4 * ex
    load = (facts['load'][0] + facts['load'][1]) / 2 / facts['cores']
    score = 10 * ahead + 3 * load
    if free is not None and free < 2 * k['min_free']:
        score += 1
    return round(score, 2), ''


def classify_error(stderr):
    m = re.search(r'error=(\w+)', stderr or '')
    if m:
        return ERROR_WORDS.get(m.group(1), m.group(1))
    lines = [x for x in (stderr or '').splitlines() if x.strip() and not x.startswith('ssm: warning')]
    return lines[-1].strip()[:80] if lines else 'no answer'


def default_lab():
    """The firmware lab on the hosts: $ENGINEX_LAB, else the path the migration file names (the one place the old
    directory name may stay); empty when the checkout does not carry it (then no host counts as having the lab)."""
    if os.environ.get('ENGINEX_LAB'):
        return os.environ['ENGINEX_LAB']
    try:
        with open(os.path.join(HERE, '..', '..', 'rootfs-overlay', 'usr', 'libexec', 'enginex-migration')) as fh:
            m = re.search(r"^legacy_lab='([^']+)'", fh.read(), re.M)
        return m.group(1) if m else ''
    except OSError:
        return ''


def probe_script(extra=None):
    """The probe with the twin image and lab paths (ENGINEX_TWIN_BASE, ENGINEX_LAB) filled in, quoted.

    extra: {name: sh test}; a test that succeeds on the host makes `name` appear in facts['extra'] (the caller's own
    needs, e.g. one firmware file of the lab). The tests are the caller's code, not user input.
    """
    twin = os.environ.get('ENGINEX_TWIN_BASE', '/var/tmp/shadow-twin/base/image/rootfs.ext2')
    lab = default_lab()
    script = PROBE.replace('@TWIN@', shlex.quote(twin)).replace('@LAB@', shlex.quote(lab))
    tests = ''.join('if %s; then echo %s; fi\n' % (test, shlex.quote('x:%s=1' % name)) for name, test in sorted((extra or {}).items()))
    return script.replace('@EXTRA@\n', tests)


def probe_host(host, sshctl, timeout=20, extra=None):
    cmd = [sshctl, 'run', host, '--no-stdin', '--timeout', '%ds' % timeout, '--argv', 'sh', '-c', probe_script(extra)]
    try:
        p = subprocess.run(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, universal_newlines=True,
                           timeout=timeout + 20)
    except (OSError, subprocess.TimeoutExpired) as e:
        return {'host': host, 'error': 'timeout' if isinstance(e, subprocess.TimeoutExpired) else str(e)}
    facts = parse_probe(p.stdout)
    if p.returncode != 0 or facts.get('arch') is None:
        return {'host': host, 'error': classify_error(p.stderr)}
    facts['host'] = host
    return facts


def survey(hosts, sshctl, extra=None, x86_ok=False):
    with concurrent.futures.ThreadPoolExecutor(max_workers=max(1, len(hosts))) as ex:
        results = list(ex.map(lambda h: probe_host(h, sshctl, extra=extra), hosts))
    for r in results:
        r['scores'] = {}
        for kind in KINDS:
            r['scores'][kind] = (None, r['error']) if 'error' in r else evaluate(r, kind, x86_ok=x86_ok)
    return results


def pick(results, kind):
    ok = [(r['scores'][kind][0], r['host']) for r in results if r['scores'][kind][0] is not None]
    return min(ok)[1] if ok else None


def describe_locks(r):
    """Lines about who holds or waits for the heavy lock, the turnstile and the slots."""
    lines = []
    for lk in sorted(r['locks'], key=lambda x: (x['name'], x['state'] != 'held')):
        if lk['name'].startswith('slot') and lk['state'] == 'held':
            continue  # a slot is held by the same job that holds heavy READ
        who = 'pid %s%s' % (lk['pid'], ' (process gone, descriptor inherited)' if lk['gone'] else
                            ' %ss `%s`' % (lk['age'], lk['cmd']))
        what = {'turnstile': 'the turnstile', 'heavy': 'the heavy lock (%s)' % ('exclusive' if lk['rw'] == 'WRITE' else 'sandbox')}
        lines.append('%s %s %s' % (who, 'holds' if lk['state'] == 'held' else 'waits for', what.get(lk['name'], lk['name'])))
    return lines


def render(results, only_kind=None):
    out = []
    for r in results:
        if 'error' in r:
            out.append('%-22s UNREACHABLE: %s (not touched, not retried)' % (r['host'], r['error']))
            continue
        l = r['load']
        disk = lambda d: ('%d GB free (%d%% used)' % d) if d else '?'
        ex, sb = queue_counts(r)
        out.append('%-22s %s %dc  load %.1f/%.1f/%.1f (%.2f per core)  mem %.1f GB  build disk %s  /tmp %s' % (
            r['host'], r['arch'], r['cores'], l[0], l[1], l[2], (l[0] + l[1]) / 2 / r['cores'],
            (r['mem_mb'] or 0) / 1024.0, disk(r['disk_build']), disk(r['disk_tmp'])))
        out.append('%-22s gcc %s  go %s  enginex-run %s  twin %s  lab %s  lock: %d exclusive job(s), %d sandbox job(s)' % (
            '', r.get('gcc') or '-', r['go'] or '-', 'yes' if r['enginex_run'] else 'NO', 'yes' if r['twin'] else 'no',
            'yes' if r['lab_fw'] else 'no', ex, sb))
        for line in describe_locks(r):
            out.append('%-22s   %s' % ('', line))
    out.append('')
    for kind in ([only_kind] if only_kind else list(KINDS)):
        ranked = sorted((r['scores'][kind][0], r['host']) for r in results if r['scores'][kind][0] is not None)
        no = ['%s: %s' % (r['host'], r['scores'][kind][1]) for r in results if r['scores'][kind][0] is None]
        out.append('%-8s -> %s%s' % (kind, ranked[0][1] if ranked else 'NONE',
                                     ('   scores ' + ', '.join('%s %.1f' % (h, s) for s, h in ranked)) if ranked else ''))
        if no:
            out.append('%-8s    out: %s' % ('', '; '.join(no)))
    return '\n'.join(out)


def main(argv=None):
    ap = argparse.ArgumentParser(description='Survey the build hosts and pick the least busy one for a job kind.')
    ap.add_argument('--kind', choices=sorted(KINDS), help='print `picked: <host>` for this kind (exit 1 if none)')
    ap.add_argument('--hosts', help='comma-separated aliases (default: ENGINEX_BUILD_HOSTS)')
    ap.add_argument('-q', '--quiet', action='store_true', help='with --kind: print only the alias')
    ap.add_argument('--json', action='store_true', help='print the survey as JSON')
    ap.add_argument('--x86-ok', action='store_true', help='let go-race take an x86 host (see the kind list above)')
    a = ap.parse_args(argv)
    if a.quiet and not a.kind:
        ap.error('--quiet needs --kind')
    load_env_file()
    hosts = [h for h in re.split(r'[,\s]+', a.hosts or os.environ.get('ENGINEX_BUILD_HOSTS', '')) if h]
    if not hosts:
        print('pick-host: no hosts (--hosts, or ENGINEX_BUILD_HOSTS in the environment or ~/.config/enginex/dev.env)',
              file=sys.stderr)
        return 2
    sshctl = os.environ.get('SSHCTL') or shutil.which('sshctl')
    if not sshctl:
        print('pick-host: sshctl not found', file=sys.stderr)
        return 2
    results = survey(hosts, sshctl, x86_ok=a.x86_ok)
    winner = pick(results, a.kind) if a.kind else None
    if a.json:
        print(json.dumps({'hosts': results, 'picked': winner}, indent=1, default=sorted))
    elif a.quiet:
        if winner:
            print(winner)
    else:
        print(render(results, a.kind))
        if a.kind:
            print('picked: %s' % (winner or 'NONE'))
    return 0 if (winner or not a.kind) else 1


if __name__ == '__main__':
    sys.exit(main())
