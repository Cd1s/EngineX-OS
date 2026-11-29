#!/usr/bin/env python3
"""Tests for tools/dev/pickhost.py (pick-host). No network: a fake sshctl answers from canned probe output.

  python3 -m unittest tools.dev.test_pick_host      (or: python3 tools/dev/test_pick_host.py)
"""
import os
import stat
import subprocess
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import pickhost  # noqa: E402


def probe_text(arch='aarch64', cores=4, load='1.0 1.0 1.0', gcc='14', go='go1.27.3', build=(60, 50), run=True,
               twin=False, lab=True, locks=()):
    lines = ['arch=' + arch, 'cores=%d' % cores, 'load=' + load, 'mem_mb=16000',
             'disk_build=%d:%d' % build, 'disk_tmp=%d:%d' % build, 'gcc=' + gcc, 'go=' + go]
    if run:
        lines.append('enginex_run=1')
    if twin:
        lines.append('twin=1')
    if lab:
        lines.append('lab_fw=1')
    lines.extend('lock=' + x for x in locks)
    return '\n'.join(lines) + '\n'


EX_HOLD = 'heavy|held|WRITE|100|900 flock /var/lock/enginex-heavy.lock go test -race ./...'
EX_WAIT = 'heavy|wait|WRITE|101|60 flock /var/lock/enginex-heavy.lock sh -c make'
SB_HOLD = 'heavy|held|READ|102|30 flock -s /var/lock/enginex-heavy.lock sh -c sandbox'
TS_WAIT = 'turnstile|wait|WRITE|103|5 flock -x /var/lock/enginex-turnstile.lock true'


class ParseTest(unittest.TestCase):
    def test_facts(self):
        f = pickhost.parse_probe(probe_text(locks=[EX_HOLD, 'heavy|held|WRITE|7|gone']))
        self.assertEqual((f['cores'], f['load'], f['disk_build']), (4, (1.0, 1.0, 1.0), (60, 50)))
        self.assertEqual((f['go'], f['gcc14'], f['enginex_run'], f['twin'], f['lab_fw']), ('1.27.3', True, True, False, True))
        self.assertEqual([(x['pid'], x['gone'], x['age']) for x in f['locks']], [('100', False, 900), ('7', True, None)])
        self.assertTrue(f['locks'][0]['cmd'].startswith('flock /var/lock/enginex-heavy.lock'))

    def test_secrets_in_command_lines_are_masked(self):
        f = pickhost.parse_probe(probe_text(locks=['heavy|held|WRITE|1|5 sh -c GH_TOKEN=abc123 deploy --api-key=zzz --password=p']))
        cmd = f['locks'][0]['cmd']
        for leaked in ('abc123', 'zzz', '=p'):
            self.assertNotIn(leaked, cmd)
        self.assertIn('GH_TOKEN=***', cmd)

    def test_garbage_is_ignored(self):
        f = pickhost.parse_probe('arch=aarch64\nload=oops\nrandom line\ncores=x\n')
        self.assertIsNone(f['load'])
        self.assertIsNone(f['cores'])

    def test_probe_script_is_valid_sh(self):
        script = pickhost.probe_script()
        self.assertNotIn('@', script.replace('@%', ''))  # every placeholder is filled
        subprocess.run(['sh', '-n', '-c', script], check=True)


class ExtraChecksTest(unittest.TestCase):
    def test_extra_tests_are_appended_and_parsed(self):
        script = pickhost.probe_script({'samba': 'command -v smbd', 'lab:x': "[ -e '/lab/x' ]"})
        self.assertIn("if command -v smbd; then echo x:samba=1; fi", script)
        self.assertIn('echo x:lab:x=1', script)
        self.assertNotIn('@EXTRA@', script)
        subprocess.run(['sh', '-n', '-c', script], check=True)
        f = pickhost.parse_probe(probe_text() + 'x:samba=1\nx:lab:x=1\n')
        self.assertEqual(f['extra'], {'samba', 'lab:x'})

    def test_lab_path_comes_from_the_environment_or_the_migration_file(self):
        saved = os.environ.pop('ENGINEX_LAB', None)
        self.addCleanup(lambda: os.environ.__setitem__('ENGINEX_LAB', saved) if saved is not None else os.environ.pop('ENGINEX_LAB', None))
        self.assertTrue(pickhost.default_lab().endswith('lab'))     # the legacy_lab line of enginex-migration
        os.environ['ENGINEX_LAB'] = '/somewhere/lab'
        self.assertEqual(pickhost.default_lab(), '/somewhere/lab')
        self.assertIn('[ -d /somewhere/lab/fw-5.3.0 ]', pickhost.probe_script())

    def test_need_and_lock_override(self):
        f = pickhost.parse_probe(probe_text() + 'x:samba=1\n')
        self.assertIsNotNone(pickhost.evaluate(f, 'armhf', want=['samba'])[0])
        self.assertIn('no lab:y', pickhost.evaluate(f, 'armhf', want=['samba', 'lab:y'])[1])
        busy = pickhost.parse_probe(probe_text(locks=[SB_HOLD]))
        self.assertGreater(pickhost.evaluate(busy, 'armhf', lock='exclusive')[0], pickhost.evaluate(busy, 'armhf')[0])


