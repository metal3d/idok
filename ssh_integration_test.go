package main

import (
	"bytes"
	"crypto/ed25519"
	cryptorand "crypto/rand"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

type testSSHServer struct {
	listener net.Listener
	port     int
	hostKey  ssh.Signer

	mu       sync.Mutex
	conns    map[net.Conn]struct{}
	forwards map[net.Listener]struct{}
}

func newTestSSHServer(t *testing.T, allowedClientKey ssh.PublicKey) *testSSHServer {
	t.Helper()

	_, hostPriv, err := ed25519.GenerateKey(cryptorand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	hostKey, err := ssh.NewSignerFromKey(hostPriv)
	if err != nil {
		t.Fatal(err)
	}

	config := &ssh.ServerConfig{
		PublicKeyCallback: func(c ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if bytes.Equal(key.Marshal(), allowedClientKey.Marshal()) {
				return nil, nil
			}
			return nil, fmt.Errorf("unknown public key")
		},
		PasswordCallback: func(c ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			return nil, fmt.Errorf("password authentication disabled")
		},
	}
	config.AddHostKey(hostKey)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	s := &testSSHServer{
		listener: listener,
		port:     listener.Addr().(*net.TCPAddr).Port,
		hostKey:  hostKey,
		conns:    make(map[net.Conn]struct{}),
		forwards: make(map[net.Listener]struct{}),
	}
	t.Cleanup(s.Close)

	go s.acceptLoop(config)
	return s
}

func (s *testSSHServer) hostKeyLine() string {
	pub := s.hostKey.PublicKey()
	return fmt.Sprintf("[%s]:%d %s %s",
		"127.0.0.1", s.port,
		pub.Type(),
		base64.StdEncoding.EncodeToString(pub.Marshal()))
}

func (s *testSSHServer) acceptLoop(config *ssh.ServerConfig) {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		s.conns[conn] = struct{}{}
		s.mu.Unlock()

		go func() {
			defer func() {
				s.mu.Lock()
				delete(s.conns, conn)
				s.mu.Unlock()
				conn.Close()
			}()

			sconn, chans, reqs, err := ssh.NewServerConn(conn, config)
			if err != nil {
				return
			}
			defer sconn.Close()

			go func() {
				for newChannel := range chans {
					_ = newChannel.Reject(ssh.UnknownChannelType, "not supported")
				}
			}()

			for req := range reqs {
				switch req.Type {
				case "tcpip-forward":
					var payload struct {
						Addr string
						Port uint32
					}
					if err := ssh.Unmarshal(req.Payload, &payload); err != nil {
						req.Reply(false, nil)
						continue
					}
					l, err := net.Listen("tcp", net.JoinHostPort(payload.Addr, strconv.Itoa(int(payload.Port))))
					if err != nil {
						req.Reply(false, nil)
						continue
					}
					s.mu.Lock()
					s.forwards[l] = struct{}{}
					s.mu.Unlock()
					req.Reply(true, nil)
					go s.serveForward(sconn, l, payload.Addr, payload.Port)
				case "cancel-tcpip-forward":
					req.Reply(true, nil)
				default:
					req.Reply(false, nil)
				}
			}
		}()
	}
}

func (s *testSSHServer) serveForward(sconn *ssh.ServerConn, listener net.Listener, addr string, port uint32) {
	for {
		c, err := listener.Accept()
		if err != nil {
			return
		}
		go func() {
			defer c.Close()
			originHost, originPortStr, err := net.SplitHostPort(c.RemoteAddr().String())
			if err != nil {
				return
			}
			originPort, err := strconv.Atoi(originPortStr)
			if err != nil {
				return
			}
			payload := struct {
				Addr       string
				Port       uint32
				OriginAddr string
				OriginPort uint32
			}{
				Addr:       addr,
				Port:       port,
				OriginAddr: originHost,
				OriginPort: uint32(originPort),
			}
			ch, reqs, err := sconn.OpenChannel("forwarded-tcpip", ssh.Marshal(&payload))
			if err != nil {
				return
			}
			go ssh.DiscardRequests(reqs)
			defer ch.Close()

			var wg sync.WaitGroup
			wg.Add(2)
			go func() {
				defer wg.Done()
				_, _ = io.Copy(ch, c)
				_ = ch.CloseWrite()
			}()
			go func() {
				defer wg.Done()
				_, _ = io.Copy(c, ch)
				if tcp, ok := c.(*net.TCPConn); ok {
					_ = tcp.CloseWrite()
				}
			}()
			wg.Wait()
		}()
	}
}

func (s *testSSHServer) Close() {
	_ = s.listener.Close()
	s.mu.Lock()
	for conn := range s.conns {
		_ = conn.Close()
	}
	for listener := range s.forwards {
		_ = listener.Close()
	}
	s.mu.Unlock()
}

func TestIntegrationSSHTunnel(t *testing.T) {
	t.Parallel()

	clientPub, clientPriv, err := ed25519.GenerateKey(cryptorand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	clientPubKey, err := ssh.NewPublicKey(clientPub)
	if err != nil {
		t.Fatal(err)
	}

	server := newTestSSHServer(t, clientPubKey)

	f := newFakeKodi(t, 1500*time.Millisecond)
	home, workdir := testEnv(t)
	sshDir := filepath.Join(home, ".ssh")
	if err := os.MkdirAll(sshDir, 0o700); err != nil {
		t.Fatal(err)
	}

	block, err := ssh.MarshalPrivateKey(clientPriv, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sshDir, "id_ed25519"), pem.EncodeToMemory(block), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sshDir, "known_hosts"), []byte(server.hostKeyLine()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	content := []byte("ssh tunneled video content")
	mediaPath := filepath.Join(workdir, "ssh-sample.mp4")
	if err := os.WriteFile(mediaPath, content, 0o600); err != nil {
		t.Fatal(err)
	}
	subtitleContent := []byte("WEBVTT\n\n00:00:00.000 --> 00:00:02.000\nSSH subtitle\n")
	if err := os.WriteFile(filepath.Join(workdir, "ssh-sample.vtt"), subtitleContent, 0o600); err != nil {
		t.Fatal(err)
	}

	p := startIDOK(t, home, workdir, nil, f.args(t,
		"-ssh",
		"-sshuser", "testuser",
		"-sshpass", "unused",
		"-sshport", strconv.Itoa(server.port),
		mediaPath,
	)...)

	mediaURL := f.waitOpened(t)
	u, err := url.Parse(mediaURL)
	if err != nil {
		t.Fatal(err)
	}
	if u.Scheme != "http" || u.Hostname() != "localhost" || u.Path != "/ssh-sample.mp4" {
		t.Fatalf("unexpected SSH tunnel media URL: %s", mediaURL)
	}
	if got := getWithRetry(t, mediaURL, 5*time.Second); !bytes.Equal(got, content) {
		t.Fatalf("served content = %q, want %q", got, content)
	}
	sub := f.waitSubtitle(t)
	subtitleURL, err := url.Parse(sub.Subtitle)
	if err != nil {
		t.Fatal(err)
	}
	if subtitleURL.Host != u.Host || subtitleURL.Path != "/ssh-sample.vtt" {
		t.Fatalf("unexpected SSH subtitle URL: %s", sub.Subtitle)
	}
	if got := getWithRetry(t, sub.Subtitle, 5*time.Second); !bytes.Equal(got, subtitleContent) {
		t.Fatalf("served subtitle = %q, want %q", got, subtitleContent)
	}
	p.wait(t)
}
