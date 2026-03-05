package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/nacolis/ssh_portfolio/internal/content"
	"github.com/nacolis/ssh_portfolio/internal/ui/theme"
)

// ─── Tabs ───────────────────────────────────────────────────────────────────

type Tab int

const (
	TabProfile Tab = iota
	TabProjects
	TabSkills
	TabFormation
	TabExperience
)

var tabNames = []string{"PROFILE", "PROJECTS", "COMPETENCES", "CURSUS", "EXPERIENCE"}

// ─── Model ──────────────────────────────────────────────────────────────────

// Bubble Tea model.
type Model struct {
	activeTab Tab
	width     int
	height    int
	tooSmall  bool
	quitting  bool
	theme     theme.Theme

	projectCursor int
	projectDetail bool
	detailProjIdx int
	expandedCats  map[string]bool
	categories    []string
}

func (m Model) visibleItems() []ListItem {
	var items []ListItem
	for _, cat := range m.categories {
		items = append(items, ListItem{IsCategory: true, CatName: cat})
		if m.expandedCats[cat] {
			for _, p := range content.ProjectsByType(cat) {
				idx := -1
				for i, mp := range content.MyProjects {
					if mp.Name == p.Name {
						idx = i
						break
					}
				}
				items = append(items, ListItem{IsCategory: false, CatName: cat, Project: p, ProjIndex: idx})
			}
		}
	}
	return items
}

func New(t theme.Theme) Model {
	cats := content.ProjectCategories()
	expanded := make(map[string]bool, len(cats))
	if len(cats) > 0 {
		expanded[cats[0]] = true
	}
	return Model{
		theme:         t,
		activeTab:     TabProfile,
		width:         80,
		height:        24,
		projectCursor: 0,
		projectDetail: false,
		expandedCats:  expanded,
		categories:    cats,
	}
}

func (m Model) WithSize(w, h int) Model {
	m.width = w
	m.height = h
	return m
}

// ─── Bubble Tea Interface ───────────────────────────────────────────────────

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if m.height < 35 {
			m.tooSmall = true
		} else if m.height >= 42 {
			m.tooSmall = false
		}

	case tea.KeyMsg:
		key := msg.String()

		if key == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit
		}

		if m.activeTab == TabProjects && m.projectDetail {
			switch key {
			case "esc", "backspace", "left", "h":
				m.projectDetail = false
			case "q":
				m.quitting = true
				return m, tea.Quit
			}
			return m, nil
		}

		if m.activeTab == TabProjects {
			items := m.visibleItems()
			maxIdx := len(items) - 1
			switch key {
			case "j", "down":
				if m.projectCursor < maxIdx {
					m.projectCursor++
				}
				return m, nil
			case "k", "up":
				if m.projectCursor > 0 {
					m.projectCursor--
				}
				return m, nil
			case "enter":
				if m.projectCursor >= 0 && m.projectCursor < len(items) {
					item := items[m.projectCursor]
					if item.IsCategory {
						// Toggle expand/collapse.
						m.expandedCats[item.CatName] = !m.expandedCats[item.CatName]
						// Clamp cursor to new list length.
						newItems := m.visibleItems()
						if m.projectCursor >= len(newItems) {
							m.projectCursor = len(newItems) - 1
						}
					} else {
						// Open detail view.
						m.projectDetail = true
						m.detailProjIdx = item.ProjIndex
					}
				}
				return m, nil
			}
		}

		// ── General navigation ──
		switch key {
		case "q", "esc":
			m.quitting = true
			return m, tea.Quit

		// Navigate tabs
		case "tab", "l", "right":
			m.activeTab = (m.activeTab + 1) % Tab(len(tabNames))
			m.projectDetail = false
		case "shift+tab", "h", "left":
			m.activeTab = (m.activeTab - 1 + Tab(len(tabNames))) % Tab(len(tabNames))
			m.projectDetail = false

		// Quick jump
		case "1":
			m.activeTab = TabProfile
			m.projectDetail = false
		case "2":
			m.activeTab = TabProjects
			m.projectDetail = false
		case "3":
			m.activeTab = TabSkills
			m.projectDetail = false
		case "4":
			m.activeTab = TabFormation
			m.projectDetail = false
		case "5":
			m.activeTab = TabExperience
			m.projectDetail = false
		}
	}

	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return m.theme.Accent.Render("\n  // connection closed — see you, hacker.\n\n")
	}

	if m.tooSmall {
		msg := m.theme.Title.Render(fmt.Sprintf("Terminal is too small (%d height).\nPlease resize it to at least 42 in height to continue.", m.height))
		return m.theme.Renderer.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, msg)
	}

	var b strings.Builder

	// ── Banner ──
	banner := m.theme.Renderer.NewStyle().
		Foreground(theme.Green).
		Bold(true).
		Render(Banner)
	b.WriteString(m.theme.Renderer.PlaceHorizontal(m.width, lipgloss.Center, banner))
	b.WriteString("\n")

	// ── Tagline ──
	tagline := m.theme.Muted.Render("// ssh portfolio • terminal résumé • ctrl+c to exit")
	b.WriteString(m.theme.Renderer.PlaceHorizontal(m.width, lipgloss.Center, tagline))
	b.WriteString("\n\n")

	// ── Tabs ──
	b.WriteString(m.renderTabs())
	b.WriteString("\n\n")

	// ── Active Section ──
	var section string
	switch m.activeTab {
	case TabProfile:
		section = m.RenderProfile()
	case TabProjects:
		if m.projectDetail {
			section = m.RenderProjectDetail()
		} else {
			// Hauteur dispo : list = total - banner - tabs - statusbar - paddings.
			// Genre 18 lignes
			section = m.RenderProjectList()
		}
	case TabSkills:
		section = m.RenderSkills()
	case TabFormation:
		section = m.RenderFormation()
	case TabExperience:
		section = m.RenderExperience()
	}
	b.WriteString(m.theme.Renderer.PlaceHorizontal(m.width, lipgloss.Center, section))
	b.WriteString("\n")

	// ── Status bar ──
	var hint string
	if m.activeTab == TabProjects && m.projectDetail {
		hint = "  [esc] back   [q] quit"
	} else if m.activeTab == TabProjects {
		hint = "  [←/→] tabs   [↑/↓] select   [enter] details   [q] quit"
	} else {
		hint = "  [←/→] navigate   [1-4] jump   [q] quit"
	}
	status := m.theme.StatusBar.Render(hint)
	b.WriteString(status)
	b.WriteString("\n")

	return b.String()
}

func (m Model) renderTabs() string {
	var tabs []string
	for i, name := range tabNames {
		if Tab(i) == m.activeTab {
			tabs = append(tabs, m.theme.ActiveTab.Render(name))
		} else {
			tabs = append(tabs, m.theme.InactiveTab.Render(name))
		}
	}

	row := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
	return m.theme.Renderer.PlaceHorizontal(m.width, lipgloss.Center, row)
}
