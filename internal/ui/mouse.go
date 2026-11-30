package ui

import tea "github.com/charmbracelet/bubbletea"

const wheelLines = 3

func IsWheel(msg tea.MouseMsg) bool {
	return msg.Button == tea.MouseButtonWheelUp || msg.Button == tea.MouseButtonWheelDown
}

func IsClick(msg tea.MouseMsg) bool {
	return msg.Action == tea.MouseActionPress && !IsWheel(msg)
}

func IsLeftClick(msg tea.MouseMsg) bool {
	return IsClick(msg) && msg.Button == tea.MouseButtonLeft
}

func WheelStep(msg tea.MouseMsg) int {
	if msg.Button == tea.MouseButtonWheelUp {
		return -1
	}
	return 1
}

func WheelDelta(msg tea.MouseMsg) int { return WheelStep(msg) * wheelLines }
