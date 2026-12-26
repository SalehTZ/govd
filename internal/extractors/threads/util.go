package threads

import (
	"bytes"
	"fmt"

	"github.com/PuerkitoBio/goquery"
	"github.com/bytedance/sonic"
	"github.com/govdbot/govd/internal/database"
	"github.com/govdbot/govd/internal/models"
	"github.com/govdbot/govd/internal/util"
)

var headers = map[string]string{
	"User-Agent":                "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Accept":                    "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8",
	"Accept-Language":           "en-US,en;q=0.9",
	"Sec-Ch-Ua":                 `"Chromium";v="131", "Not_A Brand";v="24"`,
	"Sec-Ch-Ua-Mobile":          "?0",
	"Sec-Ch-Ua-Platform":        `"Linux"`,
	"Sec-Fetch-Dest":            "document",
	"Sec-Fetch-Mode":            "navigate",
	"Sec-Fetch-Site":            "none",
	"Sec-Fetch-User":            "?1",
	"Upgrade-Insecure-Requests": "1",
}

// FindPostMedia extracts the Threads post data embedded in the page's
// application/json script tags.
func FindPostMedia(body []byte, code string) (*PostMedia, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed parsing HTML: %w", err)
	}

	var post *PostMedia

	doc.Find(`script[type="application/json"]`).EachWithBreak(func(_ int, s *goquery.Selection) bool {
		var data any
		if err := sonic.ConfigFastest.Unmarshal([]byte(s.Text()), &data); err != nil {
			return true
		}
		media := findMediaMap(data, code)
		if media == nil {
			return true
		}
		encoded, err := sonic.ConfigFastest.Marshal(media)
		if err != nil {
			return true
		}
		var parsed PostMedia
		if err := sonic.ConfigFastest.Unmarshal(encoded, &parsed); err != nil {
			return true
		}
		post = &parsed
		return false
	})

	if post == nil {
		return nil, util.ErrUnavailable
	}
	return post, nil
}

func findMediaMap(node any, code string) map[string]any {
	switch v := node.(type) {
	case map[string]any:
		if c, ok := v["code"].(string); ok && c == code {
			if _, ok := v["media_type"]; ok {
				return v
			}
		}
		for _, child := range v {
			if m := findMediaMap(child, code); m != nil {
				return m
			}
		}
	case []any:
		for _, child := range v {
			if m := findMediaMap(child, code); m != nil {
				return m
			}
		}
	}
	return nil
}

// BuildMedia converts a parsed Threads post into a govd media object.
func BuildMedia(ctx *models.ExtractorContext, post *PostMedia) (*models.Media, error) {
	media := ctx.NewMedia()
	if post.Caption != nil {
		media.SetCaption(post.Caption.Text)
	}

	switch post.MediaType {
	case mediaTypeImage:
		addPhoto(media, post)
	case mediaTypeVideo:
		addVideo(media, post)
	case mediaTypeCarousel:
		for _, item := range post.CarouselMedia {
			if item == nil {
				continue
			}
			switch item.MediaType {
			case mediaTypeImage:
				addPhoto(media, item)
			case mediaTypeVideo:
				addVideo(media, item)
			}
		}
	}

	if len(media.Items) == 0 {
		return nil, util.ErrUnavailable
	}
	return media, nil
}

func addPhoto(media *models.Media, post *PostMedia) {
	candidate := bestImage(post)
	if candidate == nil {
		return
	}
	item := media.NewItem()
	item.AddFormats(&models.MediaFormat{
		Type:     database.MediaTypePhoto,
		FormatID: "image",
		URL:      []string{candidate.URL},
		Width:    candidate.Width,
		Height:   candidate.Height,
	})
}

func addVideo(media *models.Media, post *PostMedia) {
	video := bestVideo(post)
	if video == nil {
		return
	}
	item := media.NewItem()
	item.AddFormats(&models.MediaFormat{
		Type:       database.MediaTypeVideo,
		FormatID:   "video",
		URL:        []string{video.URL},
		VideoCodec: database.MediaCodecAvc,
		AudioCodec: database.MediaCodecAac,
		Width:      video.Width,
		Height:     video.Height,
	})
}

func bestVideo(post *PostMedia) *VideoVersion {
	var best *VideoVersion
	for _, v := range post.VideoVersions {
		if v == nil || v.URL == "" {
			continue
		}
		if best == nil || int64(v.Width)*int64(v.Height) > int64(best.Width)*int64(best.Height) {
			best = v
		}
	}
	return best
}

func bestImage(post *PostMedia) *ImageCandidate {
	if post.ImageVersions2 == nil {
		return nil
	}
	var best *ImageCandidate
	for _, c := range post.ImageVersions2.Candidates {
		if c == nil || c.URL == "" {
			continue
		}
		if best == nil || int64(c.Width)*int64(c.Height) > int64(best.Width)*int64(best.Height) {
			best = c
		}
	}
	return best
}