class ScoreTest(unittest.TestCase):
    def facts(self, **kw):
        return pickhost.parse_probe(probe_text(**kw))

    def score(self, kind, **kw):
        return pickhost.evaluate(self.facts(**kw), kind)

    def test_eligibility(self):
        self.assertIn('--x86-ok', self.score('go-race', arch='x86_64', run=False)[1])
        self.assertIsNotNone(pickhost.evaluate(self.facts(arch='x86_64', run=False), 'go-race', x86_ok=True)[0])
        self.assertIn('aarch64', self.score('armhf', arch='x86_64')[1])
        self.assertIn('enginex-run', self.score('armhf', run=False)[1])
        self.assertIn('gcc 14', self.score('image', gcc='12')[1])
        self.assertIn('firmware lab', self.score('image', lab=False)[1])
        self.assertIn('Go', self.score('go-race', go='')[1])
        self.assertIn('disk', self.score('go-race', build=(3, 97))[1])
        self.assertIn('disk', self.score('image', build=(19, 80))[1])
        self.assertIsNotNone(self.score('image', build=(20, 80))[0])

    def test_twin_needs_cached_image_or_lab(self):
        self.assertIsNotNone(self.score('twin', lab=True, twin=False)[0])
        self.assertIsNotNone(self.score('twin', lab=False, twin=True)[0])
        self.assertIn('twin', self.score('twin', lab=False, twin=False)[1])

    def test_queue_beats_load(self):
        busy_cpu = self.score('image', load='6 6 6')[0]
        queued = self.score('image', locks=[EX_HOLD])[0]
        self.assertGreater(queued, busy_cpu)
        self.assertGreater(self.score('image', locks=[EX_HOLD, EX_WAIT])[0], queued)

    def test_sandbox_slots(self):
        three = [SB_HOLD.replace('|102|', '|%d|' % (102 + i)) for i in range(3)]
        two = three[:2]
        idle = self.score('armhf')[0]
        self.assertEqual(self.score('armhf', locks=two)[0], idle)           # a slot is still free
        self.assertGreater(self.score('armhf', locks=three)[0], idle)       # all slots taken: queue
        self.assertGreater(self.score('armhf', locks=[EX_HOLD])[0], idle)   # an exclusive job blocks sandboxes
        self.assertGreater(self.score('armhf', locks=[TS_WAIT])[0], idle)   # one waits on the turnstile

    def test_exclusive_waits_for_sandboxes_too(self):
        self.assertGreater(self.score('image', locks=[SB_HOLD])[0], self.score('image')[0])

    def test_unlocked_kind_only_notices_an_exclusive_job(self):
        idle = self.score('go-race')[0]
        self.assertEqual(self.score('go-race', locks=[SB_HOLD])[0], idle)
        self.assertGreater(self.score('go-race', locks=[EX_HOLD])[0], idle)
        self.assertLess(self.score('go-race', locks=[EX_HOLD])[0], self.score('armhf', locks=[EX_HOLD])[0])

    def test_tight_disk_costs_a_point(self):
        self.assertEqual(self.score('go-race', build=(7, 50))[0] - self.score('go-race', build=(60, 50))[0], 1)

    def test_a_dead_holder_still_counts(self):
        self.assertGreater(self.score('image', locks=['heavy|held|WRITE|7|gone'])[0], self.score('image')[0])

    def test_error_words(self):
        c = pickhost.classify_error
        self.assertEqual(c('ssm: error=host_key_mismatch stage=dial alias=x'), 'host-key mismatch')
        self.assertEqual(c('ssm: error=dial_timeout stage=dial'), 'timeout')
        self.assertEqual(c('ssm: warning: inventory cache is 11 days old\nsomething broke'), 'something broke')
        self.assertEqual(c('ssm: warning: inventory cache is 11 days old'), 'no answer')
        self.assertEqual(c(''), 'no answer')


