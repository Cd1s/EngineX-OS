#!/bin/sh
# Busybox sh lifecycle for EngineX Remote Pro (`start.sh start|stop|status|serve`).
set -eu

cd -- "$(dirname -- "$0")"
MOD_ID=enginex-remote-pro
STATE=${ENGINEX_MOD_STATE:-/data/enginex/mods-state}/$MOD_ID
PID_FILE="$STATE/remoted.pid"
ARCH=$(uname -m)

case "$ARCH" in
    armv7*|armv8l|armhf|arm*) BIN="$PWD/bin/enginex-remoted-armv7" ;;
    aarch64|arm64)            BIN="$PWD/bin/enginex-remoted-arm64" ;;
    x86_64)                   BIN="$PWD/bin/enginex-remoted-amd64" ;;
    *)
        echo "$MOD_ID: unsupported architecture: $ARCH" >&2
        exit 1
        ;;
esac

if [ ! -x "$BIN" ]; then
    echo "$MOD_ID: binary missing or not executable: $BIN" >&2
    exit 1
fi

is_running() {
    [ -f "$PID_FILE" ] || return 1
    pid=$(cat "$PID_FILE" 2>/dev/null || true)
    [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null && \
        [ -r "/proc/$pid/cmdline" ] && tr '\0' ' ' <"/proc/$pid/cmdline" | grep -q "enginex-remoted"
}

stop_daemon() {
    if [ -f "$PID_FILE" ]; then
        pid=$(cat "$PID_FILE" 2>/dev/null || true)
        if [ -n "$pid" ] && [ -r "/proc/$pid/cmdline" ] && tr '\0' ' ' <"/proc/$pid/cmdline" | grep -q "enginex-remoted"; then
            kill "$pid" 2>/dev/null || true
            sleep 0.2 2>/dev/null || sleep 1
            kill -9 "$pid" 2>/dev/null || true
        fi
        rm -f "$PID_FILE"
    fi
}

case "${1:-start}" in
    serve)
        mkdir -p "$STATE"
        exec "$BIN" --state "$STATE"
        ;;
    start|enable|install)
        mkdir -p "$STATE"
        if is_running && "$BIN" --health >/dev/null 2>&1; then
            exit 0
        fi
        stop_daemon
        nohup "$BIN" --state "$STATE" </dev/null >>"$STATE/remoted.log" 2>&1 &
        echo "$!" >"$PID_FILE"
        i=0
        while [ "$i" -lt 30 ]; do
            if "$BIN" --health >/dev/null 2>&1; then
                exit 0
            fi
            sleep 0.1 2>/dev/null || sleep 1
            i=$((i + 1))
        done
        echo "$MOD_ID: daemon started without health response (see $STATE/remoted.log)" >&2
        is_running
        ;;
    stop|disable|uninstall)
        stop_daemon
        ;;
    status)
        if is_running && "$BIN" --health >/dev/null 2>&1; then
            echo "$MOD_ID: running (pid $(cat "$PID_FILE"))"
            exit 0
        fi
        echo "$MOD_ID: stopped"
        exit 1
        ;;
    *)
        echo "Usage: start.sh [start|stop|status|serve]" >&2
        exit 2
        ;;
esac
