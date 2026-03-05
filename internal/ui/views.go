package ui

import (
	"fmt"
	"strings"

	"github.com/nacolis/ssh_portfolio/internal/content"
)

// ─── Profile View ───────────────────────────────────────────────────────────

func (m Model) RenderProfile() string {
	p := content.MyProfile

	row := func(label, value string) string {
		return m.theme.Label.Render(label) + " " + m.theme.Value.Render(value)
	}

	lines := []string{
		m.theme.Subtitle.Render("▌ PROFILE"),
		m.theme.Separator(min(m.width-4, 60)),
		"",
		row("Name", p.Name),
		row("Title", p.Title),
		row("Location", p.Location),
		row("Email", p.Email),
		row("Website", m.theme.URL.Render(p.Website)),
		row("GitHub", m.theme.URL.Render(p.Github)),
		row("LinkedIn", m.theme.URL.Render(p.LinkedIn)),
		"",
		m.theme.Separator(min(m.width-4, 60)),
		"",
		m.theme.Muted.Render(p.Bio),
	}

	body := strings.Join(lines, "\n")
	return m.theme.SectionBox.Width(min(m.width-2, 70)).Render(body)
}

// ─── Projects List View (scrollable, collapsible categories) ────────────────

type ListItem struct {
	IsCategory bool
	CatName    string
	Project    content.Project
	ProjIndex  int
}

func (m Model) RenderProjectList() string {
	width := m.width
	visibleH := max(m.height-18, 6)
	cursor := m.projectCursor
	items := m.visibleItems()

	boxW := min(width-2, 70)

	var sections []string
	sections = append(sections, m.theme.Subtitle.Render("▌ PROJECTS"))
	sections = append(sections, m.theme.Separator(min(boxW-6, 60)))
	sections = append(sections, "")

	headerLines := 14
	available := visibleH - headerLines
	if available < 2 {
		available = 2
	}

	type itemLines struct {
		idx   int
		lines int // Number of lines this item takes
	}
	var il []itemLines
	totalLines := 0
	for i, item := range items {
		n := 1
		if !item.IsCategory {
			n = 2
		}
		il = append(il, itemLines{i, n})
		totalLines += n
	}

	startIdx := 0
	endIdx := len(items)
	cursorLineOffset := 0
	for i := 0; i < cursor && i < len(il); i++ {
		cursorLineOffset += il[i].lines
	}

	linesUsed := 0
	for i := 0; i < len(il); i++ {
		linesUsed += il[i].lines
	}

	if linesUsed > available {
		endIdx = 0
		linesUsed = 0
		for i := 0; i < len(il); i++ {
			if linesUsed+il[i].lines > available {
				break
			}
			linesUsed += il[i].lines
			endIdx = i + 1
		}

		for endIdx <= cursor && endIdx < len(il) {
			linesUsed -= il[startIdx].lines
			startIdx++
			for endIdx < len(il) {
				if linesUsed+il[endIdx].lines > available {
					break
				}
				linesUsed += il[endIdx].lines
				endIdx++
			}
		}
	}

	if startIdx > 0 {
		sections = append(sections, m.theme.Muted.Render("    ↑ previous"))
	}

	for i := startIdx; i < endIdx; i++ {
		item := items[i]
		isCursor := (i == cursor)

		if item.IsCategory {
			arrow := "▶"
			if i+1 < len(items) && !items[i+1].IsCategory && items[i+1].CatName == item.CatName {
				arrow = "▼"
			}
			count := len(content.ProjectsByType(item.CatName))
			label := fmt.Sprintf(" %s %s (%d)", arrow, item.CatName, count)
			if isCursor {
				sections = append(sections, m.theme.Cursor.Render("▸")+m.theme.Accent.Render(label))
			} else {
				sections = append(sections, m.theme.Muted.Render("  ")+m.theme.Value.Render(label))
			}
		} else {
			typeLabel := ""
			for _, t := range item.Project.Types {
				typeLabel += " " + m.theme.TypeBadge.Render("["+t+"]")
			}
			if isCursor {
				line := "  " + m.theme.Cursor.Render("▸ ") + m.theme.SelectedItem.Render(item.Project.Name) + typeLabel
				desc := m.theme.Value.Render("      " + item.Project.Description)
				sections = append(sections, line)
				sections = append(sections, desc)
			} else {
				line := m.theme.UnselectedItem.Render("    "+item.Project.Name) + typeLabel
				desc := m.theme.Muted.Render("      " + item.Project.Description)
				sections = append(sections, line)
				sections = append(sections, desc)
			}
		}
	}

	if endIdx < len(items) {
		sections = append(sections, m.theme.Muted.Render("    ↓ to continue"))
	}

	sections = append(sections, "")
	sections = append(sections,
		m.theme.Muted.Render("  [↑/↓] navigate   [enter] expand/open   [←] back"))

	body := strings.Join(sections, "\n")
	return m.theme.SectionBox.Width(boxW).Render(body)
}

