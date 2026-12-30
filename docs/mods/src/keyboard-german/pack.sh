#!/bin/sh
# Run on the host. Include only the three layouts and their metadata.
set -eu
tar -czf "${1:-keyboard-german-1.0.0.tar.gz}" -C "$(dirname "$0")" \
    mod.json LICENSE README.md keyboard_layouts/de_DE/main.qml \
    keyboard_layouts/de_DE/numbers.qml keyboard_layouts/de_DE/symbols.qml
