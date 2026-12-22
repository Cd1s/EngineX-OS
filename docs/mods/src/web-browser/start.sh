#!/bin/sh
set -eu
cd -- "$(dirname -- "$0")"
# Keep the browser off the audio/UI cores: CPU0 is ALSA real-time audio,
# CPU1-2 are Engine UI/waveform, CPU3 is the background core
# (enginex-background.slice). The Mod loader resets the mask to 0-3 for
# scripts, so narrow it here; the helper and Chromium inherit CPU3.
taskset -pc 3 $$ >/dev/null 2>&1 || true
renice -n 10 -p $$ >/dev/null 2>&1 || true
ionice -c 2 -n 7 -p $$ >/dev/null 2>&1 || true
# Bound the Go helper (reader mode + HTTP/QML bridge) so it cannot grow into
# Engine or the rest of the 2 GB deck.
export GOMEMLIMIT=96MiB GOGC=50 GOMAXPROCS=1
state=${ENGINEX_MOD_STATE:-/data/enginex/mods-state}/web-browser
machine=$(uname -m)
case "$machine" in
    aarch64|arm64) bin=bin/enginex-mod-helper-arm64 ;;
    armv7*|armv8l|armhf) bin=bin/enginex-mod-helper-armv7 ;;
    *) echo "Unsupported CPU architecture ($machine)" >&2; exit 1 ;;
esac
chmod 755 "$bin" 2>/dev/null || true
[ -x "$bin" ] || { echo "Missing or non-executable helper: $PWD/$bin" >&2; exit 1; }
bin=$PWD/$bin
mkdir -p "$state"
case "${1:-serve}" in
    serve)
        exec "$bin" serve
        ;;
    start|enable|install)
        if ! "$bin" health-once >/dev/null 2>&1; then
            nohup "$bin" serve >"$state/helper.log" 2>&1 &
            echo "$!" >"$state/helper.pid"
        fi
        # The helper is launched in the background; on an ARMv7 deck binding
        # the HTTP port can take a moment. Poll health instead of racing it.
        i=0
        while [ "$i" -lt 15 ]; do
            if "$bin" health >/dev/null 2>&1; then
                exit 0
            fi
            sleep 1
            i=$((i + 1))
        done
        "$bin" stop || true
        echo "ERROR: web-browser helper failed to start (15s timeout). Check $state/helper.log" >&2
        cat "$state/helper.log" >&2 2>/dev/null || true
        exit 1
        ;;
    stop|disable|uninstall)
        "$bin" stop
        ;;
    *)
        echo 'Usage: start.sh [start|stop|serve]' >&2
        exit 2
        ;;
esac
