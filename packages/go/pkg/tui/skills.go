package tui

import (
	"embed"
	"encoding/json"
	"log"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

//go:embed skills.json
var skillsData embed.FS

func LoadSkills() []string {
	data, err := skillsData.ReadFile("skills.json")
	if err != nil {
		log.Fatalf("Failed to read embedded file: %s", err)
	}
	var skills []string
	if err := json.Unmarshal(data, &skills); err != nil {
		log.Fatalf("Failed to unmarshal JSON: %s", err)
	}
	return skills
}

func (m model) SkillsSwitch() (model, tea.Cmd) {
	return m.SwitchPage(skillsPage), nil
}

func (m model) SkillsView(totalWidth int) string {
	var lines, cards []string
	width := totalWidth
	if totalWidth >= 74 {
		width = (totalWidth - 1) / 2
	}
	for _, skill := range m.skills {
		label, tools, _ := strings.Cut(skill, ": ")
		cards = append(cards, m.panel(strings.ToUpper(label), wordWrap(tools, width-4), width, 5))
	}
	for i := 0; i < len(cards); i++ {
		if width != totalWidth && i+1 < len(cards) {
			lines = append(lines, lipgloss.JoinHorizontal(lipgloss.Top, cards[i], " ", cards[i+1]))
			i++
		} else {
			lines = append(lines, cards[i])
		}
	}
	var courses []string
	for _, course := range []string{
		"AWS Cloud Technical Essentials — AWS",
		"AWS Academy Cloud Foundations",
		"Introduction to Cybersecurity — Cisco",
		"Networking Devices and Initial Configuration — Cisco",
		"Introduction to Computers and Operating Systems and Security — Coursera",
	} {
		courses = append(courses, wordWrap("• "+course, totalWidth-4))
	}
	lines = append(lines, m.panel("CERTIFICATIONS & COURSES", strings.Join(courses, "\n"), totalWidth, 0))
	return strings.Join(lines, "\n")
}
