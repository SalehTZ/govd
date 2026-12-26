package threads

import (
	"testing"

	"github.com/govdbot/govd/internal/models"
)

func TestExtractorMatchesThreadsURLs(t *testing.T) {
	urls := []string{
		"https://www.threads.net/@zuck/post/DCZXY14P2Yy",
		"https://www.threads.com/@zuck/post/DhBo9uzkuuy?hl=en",
		"https://threads.com/@user/p/DhBo9uzkuuy",
		"https://www.threads.com/t/DhBo9uzkuuy",
	}
	for _, u := range urls {
		m := Extractor.URLPattern.FindStringSubmatch(u)
		if m == nil {
			t.Errorf("URL %q did not match", u)
			continue
		}
		if got := m[Extractor.URLPattern.SubexpIndex("id")]; got == "" {
			t.Errorf("URL %q matched without id", u)
		}
	}
}

func TestFindPostMedia(t *testing.T) {
	html := []byte(`<html><body><script type="application/json">` +
		`{"require":[["ScheduledServerJS",{"data":{"media":{"code":"ABC123","media_type":2,` +
		`"caption":{"text":"hello"},"video_versions":[` +
		`{"url":"https://cdn/1.mp4","width":640,"height":360},` +
		`{"url":"https://cdn/2.mp4","width":1280,"height":720}],` +
		`"image_versions2":{"candidates":[{"url":"https://cdn/1.jpg","width":640,"height":360}]}}}}]]}` +
		`</script></body></html>`)

	post, err := FindPostMedia(html, "ABC123")
	if err != nil {
		t.Fatalf("FindPostMedia failed: %v", err)
	}
	if post.MediaType != mediaTypeVideo {
		t.Fatalf("media type = %d, want %d", post.MediaType, mediaTypeVideo)
	}
	if post.Caption == nil || post.Caption.Text != "hello" {
		t.Fatalf("unexpected caption: %+v", post.Caption)
	}

	media, err := BuildMedia(&models.ExtractorContext{ContentID: "ABC123", Extractor: Extractor}, post)
	if err != nil {
		t.Fatalf("BuildMedia failed: %v", err)
	}
	if len(media.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(media.Items))
	}
	formats := media.Items[0].Formats
	if len(formats) != 1 || formats[0].URL[0] != "https://cdn/2.mp4" {
		t.Fatalf("expected best video format, got %+v", formats)
	}
}

func TestFindPostMediaCarousel(t *testing.T) {
	html := []byte(`<html><body><script type="application/json">` +
		`{"data":{"media":{"code":"CAR1","media_type":8,"carousel_media":[` +
		`{"code":"a","media_type":1,"image_versions2":{"candidates":[{"url":"https://cdn/a.jpg","width":100,"height":50}]}},` +
		`{"code":"b","media_type":2,"video_versions":[{"url":"https://cdn/b.mp4","width":100,"height":50}]}` +
		`]}}}</script></body></html>`)

	post, err := FindPostMedia(html, "CAR1")
	if err != nil {
		t.Fatalf("FindPostMedia failed: %v", err)
	}
	media, err := BuildMedia(&models.ExtractorContext{ContentID: "CAR1", Extractor: Extractor}, post)
	if err != nil {
		t.Fatalf("BuildMedia failed: %v", err)
	}
	if len(media.Items) != 2 {
		t.Fatalf("items = %d, want 2", len(media.Items))
	}
	if len(media.Items[0].Formats) != 1 || len(media.Items[1].Formats) != 1 {
		t.Fatalf("expected one format per carousel item")
	}
}
