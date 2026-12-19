package routing

import (
	"fmt"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/update"
	"tie/internal/ui/confirm"
)

const (
	updateQuestion     = "tie %s is available"
	installingTitle    = "Installing tie %s"
	updateDetail       = "Restart tie to use the new version."
	updatedNotice      = "Updated to %s. Restart tie to use it."
	updateFailedNotice = "Update failed: %v"
)

func (m *Model) offerUpdate() {
	if m.pendingUpdate == nil || m.Menu != nil || m.Palette != nil || m.Settings != nil || m.Confirm != nil {
		return
	}

	m.chosenUpdate, m.pendingUpdate = m.pendingUpdate, nil
	m.Confirm = confirm.New(fmt.Sprintf(updateQuestion, m.chosenUpdate.Release.Version), updateDetail, m.Cfg.Menus.ConfirmUpdate)
	m.Confirm.Place(m.W, m.H)
}

func (m *Model) installUpdate() tea.Cmd {
	chosen := m.chosenUpdate
	m.chosenUpdate = nil

	if chosen == nil {
		return nil
	}

	m.installingTitle = fmt.Sprintf(installingTitle, chosen.Release.Version)
	m.updateSpinner = spinner.New(spinner.WithSpinner(spinner.MiniDot))
	m.installing = confirm.New(m.spinningTitle(), updateDetail, nil)
	m.Confirm, m.installingUpdate = m.installing, true
	m.Confirm.Place(m.W, m.H)

	return tea.Batch(m.updateSpinner.Tick, chosen.Install())
}

func (m *Model) SetVersion(version string) { m.Version = version }

func (m *Model) CheckForUpdate() tea.Cmd {
	if !m.Cfg.Settings.CheckUpdates || !update.Released(m.Version) {
		return nil
	}

	return update.CheckCmd(m.Version)
}

func (m *Model) gotUpdate(msg tea.Msg) {
	switch msg := msg.(type) {
	case update.AvailableMsg:
		m.pendingUpdate = &msg
	case update.InstalledMsg:
		m.Status = fmt.Sprintf(updatedNotice, msg.Version)
		m.finishInstalling()
	case update.FailedMsg:
		m.Status = fmt.Sprintf(updateFailedNotice, msg.Err)
		m.finishInstalling()
	}
}

func (m *Model) spinningTitle() string { return m.updateSpinner.View() + " " + m.installingTitle }

// spinUpdate turns the update spinner and leaves every other spinner's ticks to the language servers.
func (m *Model) spinUpdate(msg spinner.TickMsg) tea.Cmd {
	if !m.installingUpdate || msg.ID != m.updateSpinner.ID() {
		return m.updateLSP(msg)
	}

	var cmd tea.Cmd
	m.updateSpinner, cmd = m.updateSpinner.Update(msg)
	m.installing.SetQuestion(m.spinningTitle())

	return cmd
}

func (m *Model) finishInstalling() {
	if m.installingUpdate {
		m.Confirm, m.installingUpdate = nil, false
	}
}
