package tunnel

import (
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/metal3d/idok/utils"
	"golang.org/x/crypto/ssh"
)

// SshHTTPForward digs a tunnel to xbmc/kodi, then open a port and bind socket to
// the local http server
func SshHTTPForward(config *ssh.ClientConfig, file, dir string) {

	sshClientConn, err := ssh.Dial("tcp", net.JoinHostPort(utils.GlobalConfig.Target, strconv.Itoa(utils.GlobalConfig.Sshport)), config)
	if err != nil {
		log.Fatal(err)
	}

	sshConn, dport, err := listenRandomPort(sshClientConn)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Listening port on raspberry: ", dport)

	// now serve file and optional sidecar subtitle
	fullpath := filepath.Join(dir, file)
	subtitlePath, hasSubtitle := utils.FindSubtitle(fullpath)
	subtitleName := ""
	if hasSubtitle {
		subtitleName = filepath.Base(subtitlePath)
	}

	// send xbmc the file query
	go utils.SendWithSubtitle("http", "localhost", file, dport, subtitleName)

	if err := http.Serve(sshConn, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hasSubtitle && r.URL.Path == "/"+subtitleName {
			w.Header().Set("Content-Type", "text/vtt")
			http.ServeFile(w, r, subtitlePath)
			return
		}
		http.ServeFile(w, r, fullpath)
	})); err != nil {
		log.Fatal(err)
	}
}

// SshForwardStdin reads stdin and stream this to distant socket
// through SSH tunnel
func SshForwardStdin(config *ssh.ClientConfig) {

	sshClientConn, err := ssh.Dial("tcp", net.JoinHostPort(utils.GlobalConfig.Target, strconv.Itoa(utils.GlobalConfig.Sshport)), config)
	if err != nil {
		log.Fatal(err)
	}

	sshConn, dport, err := listenRandomPort(sshClientConn)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Listening port on the target: ", dport)

	// send xbmc the file query
	go utils.Send("tcp", "127.0.0.1", "", dport)
	c, err := sshConn.Accept()
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()
	if _, err := io.Copy(c, os.Stdin); err != nil {
		log.Fatal(err)
	}
}

// listenRandomPort asks the remote SSH server to open a random port on its
// loopback interface. Dropbear refuses ":0" to pick a random port, so we
// choose the port ourselves and retry on conflicts.
func listenRandomPort(client *ssh.Client) (net.Listener, int, error) {
	var lastErr error
	for range 500 {
		dport := 10000 + rand.IntN(9999)
		listener, err := client.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", dport))
		if err == nil {
			return listener, dport, nil
		}
		lastErr = err
	}
	return nil, 0, fmt.Errorf("unable to listen on a remote port after 500 tries: %w", lastErr)
}
