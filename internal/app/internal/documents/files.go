package documents

import (
	"cmp"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/app/internal/window"
	"tie/internal/ui/media"
)

const appLookup = `ObjC.import("AppKit"); $.NSWorkspace.sharedWorkspace.URLForApplicationToOpenURL($.NSURL.fileURLWithPath(%q)).path.js`

func defaultAppName(path string) string {
	if runtime.GOOS != "darwin" {
		return ""
	}

	out, err := exec.Command("osascript", "-l", "JavaScript", "-e", fmt.Sprintf(appLookup, path)).Output()

	if err != nil {
		return ""
	}

	return strings.TrimSuffix(filepath.Base(strings.TrimSpace(string(out))), ".app")
}

func (m *Session) OpenOnStart(path string) {
	if path != "" {
		m.startup = m.Open(path)
	}
}

func (m *Session) Open(path string) tea.Cmd { return m.OpenFile(path, false) }

const someApp = "the default app"

func (m *Session) OpenFile(path string, preview bool) tea.Cmd {
	cmd := m.openFile(path, preview)

	if v := m.win.Docs.Viewer(m.win.Docs.Current()); v != nil && media.PlaysElsewhere(path) {
		v.OfferApp(cmp.Or(m.AppFor(path), someApp))
	}

	return cmd
}

func (m *Session) openFile(path string, preview bool) tea.Cmd {
	m.win.Settings = nil

	loaded, created, err := m.win.Docs.Open(path, preview)

	if err != nil {
		m.win.Status = err.Error()

		return nil
	}

	m.win.SetFocus(window.FocusEditor)

	if !created {
		return nil
	}

	m.win.Resize()
	m.win.Status = ""

	return tea.Batch(loaded, refreshGitLines(m.win.Docs.Current()))
}

func (m *Session) OpenExternal(target string) {
	if err := m.Launch(target); err != nil {
		m.win.Status = "could not open " + target + ": " + err.Error()
	}
}

var systemOpeners = map[string]string{"darwin": "open", "windows": "explorer"}

const fallbackOpener = "xdg-open"

func launchWithSystem(target string) error {
	opener, known := systemOpeners[runtime.GOOS]

	if !known {
		opener = fallbackOpener
	}

	return exec.Command(opener, target).Start()
}
