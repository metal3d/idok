package utils

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

// when quiting (CTRL+C for example) - tell to XBMC to stop.
func OnQuit() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	<-ctx.Done()

	fmt.Println("Quiting")
	resp, _ := getActivePlayer()
	var playerid int
	for _, result := range resp.Result {
		// TODO maybe result["playerid"] is ok...
		for key, val := range result {
			if key == "playerid" {
				if id, ok := val.(float64); ok {
					playerid = int(id)
				}
			}
		}
	}
	// tell to Kodi to stop
	if r, err := httpClient.Post(GlobalConfig.JsonRPC, "application/json", strings.NewReader(fmt.Sprintf(STOPBODY, playerid))); err == nil {
		r.Body.Close()
	}
	os.Exit(0)
}
