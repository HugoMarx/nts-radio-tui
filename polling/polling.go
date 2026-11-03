package polling

import (
	"fmt"
	"slices"
	"time"

	"nts-cli/api"
)

// 1 requete pour les deux live. Si les deux programmes terminent en meme temps, on peut récupérer toutes les infos en une requete.

type BroadcastUpdateMsg struct {
	Live api.Live
	Err  error
}

const timeHandle = time.Minute * 2

func WatchProgramChange(prog api.Live) BroadcastUpdateMsg {
	now := time.Now()
	progEnd := prog.Now.End
	startHandle := progEnd.Add(-timeHandle)
	endHandle := progEnd.Add(timeHandle)
	msg := BroadcastUpdateMsg{Live: prog}

	if now.After(startHandle) && now.Before(endHandle) {
		freshLivesData, err := api.FetchLiveData()
		if err != nil {
			msg.Err = err
			return msg
		}

		i := slices.IndexFunc(freshLivesData.Results, func(l api.Live) bool { return l.Id == prog.Id })

		if i == -1 {

			msg.Err = fmt.Errorf("channel id %s unknown", prog.ChannelName)
			return msg
		}

		ch := freshLivesData.Results[i]

		if ch.Now.Start.After(prog.Now.Start) {
			return BroadcastUpdateMsg{Live: ch}
		}

	}

	return msg
}
