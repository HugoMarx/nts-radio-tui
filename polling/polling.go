package polling

import (
	"log"
	"slices"
	"time"

	"nts-cli/api"
)

type BroadcastsUpdateMsg struct {
	Broadcasts []api.Live
	Err        error
}

const (
	timeHandle = time.Minute * 2
	fastPoll   = time.Second * 10
	// Doit rester sous timeHandle pour ne pas rater le debut de la fenetre End-timeHandle.
	slowPoll = time.Minute
)

// NextPollDelay ralentit le polling hors de la fenetre End±timeHandle : un live en retard ou hors ligne reste surveille sans spammer l'API.
func NextPollDelay(lives []api.Live) time.Duration {
	now := time.Now()
	for _, l := range lives {
		if now.After(l.Now.End.Add(-timeHandle)) && now.Before(l.Now.End.Add(timeHandle)) {
			return fastPoll
		}
	}
	return slowPoll
}

func WatchProgramChange(currentLives []api.Live) BroadcastsUpdateMsg {
	var broadcasts []api.Live
	now := time.Now()

	// Pas de borne haute : l'API peut publier le programme suivant en retard (End zero hors ligne inclus).
	ending := slices.DeleteFunc(slices.Clone(currentLives), func(l api.Live) bool {
		return now.Before(l.Now.End.Add(-timeHandle))
	})

	if len(ending) == 0 {
		return BroadcastsUpdateMsg{}
	}

	// 1 requete pour tous les lives en fin de programme : ils changent souvent a la meme heure.
	log.Printf("%d live(s) ending soon, fetching upcoming stream infos ...", len(ending))
	freshLivesData, err := api.FetchLiveData()
	if err != nil {
		return BroadcastsUpdateMsg{Err: err}
	}

	for _, b := range ending {
		i := slices.IndexFunc(freshLivesData.Results, func(l api.Live) bool { return l.Id == b.Id })
		if i == -1 {
			log.Printf("channel id %s unknown", b.Id)
			continue
		}

		ch := freshLivesData.Results[i]
		if ch.Now.Start.After(b.Now.Start) {
			log.Printf("%s stream infos updated.", b.ChannelName)
			broadcasts = append(broadcasts, ch)
		}
	}

	return BroadcastsUpdateMsg{Broadcasts: broadcasts}
}
