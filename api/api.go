package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"nts-cli/cache"
)

const (
	NTSApiBasePath = "https://www.nts.live/api/v2"
	NTSApiLive     = NTSApiBasePath + "/live"
	NTSApiMixtapes = NTSApiBasePath + "/mixtapes"
)

type LiveResults struct {
	Results []Live `json:"results"`
}

type MixtapeResults struct {
	Results []Mixtape `json:"results"`
}

type Live struct {
	Id          string `json:"channel_name"`
	ChannelName string
	Now         Broadcast `json:"now"`
	Next        Broadcast `json:"next"`
}

type Broadcast struct {
	Title  string              `json:"broadcast_title"`
	Start  time.Time           `json:"start_timestamp"`
	End    time.Time           `json:"end_timestamp"`
	Embeds Embeds              `json:"embeds"`
	Links  []map[string]string `json:"links"`
}

type Mixtape struct {
	Title                  string       `json:"title"`
	Alias                  string       `json:"mixtape_alias"`
	Subtitle               string       `json:"subtitle"`
	Description            string       `json:"description"`
	AudioStreamEndpoint    string       `json:"audio_stream_endpoint"`
	AudioStreamEndpointMp3 string       `json:"audio_stream_endpoint_hls_mp3"`
	AudioStreamEndpointAac string       `json:"audio_stream_endpoint_hls_aac"`
	Media                  MixtapeMedia `json:"media"`
}

type Embeds struct {
	Details Details `json:"details"`
}

type Details struct {
	Status          string              `json:"status"`
	Updated         time.Time           `json:"updated"`
	Name            string              `json:"name"`
	Description     string              `json:"description"`
	DescriptionHTML string              `json:"description_html"`
	Moods           []map[string]string `json:"moods"`
	Genres          []map[string]string `json:"genres"`
	LocationShort   string              `json:"location_short"`
	LocationLong    string              `json:"location_long"`
	Media           BroadcastMedia      `json:"media"`
	Links           []map[string]string `json:"links"`
}

type BroadcastMedia struct {
	BackgroundLarge       string `json:"background_large"`
	BackgroundMediumLarge string `json:"background_medium_large"`
	BackgroundMedium      string `json:"background_medium"`
	BackgroundSmall       string `json:"background_small"`
	BackgroundThumb       string `json:"background_thumb"`
	PictureLarge          string `json:"picture_large"`
	PictureMediumLarge    string `json:"picture_medium_large"`
	PictureMedium         string `json:"picture_medium"`
	PictureSmall          string `json:"picture_small"`
	PictureThumb          string `json:"picture_thumb"`
}

type MixtapeMedia struct {
	AnimationLargeLandscape string `json:"animation_large_landscape"`
	AnimationLargePortrait  string `json:"animation_large_portrait"`
	AnimationThumb          string `json:"animation_thumb"`
	IconBlack               string `json:"icon_black"`
	IconWhite               string `json:"icon_white"`
	PictureLarge            string `json:"picture_large"`
	PictureMedium           string `json:"picture_medium"`
	PictureMediumLarge      string `json:"picture_medium_large"`
	PictureSmall            string `json:"picture_small"`
	PictureThumb            string `json:"picture_thumb"`
}

func (b Broadcast) Slot() string {
	title := strings.ToUpper(b.Title)
	if b.Start.IsZero() || b.End.IsZero() {
		return title
	}
	return fmt.Sprintf(
		"%s-%s %s",
		b.Start.Local().Format("15:04"),
		b.End.Local().Format("15:04"),
		title,
	)
}

func (l Live) Name() string {
	return l.ChannelName
}

func (l Live) Medias() any {
	return l.Now.Embeds.Details.Media
}

func (l Live) NowPlaying() string {
	return l.Now.Slot()
}

func (l Live) FormatInfo() string {
	var info string
	info += l.ChannelName + "\n"
	info += "\n"
	info += l.Now.Slot() + "\n"
	info += "\n"
	info += l.Now.Embeds.Details.Description + "\n"
	info += "\n\n"
	info += fmt.Sprintf("NEXT ON %s\n%s", l.ChannelName, l.Next.Slot())
	return info
}

func (m Mixtape) Name() string {
	return m.Title
}

func (m Mixtape) NowPlaying() string {
	return m.Subtitle
}

func (m Mixtape) Medias() any {
	return m.Media
}

func (m Mixtape) FormatInfo() string {
	var info string
	info += strings.ToUpper(m.Title) + "\n"
	info += "\n"
	info += m.NowPlaying() + "\n"
	info += "\n"
	info += m.Description + "\n"
	return info
}

func (r MixtapeResults) Validate() error {
	if len(r.Results) == 0 {
		return fmt.Errorf("empty results")
	}

	return nil
}

func FetchMixtapeData() (MixtapeResults, error) {
	responseData, err := cache.LoadCache[MixtapeResults](
		func() ([]byte, error) {
			return get(NTSApiMixtapes)
		},
	)
	if err != nil {
		return MixtapeResults{}, fmt.Errorf("fetch mixtape data : %w", err)
	}

	return responseData, nil
}

func FetchLiveData() (LiveResults, error) {
	responseData, err := get(NTSApiLive)
	if err != nil {
		return LiveResults{}, err
	}

	var liveResults LiveResults
	if err := json.Unmarshal(responseData, &liveResults); err != nil {
		return LiveResults{}, err
	}

	return liveResults, nil
}

func get(url string) ([]byte, error) {
	client := http.Client{}
	client.Timeout = time.Second * 10

	response, err := client.Get(url)
	if err != nil {
		return []byte{}, err
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return []byte{}, fmt.Errorf("NTS API : status %s", response.Status)
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return []byte{}, err
	}

	return responseData, nil
}
