package threads

type PostMedia struct {
	Code           string          `json:"code"`
	MediaType      int             `json:"media_type"`
	Caption        *Caption        `json:"caption"`
	VideoVersions  []*VideoVersion `json:"video_versions"`
	ImageVersions2 *ImageVersions  `json:"image_versions2"`
	CarouselMedia  []*PostMedia    `json:"carousel_media"`
}

type Caption struct {
	Text string `json:"text"`
}

type VideoVersion struct {
	URL    string `json:"url"`
	Width  int32  `json:"width"`
	Height int32  `json:"height"`
}

type ImageVersions struct {
	Candidates []*ImageCandidate `json:"candidates"`
}

type ImageCandidate struct {
	URL    string `json:"url"`
	Width  int32  `json:"width"`
	Height int32  `json:"height"`
}

const (
	mediaTypeImage    = 1
	mediaTypeVideo    = 2
	mediaTypeCarousel = 8
)
