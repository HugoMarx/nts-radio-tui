package main

import (
	"fmt"
	"log"
	"os"

	"nts-cli/channel"
	"nts-cli/connector"

	tea "charm.land/bubbletea/v2"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"
)

const title = "NTS Radio"

type model struct {
	topContainer    viewport.Model
	bottomContainer list.Model
	helpBar         help.Model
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

func initialModel() model {
	channels := channel.GetChannelsList()
	items := make([]list.Item, 0, len(channels))
	for _, c := range channels {
		items = append(items, c)
	}

	m := model{
		topContainer:    viewport.New(),
		bottomContainer: list.New(items, list.NewDefaultDelegate(), 0, 0),
	}

	m.bottomContainer.Title = title

	initChannel, err := channel.GetChannel(channels, "live_1")
	if err != nil {
		log.Printf("init model: %s", err)
	}

	m.loadedChannel = initChannel

	m.topContainer.SetContent(m.loadedChannel.FormatInfo())
	m.topContainer.SoftWrap = true

	return m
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

		m.topContainer.SetHeight(msg.Height / 3)
		m.topContainer.SetWidth(msg.Width / 2)
		m.bottomContainer.SetSize(msg.Width-v, (msg.Height-m.topContainer.Height())-h*2)
	}

	var cmd tea.Cmd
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
