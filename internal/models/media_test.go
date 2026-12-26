package models

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/govdbot/govd/internal/database"
)

func TestGetFileNameTruncatesLongTitles(t *testing.T) {
	f := &MediaFormat{
		Type:       database.MediaTypeAudio,
		AudioCodec: database.MediaCodecAac,
		Title:      strings.Repeat("タイトル", 100),
		Artist:     strings.Repeat("アーティスト", 100),
	}
	name := f.GetFileName()
	if len(name) > 255 {
		t.Fatalf("filename is %d bytes, want <= 255", len(name))
	}
	if !utf8.ValidString(name) {
		t.Fatalf("filename is not valid UTF-8")
	}
	if !strings.HasSuffix(name, ".m4a") {
		t.Fatalf("filename %q missing extension", name)
	}
}

func TestGetFileNameSanitizesInvalidChars(t *testing.T) {
	f := &MediaFormat{
		Type:       database.MediaTypeAudio,
		AudioCodec: database.MediaCodecAac,
		Title:      `a/b\c:d*e?f"g<h>i|j`,
		Artist:     "artist",
	}
	name := f.GetFileName()
	for _, r := range []string{"/", "\\", ":", "*", "?", `"`, "<", ">", "|"} {
		if strings.Contains(name, r) {
			t.Errorf("filename %q contains invalid character %q", name, r)
		}
	}
}
