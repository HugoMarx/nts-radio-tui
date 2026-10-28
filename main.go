package main

import (
	"fmt"
	"log"
	"os"

	"nts-cli/channel"
	"nts-cli/connector"

	tea "charm.land/bubbletea/v2"

	"charm.land/bubbles/v2/list"
	"charm.land/lipgloss/v2"
)

const title = "NTS Radio"

type model struct {
	list          list.Model
	loadedChannel channel.NTSChannel
}

var docStyle = lipgloss.NewStyle().Margin(1, 2)

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}

func initialModel() model {
	channels := channel.GetChannelsList()
	items := make([]list.Item, 0, len(channels))
	for _, c := range channels {
		items = append(items, c)
	}

	model := model{
		list: list.New(items, list.NewDefaultDelegate(), 0, 0),
	}

	model.list.Title = title

	initChannel, err := channel.GetChannel(channels, "live_1")
	if err != nil {
		log.Printf("init model: %s", err)
	}

	model.loadedChannel = initChannel
	return model
}

func (m model) Init() tea.Cmd {
	if err := connector.InitPlayer(m.loadedChannel); err != nil {
		log.Printf("player init failed: %s", err)
	}

	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			return m, tea.Quit
		}

		if msg.String() == "space" {
			connector.Mute()
		}

	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)

	selectedChannel, ok := m.list.SelectedItem().(channel.NTSChannel)
	if ok && selectedChannel.Id != m.loadedChannel.Id {
		connector.LoadStream(selectedChannel)
		m.loadedChannel = selectedChannel
	}

	return m, cmd
}

func (m model) View() tea.View {
	v := tea.NewView(docStyle.Render(m.list.View()))
	v.AltScreen = true
	return v
}
