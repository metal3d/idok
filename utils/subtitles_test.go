package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindSubtitle(t *testing.T) {
	dir := t.TempDir()
	media := filepath.Join(dir, "movie.mp4")
	if err := os.WriteFile(media, []byte("media"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, ok := FindSubtitle(media); ok {
		t.Fatal("FindSubtitle found a subtitle when none exists")
	}

	vtt := filepath.Join(dir, "movie.vtt")
	if err := os.WriteFile(vtt, []byte("WEBVTT"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, ok := FindSubtitle(media)
	if !ok || got != vtt {
		t.Fatalf("FindSubtitle(%q) = (%q, %v), want (%q, true)", media, got, ok, vtt)
	}

	// A .VTT sidecar is also supported.
	upper := filepath.Join(dir, "upper.mkv")
	if err := os.WriteFile(upper, []byte("media"), 0o600); err != nil {
		t.Fatal(err)
	}
	upperVTT := filepath.Join(dir, "upper.VTT")
	if err := os.WriteFile(upperVTT, []byte("WEBVTT"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, ok = FindSubtitle(upper)
	if !ok || got != upperVTT {
		t.Fatalf("FindSubtitle(%q) = (%q, %v), want (%q, true)", upper, got, ok, upperVTT)
	}

	// A directory with the same name is not a subtitle file.
	dirMedia := filepath.Join(dir, "show.mp4")
	if err := os.WriteFile(dirMedia, []byte("media"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "show.vtt"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, ok := FindSubtitle(dirMedia); ok {
		t.Fatal("FindSubtitle accepted a directory as subtitle")
	}
}
