#!/bin/bash

set -euo pipefail

echo "This will install idok on your computer."
echo "Select installation type"

select choice in \
	"Install for the current user ($HOME/.local/bin)" \
	"Install for all users in /usr/local/bin (will use sudo)" \
	"Cancel"
do
	case $REPLY in
		1)
			DIR="$HOME/.local/bin"
			PREFIX=()
			break
			;;
		2)
			DIR="/usr/local/bin"
			PREFIX=(sudo)
			break
			;;
		3)
			echo "Install cancelled, bye"
			exit 0
			;;
		*)
			echo "Not valid answer"
			;;
	esac
done

os="$(uname -s)"
arch="$(uname -m)"

case "$os" in
	Linux)
		case "$arch" in
			x86_64|amd64) asset="idok-x86_64.gz" ;;
			i386|i486|i586|i686) asset="idok-i686.gz" ;;
			aarch64|arm64) asset="idok-aarch64.gz" ;;
			armv7l|armv7|arm) asset="idok-armv7.gz" ;;
			*)
				echo "Unsupported architecture: $arch"
				exit 1
				;;
		esac
		;;
	Darwin)
		case "$arch" in
			arm64) asset="idok-darwin-arm64.gz" ;;
			x86_64) asset="idok-darwin.gz" ;;
			*)
				echo "Unsupported architecture: $arch"
				exit 1
				;;
		esac
		;;
	FreeBSD)
		case "$arch" in
			amd64) asset="idok-freebsd64.gz" ;;
			i386) asset="idok-freebsd32.gz" ;;
			*)
				echo "Unsupported architecture: $arch"
				exit 1
				;;
		esac
		;;
	*)
		echo "Unsupported system: $os"
		echo "On Windows, download idok.zip from the releases page."
		exit 1
		;;
esac

url="https://github.com/metal3d/idok/releases/latest/download/$asset"

if command -v curl >/dev/null 2>&1; then
	download() { curl -fsSL "$1"; }
elif command -v wget >/dev/null 2>&1; then
	download() { wget -qO- "$1"; }
else
	echo "curl or wget is required to install idok."
	exit 1
fi

echo "Downloading $asset..."
if [ ${#PREFIX[@]} -gt 0 ]; then
	sudo mkdir -p "$DIR"
	download "$url" | gunzip | sudo tee "$DIR/idok" >/dev/null
	sudo chmod +x "$DIR/idok"
else
	mkdir -p "$DIR"
	download "$url" | gunzip > "$DIR/idok"
	chmod +x "$DIR/idok"
fi

echo
echo "Installation ok, idok installed in $DIR"
