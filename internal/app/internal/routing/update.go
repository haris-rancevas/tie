package routing

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/update"
	"tie/internal/ui/confirm"
)

const (
	updateQuestion     = "tie %s is available. Update now?"
	installingTitle    = "Installing tie %s…"
	updateDetail       = "The new version starts the next time you open tie."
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

	m.Confirm, m.installingUpdate = confirm.New(fmt.Sprintf(installingTitle, chosen.Release.Version), updateDetail, nil), true
	m.Confirm.Place(m.W, m.H)

	return chosen.Install()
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

func (m *Model) finishInstalling() {
	if m.installingUpdate {
		m.Confirm, m.installingUpdate = nil, false
	}
}
