package main

import (
	"fmt"
	"log"
	"os"

	"nts-cli/api"
	"nts-cli/channel"
	"nts-cli/connector"

	tea "charm.land/bubbletea/v2"

	"charm.land/bubbles/v2/list"
	"charm.land/lipgloss/v2"
)

type item struct {
	id      string
	title   string
	desc    string
	channel channel.Channel
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

type model struct {
	list list.Model
}

var docStyle = lipgloss.NewStyle().Margin(1, 2)

func main() {
	// if _, err := cache.Write([]byte("{\"payload\": \"nts\"}")); err != nil {
	// 	log.Fatal(err)
	// }

	// c, err := cache.Read()
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Println(string(c))

	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}

func initialModel() model {
	channels := channel.GetChannelList()
	items := []list.Item{}
	for _, v := range channels {
		items = append(items, item{id: v.GetId(), title: v.GetName(), desc: v.GetUrl(), channel: v})
	}

	model := model{
		list: list.New(items, list.NewDefaultDelegate(), 0, 0),
	}

	model.list.Title = "NTS Radio"
	api.FetchLiveData()
	return model
}

func (m model) Init() tea.Cmd {
	initChannel, err := channel.GetChannel("live_1")
	if err != nil {
		log.Println(err)
	}
	if err := connector.InitPlayer(initChannel); err != nil {
		log.Fatal(err)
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

		if msg.String() == "up" || msg.String() == "down" {
			connector.GetMetadata()
		}

	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)

	connector.LoadStream(m.list.SelectedItem().(item).channel)

	return m, cmd
}

func (m model) View() tea.View {
	v := tea.NewView(docStyle.Render(m.list.View()))
	v.AltScreen = true
	return v
}
