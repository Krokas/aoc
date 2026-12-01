package main

import (
	"aoc/utils"
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	appTitle     = "Advent of code"
	maxListWidth = 56
)

var (
	frameStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("228"))
	listStyle   = lipgloss.NewStyle().Padding(1, 1)
	resultStyle = lipgloss.NewStyle().
			Padding(1, 2).
			Border(lipgloss.NormalBorder(), false, false, false, true)
	titleStyle = lipgloss.NewStyle().Bold(true)
	okStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	errorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
)

var (
	openKey   = key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open"))
	answerKey = key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "answer"))
	testKey   = key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "test"))
	backKey   = key.NewBinding(key.WithKeys("esc", "backspace"), key.WithHelp("esc", "back/cancel"))
	upKey     = key.NewBinding(key.WithKeys("ctrl+u"), key.WithHelp("ctrl+u", "scroll result up"))
	downKey   = key.NewBinding(key.WithKeys("ctrl+d"), key.WithHelp("ctrl+d", "scroll result down"))
)

// entry is a list item that knows its position regardless of filtering.
type entry struct {
	utils.Item
	index int
}

type Model struct {
	years       []year
	list        list.Model
	year        int // index of the opened year, -1 while choosing one
	viewport    viewport.Model
	spinner     spinner.Model
	job         *job // the running job, nil if there is none
	resultTitle string
	result      string
}

func initialModel(years []year) Model {
	m := Model{
		years:    years,
		list:     list.New(nil, list.NewDefaultDelegate(), 0, 0),
		viewport: viewport.New(0, 0),
		spinner:  spinner.New(spinner.WithSpinner(spinner.Dot)),
		result:   "Pick something to run.",
	}
	// esc is used for going back, q and ctrl+c quit.
	m.list.KeyMap.Quit.SetKeys("q")
	m.list.KeyMap.Quit.SetHelp("q", "quit")
	m.showYears(0)

	return m
}

func (m *Model) showYears(selected int) {
	items := []list.Item{}
	for i, y := range m.years {
		desc := fmt.Sprintf("%d puzzles", len(y.puzzles))
		items = append(items, entry{utils.Item{TitleValue: y.name, Desc: desc}, i})
	}

	m.year = -1
	m.showItems(appTitle, items, selected, openKey, testKey)
}

func (m *Model) showPuzzles(yearIndex int) {
	items := []list.Item{}
	for i, p := range m.years[yearIndex].puzzles {
		desc := p.Test
		if p.Run == nil {
			desc = "not solved yet"
		} else if desc == "" {
			desc = "no test"
		}
		items = append(items, entry{utils.Item{TitleValue: p.Name, Desc: desc}, i})
	}

	m.year = yearIndex
	m.showItems(appTitle+" "+m.years[yearIndex].name, items, 0, answerKey, testKey, backKey)
}

func (m *Model) showItems(title string, items []list.Item, selected int, keys ...key.Binding) {
	m.list.ResetFilter()
	m.list.Title = title
	m.list.SetItems(items)
	m.list.Select(selected)
	m.list.AdditionalShortHelpKeys = func() []key.Binding { return keys }
	m.list.AdditionalFullHelpKeys = func() []key.Binding { return append(keys, upKey, downKey) }
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		// While a filter is being typed every key belongs to the list.
		if m.list.FilterState() != list.Filtering {
			if cmd, handled := m.handleKey(msg); handled {
				return m, cmd
			}
		}

	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		return m, nil

	case spinner.TickMsg:
		if m.job == nil {
			return m, nil
		}
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case jobDoneMsg:
		if msg.job == m.job {
			m.job = nil
			m.setResult(msg.job.title, msg.String())
		}
		return m, nil
	}

	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	selected, hasSelected := m.list.SelectedItem().(entry)

	switch {
	case key.Matches(msg, upKey):
		m.viewport.HalfPageUp()
	case key.Matches(msg, downKey):
		m.viewport.HalfPageDown()
	case key.Matches(msg, backKey):
		switch {
		case m.job != nil:
			m.job.cancel()
		case m.list.FilterState() == list.FilterApplied:
			m.list.ResetFilter()
		case m.year >= 0:
			m.showYears(m.year)
		}
	case key.Matches(msg, openKey) && hasSelected:
		if m.year < 0 {
			m.showPuzzles(selected.index)
			return nil, true
		}
		return m.runAnswer(selected.index), true
	case key.Matches(msg, testKey) && hasSelected:
		if m.year < 0 {
			y := m.years[selected.index]
			return m.start(func() (*job, tea.Cmd) {
				return startTests("Tests "+y.name, y.pkg, "")
			}), true
		}
		return m.runTest(selected.index), true
	default:
		return nil, false
	}

	return nil, true
}

func (m *Model) runAnswer(index int) tea.Cmd {
	y := m.years[m.year]
	p := y.puzzles[index]
	if p.Run == nil {
		m.showMessage(p.Name, "Not solved yet.")
		return nil
	}

	return m.start(func() (*job, tea.Cmd) {
		return startAnswer(p.Name, y.name, index)
	})
}

func (m *Model) runTest(index int) tea.Cmd {
	y := m.years[m.year]
	p := y.puzzles[index]
	if p.Test == "" {
		m.showMessage(p.Name, "There is no test for this puzzle.")
		return nil
	}

	return m.start(func() (*job, tea.Cmd) {
		return startTests("Test: "+p.Name, y.pkg, p.Test)
	})
}

// start begins a job unless one is already running.
func (m *Model) start(begin func() (*job, tea.Cmd)) tea.Cmd {
	if m.job != nil {
		return nil
	}

	j, cmd := begin()
	m.job = j

	return tea.Batch(cmd, m.spinner.Tick)
}

func (m *Model) showMessage(title string, text string) {
	if m.job == nil {
		m.setResult(title, text)
	}
}

func (m *Model) setResult(title string, text string) {
	m.resultTitle = title
	m.result = text
	m.renderResult()
	// The answer or the test summary is at the end of the output.
	m.viewport.GotoBottom()
}

func (m *Model) renderResult() {
	m.viewport.SetContent(lipgloss.NewStyle().Width(m.viewport.Width).Render(m.result))
}

func (m *Model) resize(width int, height int) {
	frameW, frameH := frameStyle.GetFrameSize()
	listW, listH := listStyle.GetFrameSize()
	resultW, resultH := resultStyle.GetFrameSize()

	width = max(width-frameW, 0)
	height = max(height-frameH, 0)
	left := min(width/2, maxListWidth)

	m.list.SetSize(max(left-listW, 0), max(height-listH, 0))
	m.viewport.Width = max(width-left-resultW, 0)
	// The result's title takes the first two lines.
	m.viewport.Height = max(height-resultH-2, 0)
	m.renderResult()
}

func (m Model) View() string {
	if m.viewport.Width == 0 || m.viewport.Height == 0 {
		return "The terminal is too small."
	}

	title, body := m.resultTitle, m.viewport.View()
	if m.job != nil {
		title = m.job.title
		body = m.spinner.View() + "Running, esc to cancel"
	}
	title = titleStyle.MaxWidth(m.viewport.Width).Render(title)

	listW, _ := listStyle.GetFrameSize()
	left := listStyle.Width(m.list.Width() + listW).Render(m.list.View())
	right := resultStyle.
		Width(m.viewport.Width + resultStyle.GetHorizontalPadding()).
		Height(m.list.Height() + resultStyle.GetVerticalPadding()).
		Render(title + "\n\n" + body)

	return frameStyle.Render(lipgloss.JoinHorizontal(lipgloss.Top, left, right))
}
