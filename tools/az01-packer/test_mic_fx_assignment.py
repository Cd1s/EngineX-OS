"""#493: stock MicFx assignment is enabled only on JP20/JP21."""
from pathlib import Path
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[2]
GUARD = ROOT / "rootfs-overlay/etc/enginex/engine-ui-guard"


def inject_stock_micfx(text: str) -> str:
    if "MicFx {" in text:
        return text
    lines = text.splitlines(True)
    depth = 0
    out = []
    inserted = False
    for line in lines:
        opens = line.count("{")
        closes = line.count("}")
        if not inserted and depth == 1 and line.strip() == "}":
            out.extend(["    MicFx { // #493 stock MicFx\n", "    }\n"])
            inserted = True
        out.append(line)
        depth += opens - closes
    return "".join(out)


class MicFxAssignmentTest(unittest.TestCase):
    def test_guard_is_board_gated_and_stock_only(self):
        text = GUARD.read_text()
        self.assertIn("case $micfx_pcode in", text)
        self.assertIn("JP20|JP21)", text)
        self.assertIn('MicFx { // EngineX #493: stock microphone FX controller', text)
        self.assertNotIn('JP24|RMZ2)', text[text.index('case $micfx_pcode in'):text.index('esac', text.index('case $micfx_pcode in'))])

    def test_insertion_preserves_qml_and_is_idempotent(self):
        stock = 'import ControlSurfaceModules 0.1\nMidiAssignment {\n    SoftwareMixerMic {}\n}\n'
        patched = inject_stock_micfx(stock)
        self.assertEqual(patched.count("MicFx {"), 1)
        self.assertEqual(patched.count("{") , patched.count("}"))
        self.assertEqual(inject_stock_micfx(patched).count("MicFx {"), 1)

    def test_shell_syntax(self):
        subprocess.run(["sh", "-n", str(GUARD)], check=True)


if __name__ == "__main__":
    unittest.main()