class CliTest(unittest.TestCase):
    """main() with a fake sshctl that answers per host alias."""

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.answers = {
            'host-a': probe_text(load='6 6 6', locks=[EX_HOLD]),
            'host-b': probe_text(load='0.5 0.5 0.5'),
            'host-x86': probe_text(arch='x86_64', run=False, lab=False, go='go1.24.4', load='0.1 0.1 0.1'),
            'host-full': probe_text(build=(2, 98)),
        }
        for name, text in self.answers.items():
            with open(os.path.join(self.tmp.name, name), 'w') as fh:
                fh.write(text)
        fake = os.path.join(self.tmp.name, 'sshctl')
        with open(fake, 'w') as fh:
            fh.write('#!/bin/sh\n# sshctl run HOST ...\nh=$2\n'
                     'case $h in\n'
                     '  host-down) echo "ssm: error=host_key_mismatch stage=dial alias=$h" >&2; exit 1 ;;\n'
                     '  host-slow) echo "ssm: error=dial_timeout stage=dial" >&2; exit 1 ;;\n'
                     'esac\ncat "%s/$h"\n' % self.tmp.name)
        os.chmod(fake, os.stat(fake).st_mode | stat.S_IXUSR)
        self.env = dict(os.environ, SSHCTL=fake, ENGINEX_DEV_ENV=os.path.join(self.tmp.name, 'none.env'))
        self.env.pop('ENGINEX_BUILD_HOSTS', None)

    def run_cli(self, *args, **env):
        p = subprocess.run([sys.executable, os.path.join(HERE, 'pickhost.py')] + list(args), stdout=subprocess.PIPE,
                           stderr=subprocess.PIPE, universal_newlines=True, env=dict(self.env, **env))
        return p.returncode, p.stdout, p.stderr

    def test_quiet_names_the_least_loaded(self):
        rc, out, _ = self.run_cli('--kind', 'armhf', '-q', '--hosts', 'host-a,host-b,host-x86')
        self.assertEqual((rc, out.strip()), (0, 'host-b'))

    def test_go_race_takes_x86_only_when_allowed(self):
        rc, out, _ = self.run_cli('--kind', 'go-race', '-q', '--hosts', 'host-a,host-x86')
        self.assertEqual((rc, out.strip()), (0, 'host-a'))
        rc, out, _ = self.run_cli('--kind', 'go-race', '-q', '--x86-ok', '--hosts', 'host-a,host-x86')
        self.assertEqual((rc, out.strip()), (0, 'host-x86'))

    def test_no_eligible_host_exits_1(self):
        rc, out, _ = self.run_cli('--kind', 'image', '-q', '--hosts', 'host-x86,host-full,host-down')
        self.assertEqual((rc, out.strip()), (1, ''))

    def test_failed_hosts_are_listed_never_picked(self):
        rc, out, _ = self.run_cli('--hosts', 'host-down,host-slow,host-b')
        self.assertEqual(rc, 0)
        self.assertIn('host-down', out)
        self.assertIn('host-key mismatch', out)
        self.assertIn('timeout', out)
        self.assertIn('not touched, not retried', out)
        self.assertIn('image    -> host-b', out)

    def test_survey_names_the_holder_and_the_waiter(self):
        self.answers_text = probe_text(locks=[EX_HOLD, EX_WAIT])
        with open(os.path.join(self.tmp.name, 'host-a'), 'w') as fh:
            fh.write(self.answers_text)
        _, out, _ = self.run_cli('--hosts', 'host-a')
        self.assertIn('pid 100 900s `flock /var/lock/enginex-heavy.lock go test -race ./...` holds the heavy lock (exclusive)', out)
        self.assertIn('pid 101 60s', out)
        self.assertIn('waits for the heavy lock (exclusive)', out)
        self.assertIn('2 exclusive job(s)', out)

    def test_hosts_from_the_environment_and_json(self):
        import json
        rc, out, _ = self.run_cli('--json', '--kind', 'armhf', ENGINEX_BUILD_HOSTS='host-b host-a')
        data = json.loads(out)
        self.assertEqual((rc, data['picked'], [h['host'] for h in data['hosts']]), (0, 'host-b', ['host-b', 'host-a']))

    def test_dev_env_file_supplies_the_hosts(self):
        path = os.path.join(self.tmp.name, 'dev.env')
        with open(path, 'w') as fh:
            fh.write("export ENGINEX_BUILD_HOSTS='host-a,host-b'\n")
        rc, out, _ = self.run_cli('--kind', 'armhf', '-q', ENGINEX_DEV_ENV=path)
        self.assertEqual((rc, out.strip()), (0, 'host-b'))

    def test_no_hosts_is_a_usage_error(self):
        rc, _, err = self.run_cli()
        self.assertEqual(rc, 2)
        self.assertIn('ENGINEX_BUILD_HOSTS', err)

    def test_quiet_needs_a_kind(self):
        self.assertEqual(self.run_cli('-q', '--hosts', 'host-a')[0], 2)


if __name__ == '__main__':
    unittest.main()
