package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var idokBinary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "idok-integration-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	idokBinary = filepath.Join(dir, "idok")
	if runtime.GOOS == "windows" {
		idokBinary += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", idokBinary, ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "unable to build idok:", err)
		os.RemoveAll(dir)
		os.Exit(1)
	}

	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type playlistAddRequest struct {
	PlaylistID int
	Item       string
}

type playlistOpenRequest struct {
	PlaylistID int
	Position   int
}

type subtitleRequest struct {
	PlayerID int
	Subtitle string
}

// fakeKodi implements just enough of Kodi's JSON-RPC API for integration
// tests. It reports a player as active for stopAfter after Player.Open, then
// returns no active player so idok can exit on its own.
type fakeKodi struct {
	server        *httptest.Server
	opened        chan string
	subtitles     chan subtitleRequest
	checked       chan struct{}
	stopped       chan struct{}
	playlistAdds  chan playlistAddRequest
	playlistOpens chan playlistOpenRequest
	playing       atomic.Bool
	stopAfter     time.Duration

	mu        sync.Mutex
	playlists map[int][]string
}

func newFakeKodi(t *testing.T, stopAfter time.Duration) *fakeKodi {
	t.Helper()

	f := &fakeKodi{
		opened:        make(chan string, 4),
		subtitles:     make(chan subtitleRequest, 4),
		checked:       make(chan struct{}, 16),
		stopped:       make(chan struct{}, 4),
		playlistAdds:  make(chan playlistAddRequest, 4),
		playlistOpens: make(chan playlistOpenRequest, 4),
		stopAfter:     stopAfter,
		playlists:     make(map[int][]string),
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeKodi) handle(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Method string `json:"method"`
		Params struct {
			PlaylistID int `json:"playlistid"`
			Item       struct {
				File       string `json:"file"`
				PlaylistID *int   `json:"playlistid"`
				Position   int    `json:"position"`
			} `json:"item"`
			PlayerID int    `json:"playerid"`
			Subtitle string `json:"subtitle"`
		} `json:"params"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	switch req.Method {
	case "Player.Open":
		f.playing.Store(true)
		if req.Params.Item.File != "" {
			select {
			case f.opened <- req.Params.Item.File:
			default:
			}
		} else if req.Params.Item.PlaylistID != nil {
			select {
			case f.playlistOpens <- playlistOpenRequest{
				PlaylistID: *req.Params.Item.PlaylistID,
				Position:   req.Params.Item.Position,
			}:
			default:
			}
		}
		if f.stopAfter > 0 {
			time.AfterFunc(f.stopAfter, func() {
				f.playing.Store(false)
			})
		}
		fmt.Fprint(w, `{"id":1,"jsonrpc":"2.0","result":"OK"}`)
	case "Player.AddSubtitle":
		select {
		case f.subtitles <- subtitleRequest{PlayerID: req.Params.PlayerID, Subtitle: req.Params.Subtitle}:
		default:
		}
		fmt.Fprint(w, `{"id":1,"jsonrpc":"2.0","result":"OK"}`)
	case "Player.GetActivePlayers":
		select {
		case f.checked <- struct{}{}:
		default:
		}
		if f.playing.Load() {
			fmt.Fprint(w, `{"id":1,"jsonrpc":"2.0","result":[{"playerid":1,"type":"video"}]}`)
		} else {
			fmt.Fprint(w, `{"id":1,"jsonrpc":"2.0","result":[]}`)
		}
	case "Player.Stop":
		f.playing.Store(false)
		select {
		case f.stopped <- struct{}{}:
		default:
		}
		fmt.Fprint(w, `{"id":1,"jsonrpc":"2.0","result":"OK"}`)
	case "Playlist.GetItems":
		f.mu.Lock()
		total := len(f.playlists[req.Params.PlaylistID])
		f.mu.Unlock()
		fmt.Fprintf(w, `{"id":1,"jsonrpc":"2.0","result":{"items":[],"limits":{"start":0,"end":%d,"total":%d}}}`, total, total)
	case "Playlist.Add":
		item := req.Params.Item.File
		f.mu.Lock()
		f.playlists[req.Params.PlaylistID] = append(f.playlists[req.Params.PlaylistID], item)
		f.mu.Unlock()
		select {
		case f.playlistAdds <- playlistAddRequest{PlaylistID: req.Params.PlaylistID, Item: item}:
		default:
		}
		fmt.Fprint(w, `{"id":1,"jsonrpc":"2.0","result":"OK"}`)
	default:
		http.Error(w, "unknown JSON-RPC method: "+req.Method, http.StatusBadRequest)
	}
}

func (f *fakeKodi) hostPort(t *testing.T) (string, int) {
	t.Helper()
	u, err := url.Parse(f.server.URL)
	if err != nil {
		t.Fatal(err)
	}
	host, portStr, err := net.SplitHostPort(u.Host)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatal(err)
	}
	return host, port
}

func (f *fakeKodi) waitOpened(t *testing.T) string {
	t.Helper()
	select {
	case media := <-f.opened:
		return media
	case <-time.After(5 * time.Second):
		t.Fatal("Kodi did not receive Player.Open")
		return ""
	}
}

func (f *fakeKodi) waitPlaylistAdd(t *testing.T) playlistAddRequest {
	t.Helper()
	select {
	case add := <-f.playlistAdds:
		return add
	case <-time.After(5 * time.Second):
		t.Fatal("Kodi did not receive Playlist.Add")
		return playlistAddRequest{}
	}
}

func (f *fakeKodi) waitPlaylistOpen(t *testing.T) playlistOpenRequest {
	t.Helper()
	select {
	case open := <-f.playlistOpens:
		return open
	case <-time.After(5 * time.Second):
		t.Fatal("Kodi did not receive Player.Open for playlist")
		return playlistOpenRequest{}
	}
}

func (f *fakeKodi) waitSubtitle(t *testing.T) subtitleRequest {
	t.Helper()
	select {
	case sub := <-f.subtitles:
		return sub
	case <-time.After(5 * time.Second):
		t.Fatal("Kodi did not receive Player.AddSubtitle")
		return subtitleRequest{}
	}
}

func (f *fakeKodi) args(t *testing.T, extra ...string) []string {
	t.Helper()
	host, port := f.hostPort(t)
	args := []string{
		"-disable-check-release",
		"-target", host,
		"-targetport", strconv.Itoa(port),
	}
	return append(args, extra...)
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

type idokProcess struct {
	cmd  *exec.Cmd
	out  *syncBuffer
	done chan error
}

func startIDOK(t *testing.T, home, workdir string, stdin io.Reader, args ...string) *idokProcess {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)

	cmd := exec.CommandContext(ctx, idokBinary, args...)
	cmd.Dir = workdir
	cmd.Env = append(os.Environ(),
		"HOME="+home,
		"USERPROFILE="+home,
	)
	if stdin != nil {
		cmd.Stdin = stdin
	}
	out := &syncBuffer{}
	cmd.Stdout = out
	cmd.Stderr = out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	p := &idokProcess{cmd: cmd, out: out, done: make(chan error, 1)}
	go func() {
		p.done <- cmd.Wait()
	}()
	return p
}

func (p *idokProcess) wait(t *testing.T) {
	t.Helper()
	select {
	case err := <-p.done:
		if err != nil {
			t.Fatalf("idok exited with error: %v\n%s", err, p.out.String())
		}
	case <-time.After(15 * time.Second):
		_ = p.cmd.Process.Kill()
		t.Fatalf("idok did not exit in time\n%s", p.out.String())
	}
}

func testEnv(t *testing.T) (home, workdir string) {
	t.Helper()
	base := t.TempDir()
	home = filepath.Join(base, "home")
	workdir = filepath.Join(base, "work")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(workdir, 0o700); err != nil {
		t.Fatal(err)
	}
	return home, workdir
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func getWithRetry(t *testing.T, rawURL string, timeout time.Duration) []byte {
	t.Helper()
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		resp, err := client.Get(rawURL)
		if err != nil {
			lastErr = err
			time.Sleep(50 * time.Millisecond)
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			time.Sleep(50 * time.Millisecond)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("unexpected status %s: %s", resp.Status, string(body))
			time.Sleep(50 * time.Millisecond)
			continue
		}
		return body
	}
	t.Fatalf("unable to fetch %s: %v", rawURL, lastErr)
	return nil
}

func TestIntegrationLocalHTTPFile(t *testing.T) {
	t.Parallel()
	f := newFakeKodi(t, 1500*time.Millisecond)
	home, workdir := testEnv(t)

	content := []byte("fake video content")
	mediaPath := filepath.Join(workdir, "sample.mp4")
	if err := os.WriteFile(mediaPath, content, 0o600); err != nil {
		t.Fatal(err)
	}
	subtitleContent := []byte("WEBVTT\n\n00:00:00.000 --> 00:00:02.000\nHello\n")
	subtitlePath := filepath.Join(workdir, "sample.vtt")
	if err := os.WriteFile(subtitlePath, subtitleContent, 0o600); err != nil {
		t.Fatal(err)
	}

	p := startIDOK(t, home, workdir, nil, f.args(t, "-port", strconv.Itoa(freePort(t)), mediaPath)...)
	mediaURL := f.waitOpened(t)

	u, err := url.Parse(mediaURL)
	if err != nil {
		t.Fatal(err)
	}
	if u.Scheme != "http" || u.Path != "/sample.mp4" {
		t.Fatalf("unexpected media URL: %s", mediaURL)
	}
	if got := getWithRetry(t, mediaURL, 5*time.Second); !bytes.Equal(got, content) {
		t.Fatalf("served content = %q, want %q", got, content)
	}

	sub := f.waitSubtitle(t)
	subtitleURL, err := url.Parse(sub.Subtitle)
	if err != nil {
		t.Fatal(err)
	}
	if sub.PlayerID != 1 || subtitleURL.Host != u.Host || subtitleURL.Path != "/sample.vtt" {
		t.Fatalf("unexpected subtitle request: %+v", sub)
	}
	if got := getWithRetry(t, sub.Subtitle, 5*time.Second); !bytes.Equal(got, subtitleContent) {
		t.Fatalf("served subtitle = %q, want %q", got, subtitleContent)
	}
	p.wait(t)
}

func TestIntegrationBasicStream(t *testing.T) {
	t.Parallel()
	f := newFakeKodi(t, 1500*time.Millisecond)
	home, workdir := testEnv(t)

	streamURL := "https://example.com/video.mp4"
	p := startIDOK(t, home, workdir, nil, f.args(t, streamURL)...)
	if got := f.waitOpened(t); got != streamURL {
		t.Fatalf("opened URL = %q, want %q", got, streamURL)
	}
	p.wait(t)
}

func TestIntegrationYoutube(t *testing.T) {
	t.Parallel()
	f := newFakeKodi(t, 1500*time.Millisecond)
	home, workdir := testEnv(t)

	p := startIDOK(t, home, workdir, nil, f.args(t, "https://www.youtube.com/watch?v=abc123")...)
	got := f.waitOpened(t)
	if got != "plugin://plugin.video.youtube/play/?video_id=abc123" {
		t.Fatalf("unexpected YouTube URL: %q", got)
	}
	p.wait(t)
}

func TestIntegrationStdin(t *testing.T) {
	t.Parallel()
	f := newFakeKodi(t, 1500*time.Millisecond)
	home, workdir := testEnv(t)

	content := "stdin video content"
	p := startIDOK(t, home, workdir, strings.NewReader(content),
		f.args(t, "-stdin", "-port", strconv.Itoa(freePort(t)))...)

	rawURL := f.waitOpened(t)
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	if u.Scheme != "tcp" {
		t.Fatalf("unexpected stdin URL scheme: %s", rawURL)
	}

	var conn net.Conn
	deadline := time.Now().Add(3 * time.Second)
	for {
		conn, err = net.DialTimeout("tcp", u.Host, 500*time.Millisecond)
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("unable to connect to idok stdin server %s: %v\n%s", u.Host, err, p.out.String())
		}
		time.Sleep(50 * time.Millisecond)
	}
	defer conn.Close()
	if err := conn.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(conn)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != content {
		t.Fatalf("stdin stream = %q, want %q", got, content)
	}
	p.wait(t)
}

func TestIntegrationConfigAndFlagOverride(t *testing.T) {
	t.Parallel()
	f := newFakeKodi(t, 1500*time.Millisecond)
	home, workdir := testEnv(t)
	host, kodiPort := f.hostPort(t)

	mediaPort := freePort(t)
	// The config file provides the target and local port, but an intentionally
	// wrong JSON-RPC port that the command line must override.
	config := fmt.Sprintf("target = %s\ntargetport = 1\nlocalport = %d\n", host, mediaPort)
	if err := os.WriteFile(filepath.Join(workdir, "idok.conf"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	content := []byte("config file video")
	mediaPath := filepath.Join(workdir, "config.mp4")
	if err := os.WriteFile(mediaPath, content, 0o600); err != nil {
		t.Fatal(err)
	}

	p := startIDOK(t, home, workdir, nil,
		"-disable-check-release",
		"-targetport", strconv.Itoa(kodiPort),
		mediaPath,
	)
	mediaURL := f.waitOpened(t)
	u, err := url.Parse(mediaURL)
	if err != nil {
		t.Fatal(err)
	}
	if u.Port() != strconv.Itoa(mediaPort) {
		t.Fatalf("media URL port = %s, want config localport %d", u.Port(), mediaPort)
	}
	if got := getWithRetry(t, mediaURL, 5*time.Second); !bytes.Equal(got, content) {
		t.Fatalf("served content = %q, want %q", got, content)
	}
	p.wait(t)
}

func TestIntegrationInterruptStopsPlayback(t *testing.T) {
	t.Parallel()
	f := newFakeKodi(t, 0)
	home, workdir := testEnv(t)

	p := startIDOK(t, home, workdir, nil, f.args(t, "https://example.com/live")...)
	f.waitOpened(t)

	select {
	case <-f.checked:
	case <-time.After(5 * time.Second):
		t.Fatal("idok did not poll Kodi for active players")
	}

	if err := p.cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	select {
	case <-f.stopped:
	case <-time.After(5 * time.Second):
		t.Fatalf("Kodi did not receive Player.Stop\n%s", p.out.String())
	}
	p.wait(t)
}

func TestIntegrationQueueWhilePlaying(t *testing.T) {
	t.Parallel()
	f := newFakeKodi(t, 0)
	f.playing.Store(true)
	home, workdir := testEnv(t)

	streamURL := "https://example.com/next-song.mp3"
	p := startIDOK(t, home, workdir, nil, f.args(t, "-queue", "-playlist", "0", streamURL)...)
	p.wait(t)

	add := f.waitPlaylistAdd(t)
	if add.PlaylistID != 0 || add.Item != streamURL {
		t.Fatalf("unexpected Playlist.Add request: %+v", add)
	}
	select {
	case media := <-f.opened:
		t.Fatalf("unexpected Player.Open %q while Kodi was already playing", media)
	case <-f.playlistOpens:
		t.Fatal("unexpected Player.Open for playlist while Kodi was already playing")
	default:
	}
}

func TestIntegrationQueueStartsWhenIdle(t *testing.T) {
	t.Parallel()
	f := newFakeKodi(t, 0)
	f.mu.Lock()
	f.playlists[1] = []string{"http://example.com/old.mp4"}
	f.mu.Unlock()
	home, workdir := testEnv(t)

	videoURL := "https://www.youtube.com/watch?v=abc123"
	p := startIDOK(t, home, workdir, nil, f.args(t, "-queue", videoURL)...)
	p.wait(t)

	add := f.waitPlaylistAdd(t)
	wantItem := "plugin://plugin.video.youtube/play/?video_id=abc123"
	if add.PlaylistID != 1 || add.Item != wantItem {
		t.Fatalf("unexpected Playlist.Add request: %+v", add)
	}
	open := f.waitPlaylistOpen(t)
	if open.PlaylistID != 1 || open.Position != 1 {
		t.Fatalf("unexpected Player.Open request: %+v", open)
	}
}
