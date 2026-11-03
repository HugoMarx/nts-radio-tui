package channel

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"nts-cli/api"
)

const (
	NTSLiveStream1 = "https://stream-mixtape-geo.ntslive.net/stream"
	NTSLiveStream2 = "https://stream-mixtape-geo.ntslive.net/stream2"
)

type NTSChannel struct {
	Channel
	Id         string
	StreamUrl  string
	StreamType string
}

type Channel interface {
	Name() string
	NowPlaying() string
	Medias() any
	FormatInfo() string
}

func (c NTSChannel) FilterValue() string {
	return c.Name()
}

func (c NTSChannel) Title() string {
	return strings.ToUpper(c.Name())
}

func (c NTSChannel) Description() string {
	return c.NowPlaying()
}

func GetChannel(channels []NTSChannel, id string) (NTSChannel, error) {
	i := slices.IndexFunc(channels, func(ch NTSChannel) bool { return ch.Id == id })
	if i == -1 {
		return NTSChannel{}, fmt.Errorf("GetChannel: Channel id %s unknown", id)
	}
	return channels[i], nil
}

func GetChannelIndex(channels []NTSChannel, id string) (int, error) {
	i := slices.IndexFunc(channels, func(ch NTSChannel) bool { return ch.Id == id })
	if i == -1 {
		return i, fmt.Errorf("GetChannel: Channel id %s unknown", id)
	}
	return i, nil
}

func GetLiveChannels() []NTSChannel {
	liveData, err := api.FetchLiveData()
	liveChannels := []NTSChannel{
		{
			Id: "live_1",
			Channel: api.Live{
				Id:          "1",
				ChannelName: "LIVE 1",
			},
			StreamUrl:  NTSLiveStream1,
			StreamType: "live",
		},
		{
			Id: "live_2",
			Channel: api.Live{
				Id:          "2",
				ChannelName: "LIVE 2",
			},
			StreamUrl:  NTSLiveStream2,
			StreamType: "live",
		},
	}

	if err != nil {
		log.Printf("Unable to get live data: %v", err)
	}

	for _, r := range liveData.Results {
		idx, err := GetChannelIndex(liveChannels, fmt.Sprintf("live_%s", r.Id))
		if err == nil {
			r.ChannelName = fmt.Sprintf("LIVE %s", r.Id)
			liveChannels[idx].Channel = r
		}
	}

	return liveChannels
}

func GetInfiniteMixtapesChannels() []NTSChannel {
	ch := []NTSChannel{}
	mixtapeData, err := api.FetchMixtapeData()
	if err != nil {
		log.Printf("Unable to get mixtapes data : %s\n", err)
		return ch
	}

	for _, v := range mixtapeData.Results {
		ch = append(ch, NTSChannel{
			Id:         v.Alias,
			Channel:    v,
			StreamUrl:  v.AudioStreamEndpoint,
			StreamType: "infinite_mixtape",
		})
	}

	return ch
}

func GetChannelsList() []NTSChannel {
	return append(GetLiveChannels(), GetInfiniteMixtapesChannels()...)
}
