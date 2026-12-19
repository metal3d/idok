// This package gives method to send streams as an http server.
package asserver

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"

	"github.com/metal3d/idok/utils"
)

// Open a port locally and tell to kodi to stream
// from this port
func HttpServe(file, dir string, port int) {

	localip, err := utils.GetLocalInterfaceIP()
	log.Println(localip)
	if err != nil {
		log.Fatal(err)
	}

	// handle file http response
	fullpath := filepath.Join(dir, file)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, fullpath)
	})

	// Bind the local port before telling Kodi to fetch the media.
	ln, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", port))
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()

	// send xbmc the file query
	go utils.Send("http", localip, file, port)

	log.Fatal(http.Serve(ln, mux))
}

// Serve STDIN stream from a local port
func TCPServeStdin(port int) {

	localip, err := utils.GetLocalInterfaceIP()
	log.Println(localip)
	if err != nil {
		log.Fatal(err)
	}

	con, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", port))
	if err != nil {
		log.Fatal(err)
	}
	defer con.Close()

	// send xbmc the file query
	go utils.Send("tcp", localip, "", port)
	c, err := con.Accept()
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()
	if _, err := io.Copy(c, os.Stdin); err != nil {
		log.Fatal(err)
	}
}
