"""Engine selection: worker/launcher policy without installing either neural backend."""
from contextlib import redirect_stdout
import io
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest import mock

import worker


class EngineChoiceTests(unittest.TestCase):
    def test_cli_overrides_environment_and_reports_selected_engine(self):
        for requested, mlx, torch, expected in (
                ('auto', True, True, 'mlx'), ('auto', False, True, 'torch'),
                ('torch', True, True, 'torch'), ('mlx', True, False, 'mlx')):
            with self.subTest(requested=requested, mlx=mlx, torch=torch), \
                 mock.patch.object(worker, 'demucs_mlx_available', return_value=mlx), \
                 mock.patch.object(worker, 'torch_demucs_available', return_value=torch), \
                 mock.patch.dict(os.environ, {'STEMS_DEMUCS_ENGINE': 'off'}, clear=True), \
                 mock.patch.object(sys, 'argv', ['worker', '--engine', requested, '--print-engine']), \
                 redirect_stdout(io.StringIO()) as out:
                self.assertEqual(worker.main(), 0)
                self.assertEqual(out.getvalue().strip(), expected)

    def test_worker_explicit_unavailable_engine_never_selects_another(self):
        for requested, mlx, torch in (('mlx', False, True), ('torch', True, False),
                                      ('OFF', True, False)):
            with self.subTest(requested=requested), \
                 mock.patch.object(worker, 'demucs_mlx_available', return_value=mlx), \
                 mock.patch.object(worker, 'torch_demucs_available', return_value=torch), \
                 mock.patch.dict(os.environ, {'STEMS_DEMUCS_ENGINE': requested}, clear=True):
                for backend in ('auto', 'demucs'):
                    with self.assertRaises(ValueError):
                        worker.resolve_backend(backend)

    def test_intel_macos_does_not_advertise_mlx(self):
        with mock.patch.object(sys, 'platform', 'darwin'), \
             mock.patch('platform.machine', return_value='x86_64'), \
             mock.patch('importlib.util.find_spec', return_value=object()):
            self.assertFalse(worker.demucs_mlx_available())

    def test_launcher_uses_only_prepared_engine(self):
        # Stubs cover Darwin/ARM64 provisioning even on Linux; the simulated
        # MLX error is during weights initialization, not module discovery.
        script = Path(__file__).with_name('run-home-worker.sh')
        with tempfile.TemporaryDirectory() as td:
            root = Path(td)
            bin_dir = root / 'venv' / 'bin'
            bin_dir.mkdir(parents=True)
            programs = {
                'uname': '#!/bin/sh\ncase "$1" in -s) echo Darwin;; -m) echo arm64;; esac\n',
                'python3': """#!/bin/sh
case "$*" in
 *'from demucs_mlx.api'*) echo mlx >> "$TRACE"; exit "$MLX_RC" ;;
 *'from demucs.pretrained'*) echo torch >> "$TRACE"; exit "$TORCH_RC" ;;
 *'--print-backend'*) echo htdemucs ;;
esac
""",
                'stemsd': """#!/bin/sh
printf 'daemon %s %s\\n' "$STEMS_DEMUCS_ENGINE" "$*" >> "$TRACE"
"""}
            for name, code in programs.items():
                p = bin_dir / name
                p.write_text(code)
                p.chmod(0o755)
            log = root / 'trace'
            env = dict(os.environ, PATH=f'{bin_dir}:/usr/bin:/bin', TRACE=str(log),
                       ENGINEX_STEMS_HOME=td, ENGINEX_STEMSD=str(bin_dir/'stemsd'),
                       ENGINEX_STEMS_SESSIONS='1')
            for engine, mlx_rc, torch_rc, expected, daemon in (
                    ('auto', '0', '0', ['mlx'], 'auto'),
                    ('auto', '1', '0', ['mlx','torch'], 'torch'),
                    ('mlx', '1', '0', ['mlx'], None),
                    ('torch', '0', '0', ['torch'], 'torch'),
                    ('torch', '0', '1', ['torch'], None)):
                with self.subTest(engine=engine, mlx=mlx_rc, torch=torch_rc):
                    log.write_text('')
                    res = subprocess.run(['sh', str(script), 'auto', '--engine', engine],
                                         env=dict(env, MLX_RC=mlx_rc, TORCH_RC=torch_rc),
                                         capture_output=True, text=True, timeout=10)
                    lines = log.read_text().splitlines()
                    self.assertEqual([s for s in lines if not s.startswith('daemon ')], expected)
                    self.assertEqual(res.returncode == 0, daemon is not None, res.stderr)
                    if daemon is not None:
                        self.assertTrue(lines[-1].startswith('daemon ' + daemon + ' '), lines)
                        self.assertIn('-backend auto', lines[-1])
                    else:
                        self.assertFalse(any(s.startswith('daemon ') for s in lines), lines)
