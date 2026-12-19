package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
)

type activePlayer struct {
	PlayerID   int    `json:"playerid"`
	Type       string `json:"type"`
	PlayerType string `json:"playertype"`
}

func kodiCall(method string, params any, result any) error {
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  params,
	})
	if err != nil {
		return err
	}

	r, err := httpClient.Post(GlobalConfig.JsonRPC, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer r.Body.Close()

	response, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}

	var envelope struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(response, &envelope); err != nil {
		return fmt.Errorf("unexpected Kodi response %q: %w", string(response), err)
	}
	if envelope.Error != nil {
		return fmt.Errorf("Kodi error %d: %s", envelope.Error.Code, envelope.Error.Message)
	}
	if result != nil && len(envelope.Result) > 0 {
		if err := json.Unmarshal(envelope.Result, result); err != nil {
			return err
		}
	}
	return nil
}

func activePlayers() ([]activePlayer, error) {
	var players []activePlayer
	if err := kodiCall("Player.GetActivePlayers", map[string]any{}, &players); err != nil {
		return nil, err
	}
	return players, nil
}

func playlistCount(playlistID int) (int, error) {
	var result struct {
		Limits struct {
			Total int `json:"total"`
		} `json:"limits"`
	}
	if err := kodiCall("Playlist.GetItems", map[string]any{"playlistid": playlistID}, &result); err != nil {
		return 0, err
	}
	return result.Limits.Total, nil
}

func addToPlaylist(playlistID int, item string) error {
	return kodiCall("Playlist.Add", map[string]any{
		"playlistid": playlistID,
		"item":       map[string]any{"file": item},
	}, nil)
}

func openPlaylist(playlistID, position int) error {
	return kodiCall("Player.Open", map[string]any{
		"item": map[string]any{
			"playlistid": playlistID,
			"position":   position,
		},
	}, nil)
}

// QueueMedia adds item to a Kodi playlist. If nothing is currently playing,
// playback starts from the newly queued item. Otherwise the current playback
// is left untouched.
func QueueMedia(item string, playlistID int) error {
	players, err := activePlayers()
	if err != nil {
		return err
	}

	position := 0
	if len(players) == 0 {
		position, err = playlistCount(playlistID)
		if err != nil {
			return err
		}
	}

	if err := addToPlaylist(playlistID, item); err != nil {
		return err
	}
	log.Println("Queued on Kodi:", item)

	if len(players) == 0 {
		if err := openPlaylist(playlistID, position); err != nil {
			return err
		}
		log.Println("Playlist was idle, started playback")
	}
	return nil
}

// YoutubePluginURL returns the Kodi plugin URI for a YouTube video ID.
func YoutubePluginURL(vid string) string {
	return fmt.Sprintf("plugin://plugin.video.youtube/play/?video_id=%s", vid)
}
