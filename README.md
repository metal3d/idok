Idok
====

[![Latest release](https://img.shields.io/github/v/release/metal3d/idok)](https://github.com/metal3d/idok/releases/latest)
[![Go version](https://img.shields.io/github/go-mod/go-version/metal3d/idok)](https://github.com/metal3d/idok/blob/master/go.mod)

What is it?
===========

**idok** (Kodi reversed) is a small command line tool written in Go that sends
media to Kodi. It can:

- play a YouTube link or a remote URL in Kodi
- serve a local media file over HTTP from your computer
- stream a local file through an SSH tunnel
- stream from stdin (ffmpeg, GStreamer, Streamlink, ...)
- add remote URLs or YouTube links to a Kodi playlist with `-queue`
- serve a matching `.vtt` subtitle file next to a local video

Requirements
------------

- Kodi with the JSON-RPC web server enabled
  (Settings → Services → Control → Web server)
- Go 1.26 or newer to build from source, or a prebuilt binary from the
  releases page
- SSH access to the Kodi host if you want to use `-ssh`

Installation
============

## Install with Go

If you have Go 1.26 or newer:

	go install github.com/metal3d/idok@latest

## Easy install script

Linux, FreeBSD and macOS users can use the auto-install script:

	bash <(curl -fsSL https://raw.githubusercontent.com/metal3d/idok/master/install-idok.sh)

Check that `~/.local/bin` is in your `PATH`, then try:

	idok -h

## Release binaries

Prebuilt binaries are attached to every release:
https://github.com/metal3d/idok/releases

Available archives:

- Linux x86_64: `idok-x86_64.gz`
- Linux i686: `idok-i686.gz`
- Linux arm64: `idok-aarch64.gz`
- Linux armv7: `idok-armv7.gz`
- macOS x86_64: `idok-darwin.gz`
- macOS arm64: `idok-darwin-arm64.gz`
- FreeBSD x86_64: `idok-freebsd64.gz`
- FreeBSD i386: `idok-freebsd32.gz`
- Windows x86_64: `idok.zip`

## Build from source

You need Go 1.26 or newer:

	git clone https://github.com/metal3d/idok.git
	cd idok
	go build -o idok .
	./idok -version

To run the tests:

	go test ./...

The `Makefile` also has cross-compilation targets (`make all`), and release
binaries are built automatically for each tag.

Usage
=====

Start with at least the Kodi address:

	idok -target=YOUR_KODI_IP /path/to/media.mp4

The default Kodi JSON-RPC port is `8080`. If you changed it in Kodi, use
`-targetport=...`.

If your Kodi web server requires authentication:

	idok -target=YOUR_KODI_IP -login=kodi -password=secret /path/to/media.mp4

## Queue media

For remote URLs and YouTube links, `-queue` adds the media to a Kodi playlist
instead of starting it immediately. If something is already playing it keeps
playing; if Kodi is idle, playback starts with the newly queued item.

	idok -target=YOUR_KODI_IP -queue \
		https://www.youtube.com/watch?v=o5snlP8Y5GY

Use `-playlist` to choose the playlist (`0` = music, `1` = video by default,
`2` = pictures):

	idok -target=YOUR_KODI_IP -queue -playlist=0 \
		https://streaming.jamendo.com/JamRock

Queueing local files and `-stdin` is not supported.

## Stream media

### YouTube URLs

	idok -target=YOUR_KODI_IP "https://www.youtube.com/watch?v=o5snlP8Y5GY"

This asks Kodi to open the video through the YouTube addon. Nothing is streamed
from your computer, so no local port or SSH tunnel is needed.

The YouTube addon must be installed and enabled in Kodi.

### Remote URLs

You can open HTTP, RTSP, MMS, RTP and other URLs. Kodi connects to the stream
itself, so no local port or SSH tunnel is needed:

	idok -target=YOUR_KODI_IP https://streaming.jamendo.com/JamRock

For example, to open the "Tears of Steel" movie:

	idok -target=YOUR_KODI_IP \
		http://ftp.halifax.rwth-aachen.de/blender/demo/movies/ToS/ToS-4k-1920.mov

### Local media over HTTP (default)

To open a media file that resides on your computer:

	idok -target=YOUR_KODI_IP /path/to/media.mp3

This opens a local HTTP server on port `8080` and tells Kodi to read from it.
To use another port:

	idok -port=1234 -target=YOUR_KODI_IP /path/to/media.mp3

The port must be reachable from Kodi through your firewall. For example, with
firewalld:

	firewall-cmd --add-port=8080/tcp
	# Keep it open across firewall reloads/reboots:
	firewall-cmd --add-port=8080/tcp --permanent

If Kodi runs on the same machine, `8080` may already be used by Kodi's web
server; use `-port` to pick another local port.

### Subtitles

When serving a local video, idok looks for a `.vtt` subtitle file with the same
basename (for example `movie.mp4` and `movie.vtt`) and serves it alongside the
media. Once playback starts, the subtitle is added to Kodi automatically. This
works in HTTP mode and through the SSH tunnel.

### SSH tunnel

Idok can stream a local file through an SSH tunnel, so you don't need to open a
firewall port:

	idok -ssh -target=YOUR_KODI_IP /path/to/media.mp3

idok exits when Kodi stops playing the media. Pressing `CTRL+C` also stops
playback in Kodi and exits.

With SSH, idok tries your private keys in `~/.ssh` (`id_ed25519`, `id_ecdsa`,
`id_rsa`, `id_dsa`) and verifies the host key against `~/.ssh/known_hosts`.
If key authentication fails, it falls back to password authentication:

	idok -ssh -sshuser=USER -sshpass=PASSWORD \
		-target=YOUR_KODI_IP /path/to/media.mp3

To allow key authentication, copy your public key to the Kodi host:

	ssh-copy-id USER@KODI_HOST

If `known_hosts` does not exist or cannot be read, idok logs a warning and
disables host key verification.

## Stream from stdin

The `-stdin` option reads data from standard input and streams it to Kodi over
HTTP or an SSH tunnel.

### ffmpeg

Some files may not play directly in Kodi, or may need conversion. You can pipe
the output of ffmpeg to idok:

	ffmpeg -i BadFile.avi -f matroska - | idok -stdin

Or with an explicit Kodi target:

	ffmpeg -i BadFile.avi -f matroska - | \
		idok -target=YOUR_KODI_IP -stdin

### GStreamer

GStreamer can stream media to stdout using `fdsink`:

	gst-launch-1.0 -q ximagesrc ! videoconvert ! \
		avenc_mpeg4 ! mpegtsmux ! fdsink | \
		idok -stdin -ssh -target=YOUR_KODI_IP

### Streamlink

Streamlink (the successor of Livestreamer) can dump a stream to stdout:

	streamlink -O https://www.ustream.tv/channel/iss-hdev-payload best | \
		idok -stdin -ssh -target=YOUR_KODI_IP

Configuration file
==================

To avoid repeating options, create a configuration file with your recurrent
values.

idok checks these files in order and uses the first one found:

1. `./idok.conf` (current directory)
2. `$HOME/.config/idok/idok.conf`
3. `$HOME/.local/etc/idok.conf`
4. `/etc/idok.conf`

Command line options override configuration file values.

Get an example configuration with:

	idok -conf-example

The generated file looks like this:

	# blank value means default
	#
	# Idok checks if that file exists in that order:
	# - ./idok.conf
	# - $HOME/.config/idok/idok.conf
	# - $HOME/.local/etc/idok.conf
	# - /etc/idok.conf
	#
	# If option is given, it override the configuration file corresponding option
	#
	# IP or hostname of Kodi/XBMC
	# (-target)
	target =

	# port to connect jsonrpc
	# (-targetport)
	targetport =

	# Kodi/XBMC jsonrpc username and password
	# (-login -password)
	login =
	password =

	# local port used to serve media (ignored if you use ssh)
	# (-port)
	localport =

	# SSH user/password (user is needed for ssh even if you sent keypair)
	# (-sshuser -sshpass)
	sshuser =
	sshpass =

	# if you changed ssh port from 22 to other
	# (-sshport)
	sshport =

	# force ssh usage (true or false)
	# (-ssh -nossh)
	ssh =

	# check for new release
	release-check = false

Then edit the file to match your setup, for example:

	mkdir -p ~/.config/idok
	idok -conf-example > ~/.config/idok/idok.conf
	$EDITOR ~/.config/idok/idok.conf

Options
=======

Run `idok -h` for the complete list. Common options:

| Option | Description |
|---|---|
| `-target` | Kodi IP address or hostname |
| `-targetport` | Kodi JSON-RPC port (default `8080`) |
| `-login` / `-password` | Kodi JSON-RPC credentials |
| `-port` | Local HTTP port for serving media (default `8080`) |
| `-ssh` | Stream through an SSH tunnel |
| `-nossh` | Force disabling SSH (overrides config file) |
| `-sshuser` / `-sshpass` / `-sshport` | SSH connection settings |
| `-stdin` | Read media from stdin |
| `-queue` | Add remote URLs/YouTube links to a Kodi playlist |
| `-playlist` | Playlist id used with `-queue` (`0` music, `1` video, `2` pictures) |
| `-conf-example` | Print an example configuration file |
| `-check-release` | Check GitHub for a new release and exit |
| `-disable-check-release` | Disable the automatic daily release check |
| `-version` | Print the current version |

Development
===========

Dependencies are managed with Go modules. The SSH tunnel uses the maintained
`golang.org/x/crypto/ssh` package instead of the old vendored `go.crypto` copy.

Contributions and pull requests are welcome. CI runs `go vet ./...` and
`go test -race ./...` on every pull request.

## Kodi test bench

For testing against a real Kodi without a Raspberry Pi, the repository includes
a headless Kodi test bench in Podman (Kodi 21.2, Xvfb, noVNC):

	./hack/kodi-bench/bench.sh start
	# Kodi GUI: http://127.0.0.1:6080/vnc.html?autoconnect=1&resize=scale
	./hack/kodi-bench/bench.sh stop

See `hack/kodi-bench/README.md` for details.

## Releases

Pushing a tag like `v0.4.0` triggers the release workflow: tests, cross-builds,
archive creation, `SHA256SUMS`, and release notes generated with git-cliff.

TODO
====

- GUI (or not...)
- Queue local files and stdin
- Launch a list of streams, playlist...

ChangeLog
=========

* v0.4.0
  - Add .vtt sidecar subtitle support for local files (HTTP and SSH tunnel)
  - Add -queue and -playlist options to queue remote URLs and YouTube links
  - Add headless Kodi test bench with VNC/noVNC access
  - Add CI workflow running vet and tests on pull requests

* v0.3.1
  - Fix install script: use uname -m, download directly from the latest release, create the install directory
  - Add Linux arm64, Linux armv7 and macOS arm64 release builds

* v0.3.0
  - Add Go module support (go.mod / go.sum)
  - Replace vendored go.crypto/ssh with golang.org/x/crypto/ssh
  - Drop the obsolete Dropbear 2012.55 (Raspbmc) hostname workaround
  - Modernize code for current Go versions
  - Add unit and integration tests
  - Update YouTube plugin URL and default Kodi JSON-RPC port to 8080
  - Add tag-triggered release workflow with git-cliff release notes

* v1-alpha2
  - Fix some function names
  - Cleanup code and documentation

* v1-alpha1
  - Refactorisation to split in packages
  - Move go.crypto package in local sources to not interfer with developper go standard packages
  - Sorry but I change version system one more time... I will now use v1, v2, and so on. Alpha, Beta and RC will be named v2-alpha1, v2-alpha2, and so on.
  - Now support configuration file, -conf-example print a configuration sample

* 20140910-1
  - Can now open streams through stdin (livestreamer, gstreamer, etc...) (thanks to "anxt" on gstreamer irc channel, thanks to ianux on DLFP that gives the idea)
  - Fixes some needed options
  - prepared to be refactored
  - version number is now "modern" (thanks user "Baud" on DLFP)
  - Fixes documentation
  - Prepare examples

* 0.2.6
  - can now open http stream or video other that youtube
  - fix issue #1 (reported at http://forum.xbmc.org/showthread.php?tid=203834)
  - Now, if idok wait reponse to check playing status
  - Add DSA key managment
  - Add some information in -verion option

* 0.2.4
  - Add youtube url support

* 0.2.2
  - Make use of SSH key pair
  - Fixed standard ssh tunnel on dropbear server https://code.google.com/p/go/issues/detail?id=8657
  - Fix randomized port for dropbear based ssh server
