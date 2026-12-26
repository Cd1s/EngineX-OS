#!/bin/sh
# EngineX Stems for macOS, by Andrea Piccione: High quality Stems for the units in this computer's own network, without a question.
PATH="/Library/Frameworks/Python.framework/Versions/Current/bin:/opt/homebrew/bin:/usr/local/bin:$PATH"
export PATH
SCRIPT=$(cd "$(dirname "$0")" && pwd)/run-home-worker.command
if [ ! -f "$SCRIPT" ]; then # copied somewhere else: the newest installer in Downloads, on the Desktop or in Documents
  SCRIPT=$(ls -t "$HOME"/Downloads/EngineX-Installer-*/stems/run-home-worker.command "$HOME"/Downloads/EngineX-Installer-*/*/stems/run-home-worker.command \
    "$HOME"/Desktop/EngineX-Installer-*/stems/run-home-worker.command "$HOME"/Desktop/EngineX-Installer-*/*/stems/run-home-worker.command \
    "$HOME"/Documents/EngineX-Installer-*/stems/run-home-worker.command "$HOME"/Documents/EngineX-Installer-*/*/stems/run-home-worker.command 2>/dev/null | head -n 1)
fi
if [ -z "$SCRIPT" ]; then
  echo "The EngineX installer for macOS was not found in Downloads, on the Desktop or in Documents."
  echo "Download it from enginexdj.com, extract it there, then try again."
  printf "Press Enter to close..."
  read answer || true
  exit 1
fi
echo "EngineX Stems: $SCRIPT"
echo
echo "High quality Stems for the units in this network."
echo "On the unit choose Settings, Services, Stems Processing, LAN Computer, and Stems Quality, High."
echo "Keep this window open, the lid open and the power connected. The screen may go dark. Ctrl+C ends it."
echo
exec /usr/bin/caffeinate -i -s /bin/sh "$SCRIPT" demucs --high-quality
