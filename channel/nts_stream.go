package channel

import (
	"fmt"
	"slices"
)

type Channel struct {
	id          string
	name        string
	description string
	url         string
	streamType  string
}

func (ch Channel) GetId() string {
	return ch.id
}

func (ch Channel) GetName() string {
	return ch.name
}

func (ch Channel) GetDescription() string {
	return ch.description
}

func (ch Channel) GetUrl() string {
	return ch.url
}

func (ch Channel) GetType() string {
	return ch.streamType
}

func GetChannel(id string) (Channel, error) {
	list := GetChannelList()
	i := slices.IndexFunc(list, func(ch Channel) bool { return ch.id == id })
	if i == -1 {
		return Channel{}, fmt.Errorf("Channel id %s unknown", id)
	}
	return list[i], nil
}

func GetLiveChannels() []Channel {
	ch := []Channel{}
	for _, v := range GetChannelList() {
		if v.GetType() == "live" {
			ch = append(ch, v)
		}
	}

	return ch
}

func GetInfiniteMixtapes() []Channel {
	ch := []Channel{}
	for _, v := range GetChannelList() {
		if v.GetType() == "infinite_mixtape" {
			ch = append(ch, v)
		}
	}

	return ch
}

func GetChannelList() []Channel {
	return []Channel{
		{
			id:          "live_1",
			name:        "Live 1",
			description: "",
			url:         "https://stream-mixtape-geo.ntslive.net/stream",
			streamType:  "live",
		},
		{
			id:          "live_2",
			name:        "Live 2",
			description: "",
			url:         "https://stream-mixtape-geo.ntslive.net/stream2",
			streamType:  "live",
		},
		{
			id:          "poolside",
			name:        "Poolside",
			description: "",
			url:         "https://stream-mixtape-geo.ntslive.net/mixtape4",
			streamType:  "infinite_mixtape",
		},
		{
			id:          "slow_focus",
			name:        "Slow Focus",
			description: "",
			url:         "https://stream-mixtape-geo.ntslive.net/mixtape",
			streamType:  "infinite_mixtape",
		},
		{
			id:          "low_key",
			name:        "Low Key",
			description: "",
			url:         "https://stream-mixtape-geo.ntslive.net/mixtape2",
			streamType:  "infinite_mixtape",
		},
		{
			id:          "memory_lane",
			name:        "Memory Lane",
			description: "",
			url:         "https://stream-mixtape-geo.ntslive.net/mixtape6",
			streamType:  "infinite_mixtape",
		},
		{
			id:          "4_to_the_floor",
			name:        "4 To The Floor",
			description: "",
			url:         "https://stream-mixtape-geo.ntslive.net/mixtape5",
			streamType:  "infinite_mixtape",
		},
		{
			id:          "island_time",
			name:        "Island Time",
			description: "",
			url:         "https://stream-mixtape-geo.ntslive.net/mixtape21",
			streamType:  "infinite_mixtape",
		},
		{
			id:          "the_tube",
			name:        "The Tube",
			description: "",
			url:         "https://stream-mixtape-geo.ntslive.net/mixtape26",
			streamType:  "infinite_mixtape",
		},
		{
			id:          "sheet_music",
			name:        "Sheet Music",
			description: "",
			url:         "https://stream-mixtape-geo.ntslive.net/mixtape35",
			streamType:  "infinite_mixtape",
		},
	}
}
