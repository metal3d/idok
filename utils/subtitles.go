package utils

import (
	"os"
	"path/filepath"
	"strings"
)

// FindSubtitle returns the path to a .vtt sidecar file next to mediaPath.
// It looks for the same basename with a .vtt or .VTT extension.
func FindSubtitle(mediaPath string) (string, bool) {
	base := strings.TrimSuffix(mediaPath, filepath.Ext(mediaPath))
	for _, ext := range []string{".vtt", ".VTT"} {
		candidate := base + ext
		if candidate == mediaPath {
			continue
		}
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() {
			return candidate, true
		}
	}
	return "", false
}
