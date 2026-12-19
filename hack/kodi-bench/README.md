# Kodi test bench

Headless Kodi (currently Kodi 21.2 from Debian) in a Podman container with
Xvfb, a null ALSA device, and the JSON-RPC web server enabled.

## Usage

    ./hack/kodi-bench/bench.sh start
    ./hack/kodi-bench/bench.sh status
    ./hack/kodi-bench/bench.sh stop
    ./hack/kodi-bench/bench.sh reset

By default JSON-RPC listens on `127.0.0.1:18080`; override it with
`KODI_PORT=...`. The container uses `--network=host` and
`--userns=keep-id`, with the Kodi profile bind-mounted under
`~/.cache/idok-kodi-bench` (override with `KODI_BENCH_PROFILE`).

The Kodi GUI is available in a browser through noVNC:

    http://127.0.0.1:6080/vnc.html?autoconnect=1&resize=scale

It can also be reached with any VNC client on `127.0.0.1:5900`
(override with `VNC_PORT` / `NOVNC_PORT`). Software rendering uses quite a
bit of CPU, so stop the bench when you are done.

Example:

    ./hack/kodi-bench/bench.sh start
    ./idok -disable-check-release -target 127.0.0.1 -targetport 18080 \
        -port 18555 /path/to/video.mp4
    ./hack/kodi-bench/bench.sh stop
