package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type Release struct {
	Url     string `json:"html_url"`
	TagName string `json:"tag_name"`
	Pre     bool   `json:"prerelease"`
}

const REPO = "https://api.github.com/repos/metal3d/idok/releases"

func CheckRelease() (*Release, error) {
	resp, err := httpClient.Get(REPO)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned %s", resp.Status)
	}

	releases := []Release{}
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return nil, err
	}
	for i := range releases {
		if !releases[i].Pre {
			return &releases[i], nil
		}
	}
	return nil, errors.New("no stable release found")
}
