#!/bin/bash
set -euo pipefail

export HOME="${HOME:-/config}"
KODI_PORT="${KODI_PORT:-18080}"
VNC_PORT="${VNC_PORT:-5900}"
NOVNC_PORT="${NOVNC_PORT:-6080}"
KODI_BIN=/usr/lib/x86_64-linux-gnu/kodi/kodi.bin
KODI_OPTS=(--windowing=x11 --audio-backend=alsa)
export KODI_DATA="$HOME/.kodi"

mkdir -p "$HOME/.kodi/userdata"

Xvfb :99 -screen 0 1280x720x24 +extension GLX +render -noreset >/tmp/xvfb.log 2>&1 &
XVFB_PID=$!
export DISPLAY=:99

x11vnc -display :99 -rfbport "$VNC_PORT" -localhost -forever -shared -nopw -noxdamage -quiet >/tmp/x11vnc.log 2>&1 &
VNC_PID=$!
websockify --web=/usr/share/novnc "127.0.0.1:${NOVNC_PORT}" "127.0.0.1:${VNC_PORT}" >/tmp/websockify.log 2>&1 &
WEBSOCKIFY_PID=$!

KODI_PID=""
cleanup() {
    if [ -n "$KODI_PID" ]; then
        kill "$KODI_PID" 2>/dev/null || true
    fi
    kill "$WEBSOCKIFY_PID" "$VNC_PID" "$XVFB_PID" 2>/dev/null || true
}
trap cleanup EXIT

start_kodi() {
    LIBGL_ALWAYS_SOFTWARE=1 "$KODI_BIN" "${KODI_OPTS[@]}" "$@" &
    KODI_PID=$!
}

# First launch generates the default profile.
if [ ! -s "$HOME/.kodi/userdata/guisettings.xml" ]; then
    echo "Initializing Kodi profile..."
    start_kodi >/tmp/kodi-first.log 2>&1
    for _ in $(seq 1 60); do
        [ -s "$HOME/.kodi/userdata/guisettings.xml" ] && break
        if ! kill -0 "$KODI_PID" 2>/dev/null; then
            break
        fi
        sleep 1
    done
    sleep 2
    kill "$KODI_PID" 2>/dev/null || true
    wait "$KODI_PID" 2>/dev/null || true
    KODI_PID=""
fi

if [ ! -s "$HOME/.kodi/userdata/guisettings.xml" ]; then
    echo "Kodi did not create its configuration." >&2
    cat "$HOME/.kodi/temp/kodi.log" >&2 2>/dev/null || true
    exit 1
fi

# Enable the web server / JSON-RPC interface. Entries changed from their
# defaults must not keep the "default" attribute, otherwise Kodi ignores them.
python3 - "$HOME/.kodi/userdata/guisettings.xml" "$KODI_PORT" <<'PY'
import sys
import xml.etree.ElementTree as ET

path, port = sys.argv[1], sys.argv[2]
tree = ET.parse(path)
root = tree.getroot()
settings = {
    "services.webserver": "true",
    "services.webserverport": port,
    "services.webserverauthentication": "false",
    "services.webserverusername": "kodi",
    "services.webserverpassword": "kodi",
    "services.esenabled": "true",
}
for key, value in settings.items():
    el = root.find(f"./setting[@id='{key}']")
    if el is None:
        el = ET.SubElement(root, "setting", {"id": key})
    el.text = value
    el.attrib.pop("default", None)
tree.write(path, encoding="utf-8", xml_declaration=True)
PY

echo "Starting Kodi with JSON-RPC on port ${KODI_PORT}..."
start_kodi >/tmp/kodi.log 2>&1

for _ in $(seq 1 120); do
    if curl -fsS -H 'Content-Type: application/json' \
        --data '{"jsonrpc":"2.0","id":1,"method":"JSONRPC.Ping"}' \
        "http://127.0.0.1:${KODI_PORT}/jsonrpc" >/tmp/ping.json 2>/dev/null; then
        echo "Kodi JSON-RPC is ready on port ${KODI_PORT}."
        cat /tmp/ping.json
        echo
        echo "Kodi GUI: http://127.0.0.1:${NOVNC_PORT}/vnc.html?autoconnect=1&resize=scale"
        break
    fi
    if ! kill -0 "$KODI_PID" 2>/dev/null; then
        echo "Kodi exited during startup." >&2
        tail -100 /tmp/kodi.log >&2 || true
        exit 1
    fi
    sleep 1
done

if ! curl -fsS -H 'Content-Type: application/json' \
    --data '{"jsonrpc":"2.0","id":1,"method":"JSONRPC.Ping"}' \
    "http://127.0.0.1:${KODI_PORT}/jsonrpc" >/dev/null 2>&1; then
    echo "Kodi JSON-RPC did not become ready." >&2
    tail -100 /tmp/kodi.log >&2 || true
    exit 1
fi

wait "$KODI_PID"
