package utils

import "testing"

func TestIsYoutubeURL(t *testing.T) {
	tests := []struct {
		query   string
		wantOK  bool
		wantVID string
	}{
		{"https://www.youtube.com/watch?v=o5snlP8Y5GY", true, "o5snlP8Y5GY"},
		{"https://youtube.com/watch?v=abc123", true, "abc123"},
		{"https://youtu.be/abc123", true, "abc123"},
		{"https://youtu.be/abc123?t=42", true, "abc123"},
		{"https://example.com/video", false, ""},
		{"/path/to/video.mp4", false, ""},
		{"not a url", false, ""},
	}

	for _, tt := range tests {
		ok, vid := IsYoutubeURL(tt.query)
		if ok != tt.wantOK || vid != tt.wantVID {
			t.Errorf("IsYoutubeURL(%q) = (%v, %q), want (%v, %q)", tt.query, ok, vid, tt.wantOK, tt.wantVID)
		}
	}
}

func TestIsOtherScheme(t *testing.T) {
	tests := []struct {
		query       string
		wantScheme  bool
		wantIsLocal bool
	}{
		{"http://example.com/video.mp4", true, false},
		{"rtsp://192.168.1.10/stream", true, false},
		{"http://localhost/video.mp4", true, true},
		{"http://127.0.0.1/video.mp4", true, true},
		{"/path/to/video.mp4", false, false},
	}

	for _, tt := range tests {
		isscheme, islocal := IsOtherScheme(tt.query)
		if isscheme != tt.wantScheme || islocal != tt.wantIsLocal {
			t.Errorf("IsOtherScheme(%q) = (%v, %v), want (%v, %v)", tt.query, isscheme, islocal, tt.wantScheme, tt.wantIsLocal)
		}
	}
}
