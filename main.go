package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"time"

	"nts-cli/api"
	"nts-cli/channel"
	"nts-cli/connector"
	"nts-cli/polling"

	tea "charm.land/bubbletea/v2"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"
)

const title = "NTS Radio"

type tickMsg struct{}

type model struct {
	topContainer    viewport.Model
	bottomContainer list.Model
	helpBar         help.Model
	liveChannels    []channel.NTSChannel
	loadedChannel   channel.NTSChannel
}

var docStyle = lipgloss.NewStyle().Margin(1)

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}

func tick(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg {
		return tickMsg{}
	})
}

func initialModel() model {
	var liveChannels []channel.NTSChannel

	channels := channel.GetChannelsList()
	items := make([]list.Item, 0, len(channels))
	for _, c := range channels {
		items = append(items, c)
		if c.StreamType == "live" {
			liveChannels = append(liveChannels, c)
		}
	}

	m := model{
		topContainer:    viewport.New(),
		bottomContainer: list.New(items, list.NewDefaultDelegate(), 0, 0),
	}

	m.bottomContainer.Title = title

	initChannel, err := channel.GetChannel(liveChannels, "live_1")
	if err != nil {
		log.Printf("init model: %s", err)
	}

	m.liveChannels = liveChannels
	m.loadedChannel = initChannel

	m.topContainer.SetContent(m.loadedChannel.FormatInfo())
	m.topContainer.SoftWrap = true

	return m
}

func (m model) Init() tea.Cmd {
	if err := connector.InitPlayer(m.loadedChannel); err != nil {
		log.Printf("player init failed: %s", err)
	}

	return tick(polling.NextPollDelay(m.lives()))
}

// lives renvoie une copie : la Cmd de polling tourne dans une autre goroutine pendant qu'Update modifie m.liveChannels.
func (m model) lives() []api.Live {
	var lives []api.Live
	for _, b := range m.liveChannels {
		if live, ok := b.Channel.(api.Live); ok {
			lives = append(lives, live)
		}
	}
	return lives
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tickMsg:
		currentLives := m.lives()
		cmd = func() tea.Msg {
			return polling.WatchProgramChange(currentLives)
		}

		return m, cmd

	case polling.BroadcastsUpdateMsg:
		if msg.Err != nil {
			log.Printf("watch program change: %s", msg.Err)
			return m, tick(polling.NextPollDelay(m.lives()))
		}

		var cmds []tea.Cmd
		for _, updatedBc := range msg.Broadcasts {
			id, err := channel.GetChannelIndex(m.liveChannels, "live_"+updatedBc.Id)
			if err != nil {
				log.Printf("watch program change: %s", err)
				continue
			}

			live, ok := m.liveChannels[id].Channel.(api.Live)
			if !ok {
				continue
			}
			live.Now = updatedBc.Now
			live.Next = updatedBc.Next

			m.liveChannels[id].Channel = live

			itemIdx := slices.IndexFunc(m.bottomContainer.Items(), func(it list.Item) bool {
				ch, ok := it.(channel.NTSChannel)
				return ok && ch.Id == m.liveChannels[id].Id
			})
			if itemIdx != -1 {
				cmds = append(cmds, m.bottomContainer.SetItem(itemIdx, m.liveChannels[id]))
			}

			if m.loadedChannel.Id == m.liveChannels[id].Id {
				m.loadedChannel = m.liveChannels[id]
				m.topContainer.SetContent(m.loadedChannel.FormatInfo())
			}
		}

		cmds = append(cmds, tick(polling.NextPollDelay(m.lives())))
		return m, tea.Batch(cmds...)

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			return m, tea.Quit
		}

		if msg.String() == "space" {
			connector.Mute()
		}

	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()

		m.topContainer.SetHeight(msg.Height / 3)
		m.topContainer.SetWidth(msg.Width / 2)
		m.bottomContainer.SetSize(msg.Width-h, (msg.Height-m.topContainer.Height())-v*2)
	}

	m.bottomContainer, cmd = m.bottomContainer.Update(msg)

	selectedChannel, ok := m.bottomContainer.SelectedItem().(channel.NTSChannel)
	if ok && selectedChannel.Id != m.loadedChannel.Id {
		connector.LoadStream(selectedChannel)
		m.loadedChannel = selectedChannel
		m.topContainer.SetContent(m.loadedChannel.FormatInfo())
	}

	return m, cmd
}

func (m model) View() tea.View {
	topRender := BaseStyle.Render(m.topContainer.View())
	bottomRender := BaseStyle.Render(m.bottomContainer.View())
	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Center, topRender, bottomRender))
	v.AltScreen = true
	return v
}