// ─── Project Detail View ────────────────────────────────────────────────────

func (m Model) RenderProjectDetail() string {
	idx := m.detailProjIdx
	if idx < 0 || idx >= len(content.MyProjects) {
		return ""
	}
	proj := content.MyProjects[idx]
	boxW := min(m.width-2, 70)
	innerW := boxW - 6

	var sections []string
	headerStr := "▌ " + proj.Name
	for _, t := range proj.Types {
		headerStr += " " + m.theme.TypeBadge.Render("["+t+"]")
	}
	sections = append(sections, m.theme.Subtitle.Render(headerStr))
	sections = append(sections, m.theme.Separator(min(innerW, 60)))
	sections = append(sections, "")

	tags := ""
	for j, t := range proj.Tech {
		if j > 0 {
			tags += " "
		}
		tags += m.theme.Tag.Render(t)
	}
	sections = append(sections, tags)
	sections = append(sections, "")

	desc := proj.LongDescription
	if desc == "" {
		desc = proj.Description
	}
	sections = append(sections, m.theme.Value.Render(desc))
	sections = append(sections, "")

	// URL.
	sections = append(sections, m.theme.Label.Render("URL")+" "+m.theme.URL.Render(proj.URL))
	sections = append(sections, "")

	if proj.ASCII != "" {
		artW := proj.AsciiWidth()
		artH := proj.AsciiHeight()
		// Espace réservé
		usedLines := len(sections) + 4
		remainingH := m.height - 14 - usedLines

		if artW <= innerW && artH <= remainingH && remainingH > 0 {
			sections = append(sections, m.theme.Separator(min(innerW, 60)))
			sections = append(sections, "")
			sections = append(sections, m.theme.ASCIIArt.Render(proj.ASCII))
			sections = append(sections, "")
		}
	}

	sections = append(sections,
		m.theme.Muted.Render("  [esc/backspace] back to list"))

	body := strings.Join(sections, "\n")
	return m.theme.DetailBox.Width(boxW).Render(body)
}

// ─── Skills / Competences View ──────────────────────────────────────────────

func (m Model) RenderSkills() string {
	var sections []string
	sections = append(sections, m.theme.Subtitle.Render("▌ COMPETENCES"))
	sections = append(sections, m.theme.Separator(min(m.width-4, 60)))
	sections = append(sections, "")

	for _, cat := range content.MySkills {
		header := m.theme.Accent.Render("▸ " + cat.Name)
		sections = append(sections, header)

		var tags []string
		for _, s := range cat.Skills {
			tags = append(tags, m.theme.Tag.Render(s))
		}
		sections = append(sections, "  "+strings.Join(tags, " "))
		sections = append(sections, "")
	}

	body := strings.Join(sections, "\n")
	return m.theme.SectionBox.Width(min(m.width-2, 70)).Render(body)
}

// ─── Cursus / Formation View ────────────────────────────────────────────────

func (m Model) RenderFormation() string {
	var sections []string
	sections = append(sections, m.theme.Subtitle.Render("▌ CURSUS / FORMATION"))
	sections = append(sections, m.theme.Separator(min(m.width-4, 60)))
	sections = append(sections, "")

	for _, f := range content.MyFormations {
		period := m.theme.Muted.Render(f.Period)
		title := m.theme.Accent.Render(f.Title)
		inst := m.theme.Value.Render(f.Institution)
		desc := m.theme.Muted.Render("  " + f.Description)

		sections = append(sections, fmt.Sprintf("%s  %s", period, title))
		sections = append(sections, "  "+inst)
		sections = append(sections, desc)
		sections = append(sections, "")
	}

	body := strings.Join(sections, "\n")
	return m.theme.SectionBox.Width(min(m.width-2, 70)).Render(body)
}

// ─── Work Experience View ────────────────────────────────────────────────

func (m Model) RenderExperience() string {
	var sections []string
	sections = append(sections, m.theme.Subtitle.Render("▌ EXPERIENCE"))
	sections = append(sections, m.theme.Separator(min(m.width-4, 60)))
	sections = append(sections, "")

	for _, exp := range content.MyExperiences {
		period := m.theme.Muted.Render(exp.Period)
		title := m.theme.Accent.Render(exp.Title)
		inst := m.theme.Value.Render(exp.Company)
		desc := m.theme.Muted.Render("  " + exp.Description)

		sections = append(sections, fmt.Sprintf("%s  %s", period, title))
		sections = append(sections, "  "+inst)
		sections = append(sections, desc)
		sections = append(sections, "")
	}

	body := strings.Join(sections, "\n")
	return m.theme.SectionBox.Width(min(m.width-2, 70)).Render(body)
}

// ─── Helpers ────────────────────────────────────────────────────────────────

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
