package tiktok

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/govdbot/govd/internal/database"
	"github.com/govdbot/govd/internal/models"
	"github.com/govdbot/govd/internal/util"
)

var VMExtractor = &models.Extractor{
	ID:          "tiktok",
	DisplayName: "TikTok VM",

	URLPattern: regexp.MustCompile(`https:\/\/((?:vm|vt|www)\.)?(vx)?tiktok\.com\/(?:t\/)?(?P<id>[a-zA-Z0-9-]+)`),
	Host:       []string{"tiktok", "vxtiktok"},
	Redirect:   true,

	GetFunc: func(ctx *models.ExtractorContext) (*models.ExtractorResponse, error) {
		redirectURL, err := ctx.FetchLocation(ctx.ContentURL, nil)
		if err != nil {
			return nil, err
		}
		parsedURL, err := url.Parse(redirectURL)
		if err != nil {
			return nil, fmt.Errorf("failed to parse redirect url: %w", err)
		}

		if parsedURL.Path == "/login" {
			ctx.Debugf("tiktok is geo restricted in your region, attemping bypass...")
			realURL := parsedURL.Query().Get("redirect_url")
			if realURL == "" {
				return nil, util.ErrGeoRestrictedContent
			}
			return &models.ExtractorResponse{
				URL: realURL,
			}, nil
		}
		return &models.ExtractorResponse{
			URL: redirectURL,
		}, nil
	},
}

var Extractor = &models.Extractor{
	ID:          "tiktok",
	DisplayName: "TikTok",

	URLPattern: regexp.MustCompile(`https?:\/\/((www|m)\.)?(vx)?tiktok\.com\/((?:embed|@[\w\.-]*)\/)?(v(ideo)?|p(hoto)?)\/(?P<id>[0-9]+)`),
	Host:       []string{"tiktok", "vxtiktok"},

	GetFunc: func(ctx *models.ExtractorContext) (*models.ExtractorResponse, error) {
		media, err := GetMedia(ctx)
		if err != nil {
			return nil, err
		}
		return &models.ExtractorResponse{
			URL:   ctx.ContentURL,
			Media: media,
		}, nil
	},
}

func GetMedia(ctx *models.ExtractorContext) (*models.Media, error) {
	var details *WebItemStruct
	var cookies []*http.Cookie
	var err error

	// sometimes web page just returns a
	// login page, so we need to retry
	// a few times to get the correct page
	for range 5 {
		details, cookies, err = GetVideoWeb(ctx)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get from web: %w", err)
	}

	media := ctx.NewMedia()
	media.SetCaption(details.Desc)

	isImageSlide := details.ImagePost != nil
	if !isImageSlide {
		item := media.NewItem()
		video := details.Video
		downloadSettings := &models.DownloadSettings{
			// avoid 403 error for videos
			Cookies: cookies,
		}

		// bitrateInfo lists every available encode, including the full-HD
		// ones that the web player's default playAddr may not expose.
		for _, info := range video.BitrateInfo {
			if info == nil || info.PlayAddr == nil || len(info.PlayAddr.URLList) == 0 {
				continue
			}
			formatID := info.PlayAddr.URLKey
			if formatID == "" {
				formatID = info.GearName
			}
			if formatID == "" {
				formatID = info.PlayAddr.URI
			}
			if formatID == "" {
				formatID = "video"
			}
			width, height := info.PlayAddr.Width, info.PlayAddr.Height
			if width == 0 && height == 0 {
				width, height = video.Width, video.Height
			}
			item.AddFormats(&models.MediaFormat{
				Type:             database.MediaTypeVideo,
				FormatID:         formatID,
				URL:              info.PlayAddr.URLList,
				VideoCodec:       codecFromString(info.CodecType),
				AudioCodec:       database.MediaCodecAac,
				Width:            width,
				Height:           height,
				Bitrate:          info.Bitrate,
				Duration:         video.Duration,
				DownloadSettings: downloadSettings,
			})
		}

		// fall back to the default play address if bitrateInfo gave us nothing
		if len(item.Formats) == 0 && video.PlayAddr != nil {
			item.AddFormats(&models.MediaFormat{
				Type:             database.MediaTypeVideo,
				FormatID:         video.PlayAddr.URI,
				URL:              video.PlayAddr.URLList,
				VideoCodec:       database.MediaCodecAvc,
				AudioCodec:       database.MediaCodecAac,
				Width:            video.PlayAddr.Width,
				Height:           video.PlayAddr.Height,
				Duration:         video.Duration,
				DownloadSettings: downloadSettings,
			})
		}

		if len(item.Formats) == 0 {
			return nil, util.ErrUnavailable
		}
		return media, nil
	} else {
		images := details.ImagePost.Images
		for _, image := range images {
			item := media.NewItem()
			item.AddFormats(&models.MediaFormat{
				Type:     database.MediaTypePhoto,
				FormatID: "image",
				URL:      image.URL.URLList,
			})
		}
		return media, nil
	}
}

func codecFromString(codec string) database.MediaCodec {
	switch strings.ToLower(codec) {
	case "h264", "avc", "avc1":
		return database.MediaCodecAvc
	case "bytevc1", "h265", "hevc", "hev1", "hvc1":
		return database.MediaCodecHevc
	case "av1":
		return database.MediaCodecAv1
	case "vp9":
		return database.MediaCodecVp9
	default:
		return database.MediaCodecAvc
	}
}
