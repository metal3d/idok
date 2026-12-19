package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"strings"
	"time"
)

const TICK_CHECK = 1

// Kodi may need some seconds before a player becomes active
const START_TIMEOUT = 60

// number of checks without active player before we consider that the media
// has finished, as there is none for a short time when Kodi changes media
const STOP_CHECKS = 3

// response of get players
type itemresp struct {
	ID      int              `json:"id"`
	Jsonrpc string           `json:"jsonrpc"`
	Result  []map[string]any `json:"result"`
}

// Send the play command to Kodi/XBMC, wait for the end of the media and exit.
// It is called in a goroutine beside the server, that never returns.
func Send(scheme, host, file string, port int) {

	u := url.URL{Path: file}
	file = u.String()
	addr := fmt.Sprintf("%s://%s:%d/%s", scheme, host, port, file)

	r, err := httpClient.Post(GlobalConfig.JsonRPC, "application/json", strings.NewReader(fmt.Sprintf(BODY, addr)))
	if err != nil {
		log.Fatal(err)
	}
	response, err := io.ReadAll(r.Body)
	r.Body.Close()
	if err != nil {
		log.Println(err)
	}
	log.Println(string(response))

	// handle CTRL+C to stop
	go OnQuit()

	// and wait media end
	<-checkPlaying()
	log.Println("Playback stopped on Kodi, exiting")
	os.Exit(0)
}

// send basic stream...
func SendBasicStream(uri string, local bool) <-chan int {
	body := fmt.Sprintf(BODY, uri)

	r, err := httpClient.Post(GlobalConfig.JsonRPC, "application/json", strings.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	response, err := io.ReadAll(r.Body)
	r.Body.Close()
	if err != nil {
		log.Println(err)
	}
	log.Println(string(response))

	// handle CTRL+C to stop
	go OnQuit()

	// and wait the end of media
	return checkPlaying()
}

// Ask to play youtube video.
func PlayYoutube(vidid string) <-chan int {

	r, err := httpClient.Post(GlobalConfig.JsonRPC, "application/json", strings.NewReader(fmt.Sprintf(YOUTUBEAPI, vidid)))
	if err != nil {
		log.Fatal(err)
	}
	response, err := io.ReadAll(r.Body)
	r.Body.Close()
	if err != nil {
		log.Println(err)
	}
	log.Println(string(response))

	// handle CTRL+C to stop
	go OnQuit()

	return checkPlaying()
}

// test if media is playing, write 1 in returned chan when media has finished
// or if it didn't start after START_TIMEOUT seconds.
func checkPlaying() <-chan int {
	c := make(chan int, 1)
	go func() {
		ticker := time.NewTicker(TICK_CHECK * time.Second)
		defer ticker.Stop()

		start := time.Now()
		seen := false
		empty := 0
		for range ticker.C {
			if !seen && time.Since(start) > START_TIMEOUT*time.Second {
				log.Println("Kodi didn't start to play")
				c <- 1
				return
			}
			resp, err := getActivePlayer()
			if err != nil {
				continue
			}
			if len(resp.Result) > 0 {
				seen = true
				empty = 0
				continue
			}
			empty++
			if seen && empty >= STOP_CHECKS {
				c <- 1
				return
			}
		}
	}()
	return c
}

// return active player from XBMC.
func getActivePlayer() (*itemresp, error) {
	resp := &itemresp{}
	resp.Result = make([]map[string]any, 0)
	r, err := httpClient.Post(GlobalConfig.JsonRPC, "application/json", strings.NewReader(GETPLAYERBODY))
	if err != nil {
		return resp, err
	}
	defer r.Body.Close()
	err = json.NewDecoder(r.Body).Decode(resp)
	return resp, err
}
