#!/bin/bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
IMAGE="${KODI_BENCH_IMAGE:-localhost/idok-kodi-bench:latest}"
NAME="${KODI_BENCH_NAME:-idok-kodi-bench}"
PORT="${KODI_PORT:-18080}"
VNC_PORT="${VNC_PORT:-5900}"
NOVNC_PORT="${NOVNC_PORT:-6080}"
PROFILE="${KODI_BENCH_PROFILE:-${XDG_CACHE_HOME:-$HOME/.cache}/idok-kodi-bench}"

usage() {
    cat <<EOF
Usage: $(basename "$0") <command>

Commands:
  start    Build the image if needed and start Kodi in the background
  stop     Stop and remove the Kodi container
  status   Show container status and test JSON-RPC
  logs     Follow container logs
  reset    Stop the container and remove the Kodi profile

Environment:
  KODI_PORT            JSON-RPC port (default: ${PORT})
  VNC_PORT             VNC port (default: ${VNC_PORT})
  NOVNC_PORT           noVNC web port (default: ${NOVNC_PORT})
  KODI_BENCH_PROFILE   Profile directory (default: ${PROFILE})
  KODI_BENCH_IMAGE     Container image (default: ${IMAGE})
  KODI_BENCH_NAME      Container name (default: ${NAME})
EOF
}

ping_kodi() {
    curl -fsS -H 'Content-Type: application/json' \
        --data '{"jsonrpc":"2.0","id":1,"method":"JSONRPC.Ping"}' \
        "http://127.0.0.1:${PORT}/jsonrpc"
}

case "${1:-start}" in
    start)
        podman build -q -t "$IMAGE" "$SCRIPT_DIR" >/dev/null
        mkdir -p "$PROFILE"
        if podman container exists "$NAME"; then
            if [ "$(podman inspect -f '{{.State.Running}}' "$NAME")" = "true" ]; then
                echo "Kodi bench is already running: http://127.0.0.1:${PORT}/jsonrpc"
                exit 0
            fi
            podman rm "$NAME" >/dev/null
        fi
        podman run -d \
            --name "$NAME" \
            --network=host \
            --userns=keep-id \
            -e KODI_PORT="$PORT" \
            -e VNC_PORT="$VNC_PORT" \
            -e NOVNC_PORT="$NOVNC_PORT" \
            -v "$PROFILE:/config:Z" \
            "$IMAGE" >/dev/null
        for _ in $(seq 1 120); do
            if ping_kodi >/dev/null 2>&1; then
                echo "Kodi bench is ready: http://127.0.0.1:${PORT}/jsonrpc"
                echo "Kodi GUI: http://127.0.0.1:${NOVNC_PORT}/vnc.html?autoconnect=1&resize=scale"
                exit 0
            fi
            if [ "$(podman inspect -f '{{.State.Running}}' "$NAME")" != "true" ]; then
                echo "Kodi bench failed to start:" >&2
                podman logs "$NAME" >&2 || true
                exit 1
            fi
            sleep 1
        done
        echo "Kodi bench did not become ready in time." >&2
        podman logs "$NAME" >&2 || true
        exit 1
        ;;
    stop)
        podman rm -f "$NAME" >/dev/null 2>&1 || true
        echo "Kodi bench stopped."
        ;;
    status)
        if ping_kodi; then
            echo
        else
            echo "Kodi bench is not reachable on port ${PORT}."
            exit 1
        fi
        ;;
    logs)
        podman logs -f "$NAME"
        ;;
    reset)
        podman rm -f "$NAME" >/dev/null 2>&1 || true
        rm -rf "$PROFILE"
        echo "Kodi bench profile removed."
        ;;
    -h|--help|help)
        usage
        ;;
    *)
        usage >&2
        exit 1
        ;;
esac
