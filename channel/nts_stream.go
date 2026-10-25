package channel

import (
	"fmt"
	"log"
	"slices"

	"nts-cli/api"
)

const (
	NTSLiveStream1 = "https://stream-mixtape-geo.ntslive.net/stream"
	NTSLiveStream2 = "https://stream-mixtape-geo.ntslive.net/stream2"
)

type NTSChannel struct {
	Id         string
	Channel    Channel
	StreamUrl  string
	StreamType string
}

type Channel interface {
	Name() string
	Desc() string
	Medias() any
}

func (c NTSChannel) FilterValue() string {
	return c.Channel.Name()
}

func (c NTSChannel) Title() string {
	return c.Channel.Name()
}

func (c NTSChannel) Description() string {
	return c.Channel.Desc()
}

func GetChannel(channels []NTSChannel, id string) (NTSChannel, error) {
	i := slices.IndexFunc(channels, func(ch NTSChannel) bool { return ch.Id == id })
	if i == -1 {
		return NTSChannel{}, fmt.Errorf("Channel id %s unknown", id)
	}
	return channels[i], nil
}

func GetLiveChannels() []NTSChannel {
	liveData, err := api.FetchLiveData()
	if err != nil {
		log.Println("Unable to get live data.")
	}
	return []NTSChannel{
		{
			Id:         "live_1",
			Channel:    liveData.Results[0],
			StreamUrl:  NTSLiveStream1,
			StreamType: "live",
		},
		{
			Id:         "live_2",
			Channel:    liveData.Results[1],
			StreamUrl:  NTSLiveStream2,
			StreamType: "live",
		},
	}
}

func GetInfiniteMixtapesChannels() []NTSChannel {
	ch := []NTSChannel{}
	mixtapeData, err := api.FetchMixtapeData()
	if err != nil {
		log.Println("Unable to get mixtapes data : %w", err)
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
