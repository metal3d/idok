
VERSION=$(shell git describe --tags)
OPTS=-ldflags '-X main.VERSION=$(VERSION)'

version:
	go run $(OPTS) idok.go -version

test:
	go test ./...

all: _prepare linux32 linux64 linuxarm64 linuxarmv7 darwin darwinarm64 freebsd64 freebsd32 windows pack

_prepare: clean
	mkdir dist

darwin:
	GOOS=darwin go build $(OPTS) -o idok-darwin idok.go

darwinarm64:
	GOOS=darwin GOARCH=arm64 go build $(OPTS) -o idok-darwin-arm64 idok.go

linux32:
	GOARCH=386 go build $(OPTS) -o idok-i686 idok.go
	strip idok-i686

linux64:
	go build $(OPTS) -o idok-x86_64 idok.go
	strip idok-x86_64

linuxarm64:
	GOARCH=arm64 go build $(OPTS) -o idok-aarch64 idok.go

linuxarmv7:
	GOARCH=arm GOARM=7 go build $(OPTS) -o idok-armv7 idok.go

freebsd32:
	GOOS=freebsd GOARCH=386 go build $(OPTS) -o idok-freebsd32 idok.go

freebsd64:
	GOOS=freebsd GOARCH=amd64 go build $(OPTS) -o idok-freebsd64 idok.go

windows:
	GOOS=windows go build $(OPTS) -o idok.exe idok.go

pack:
	mv idok-* idok.exe dist
	cd dist && \
	gzip idok-i686 && \
	gzip idok-x86_64 && \
	gzip idok-aarch64 && \
	gzip idok-armv7 && \
	gzip idok-darwin && \
	gzip idok-darwin-arm64 && \
	gzip idok-freebsd32 && \
	gzip idok-freebsd64 && \
	zip idok idok.exe && \
	rm idok.exe

clean:
	rm -rf dist

deploy:
	scp -C idok*.zip idok*.gz root@metal3d.org:/var/www/dists/
