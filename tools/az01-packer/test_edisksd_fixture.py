import pathlib
import re

SOURCE = pathlib.Path(__file__).with_name("edisksd_fixture.py")


def test_fixture_uses_ascii_percent_encoding():
    text = SOURCE.read_text(encoding="utf-8")
    assert 'safe = b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_/.*"' in text
    assert 'encode("utf-8")' in text
    assert 'f"%{b:02X}"' in text


def test_non_ascii_root_encodes_to_ascii():
    root = "/tmp/é"
    raw = f"{root}/run/dbus/system_bus_socket".encode("utf-8")
    safe = b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_/.*"
    address = "".join(chr(b) if b in safe else f"%{b:02X}" for b in raw)
    assert address.isascii()
    assert "%C3%A9" in address
