package tree

import (
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/files"
)

const (
	copiedFullPath     = "Copied full path"
	copiedRelativePath = "Copied relative path"
)

const Selected = ""

type itemAction func(m *Model, target string) tea.Msg

var itemActions = map[string]itemAction{
	"newFile":       (*Model).askNewFile,
	"newFolder":     (*Model).askNewFolder,
	"rename":        (*Model).askRename,
	"delete":        (*Model).askDelete,
	"confirmDelete": (*Model).moveToTrash,
	"replaceOnMove": (*Model).replacePendingMove,
	"copyPath":      func(m *Model, target string) tea.Msg { return m.copyPath(copiedFullPath, target, target) },
	"copyRelativePath": func(m *Model, target string) tea.Msg {
		return m.copyPath(copiedRelativePath, m.rel(target), target)
	},
	"findInFolder": func(_ *Model, target string) tea.Msg { return Find{Folder: files.FolderOf(target)} },
	"findInFiles":  func(m *Model, _ string) tea.Msg { return Find{Folder: m.tree.root} },
}

func Runs(action string) bool {
	_, ok := itemActions[action]

	return ok
}

func (m *Model) run(action, target string) tea.Msg {
	if target == Selected {
		target = m.tree.currentPath()
	}

	return itemActions[action](m, target)
}

func (m *Model) askNewFile(target string) tea.Msg {
	return m.askNewItem(target, false, m.createFile)
}

func (m *Model) askNewFolder(target string) tea.Msg {
	return m.askNewItem(target, true, m.createFolder)
}

func (m *Model) askNewItem(target string, dir bool, create func(dir, name string) tea.Msg) tea.Msg {
	parent := files.FolderOf(target)
	e := newEdit(newItemRow, "", m.tree.currentPath(), func(name string) tea.Msg { return create(parent, name) })
	e.parent, e.dir = parent, dir
	m.tree.startEdit(e)

	return nil
}

func (m *Model) askRename(target string) tea.Msg {
	m.tree.startEdit(newEdit(target, filepath.Base(target), target, func(name string) tea.Msg { return m.rename(target, name) }))

	return nil
}

func (m *Model) askDelete(target string) tea.Msg {
	return Menu{Items: m.cfg.Menus.ConfirmDelete, Target: target, Y: m.tree.cursorRow(), Confirming: true}
}

func (m *Model) createFile(dir, name string) tea.Msg {
	path, err := files.CreateFile(dir, name)

	if err != nil {
		return Failed{Err: err}
	}

	m.tree.reveal(path)

	return Created{Path: path}
}

func (m *Model) createFolder(dir, name string) tea.Msg {
	path, err := files.CreateFolder(dir, name)

	if err != nil {
		return Failed{Err: err}
	}

	m.tree.reveal(path)

	return nil
}

func (m *Model) rename(target, name string) tea.Msg {
	renamed, err := files.Rename(target, name)

	if err != nil {
		return Failed{Err: err}
	}

	return m.followMove(target, renamed, false)
}

func (m *Model) moveToTrash(target string) tea.Msg {
	if err := files.MoveToTrash(target, m.trashDir); err != nil {
		return Failed{Err: err}
	}

	m.tree.refresh()

	return Deleted{Path: target}
}

func (m *Model) copyPath(label, text, target string) tea.Msg {
	row := max(0, m.tree.indexOf(target))

	return Copy{Label: label, Text: text, Y: row - m.tree.firstVisible}
}

func (m *Model) rel(path string) string {
	if r, err := filepath.Rel(m.tree.root, path); err == nil {
		return r
	}

	return path
}
