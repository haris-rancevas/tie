package files

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	errEmptyName  = errors.New("name is empty")
	ErrExists     = errors.New("already exists")
	errHoldsItem  = errors.New("holds the item being moved")
	errIntoItself = errors.New("cannot move into itself")
)

func resolve(dir, name string) (string, error) {
	name = strings.TrimSpace(name)
	if strings.Trim(name, "/") == "" {
		return "", errEmptyName
	}
	return filepath.Join(dir, name), nil
}

func CreateFile(dir, name string) (string, error) {
	path, err := resolve(dir, name)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	return path, file.Close()
}

func CreateFolder(dir, name string) (string, error) {
	path, err := resolve(dir, name)
	if err != nil {
		return "", err
	}
	return path, os.MkdirAll(path, 0o755)
}

func Rename(path, newName string) (string, error) {
	target, err := resolve(filepath.Dir(path), newName)
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(target); err == nil {
		return "", fmt.Errorf("%s already exists", filepath.Base(target))
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", err
	}
	return target, os.Rename(path, target)
}

func MoveToTrash(path, trashDir string) error {
	if err := os.MkdirAll(trashDir, 0o755); err != nil {
		return err
	}
	return os.Rename(path, freeName(trashDir, filepath.Base(path)))
}

func freeName(dir, name string) string {
	candidate := filepath.Join(dir, name)
	if _, err := os.Lstat(candidate); err != nil {
		return candidate
	}
	ext := filepath.Ext(name)
	return filepath.Join(dir, fmt.Sprintf("%s %s%s", strings.TrimSuffix(name, ext), time.Now().Format("15.04.05.000"), ext))
}

func TrashDir() string {
	home, _ := os.UserHomeDir()
	if mac := filepath.Join(home, ".Trash"); isDir(mac) {
		return mac
	}
	return filepath.Join(home, ".local", "share", "Trash", "files")
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// FolderOf is the path itself when it is a folder, else the folder holding it.
func FolderOf(path string) string {
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return path
	}
	return filepath.Dir(path)
}

// Moved is where path ends up when from is renamed to to, if path is from or inside it.
func Moved(path, from, to string) (string, bool) {
	rest, ok := strings.CutPrefix(path, from)
	if !ok || rest != "" && !strings.HasPrefix(rest, string(filepath.Separator)) {
		return "", false
	}
	return to + rest, true
}

const replacedHolderPrefix = ".tie-replaced-"

func MoveInto(path, dir string, replace bool) (string, error) {
	target := filepath.Join(dir, filepath.Base(path))
	source, into := resolvedItem(path), resolvedFolder(dir)
	name := filepath.Base(target)

	if isWithin(source, filepath.Join(into, name)) {
		return "", fmt.Errorf("%s %w", name, errHoldsItem)
	}

	if isWithin(into, source) {
		return "", fmt.Errorf("%s %w", name, errIntoItself)
	}

	if _, err := os.Lstat(target); err != nil {
		return landedAt(target, os.Rename(path, target))
	}

	if !replace {
		return "", fmt.Errorf("%s %w", name, ErrExists)
	}

	return landedAt(target, replaceWith(path, target))
}

func landedAt(target string, err error) (string, error) {
	if err != nil {
		return "", err
	}

	return target, nil
}

func replaceWith(path, target string) error {
	holder, err := os.MkdirTemp(filepath.Dir(target), replacedHolderPrefix)

	if err != nil {
		return err
	}

	old := filepath.Join(holder, filepath.Base(target))

	if err := os.Rename(target, old); err != nil {
		_ = os.Remove(holder)

		return err
	}

	if err := os.Rename(path, target); err != nil {
		return restoreReplaced(old, target, holder, err)
	}

	_ = os.RemoveAll(holder)

	return nil
}

func restoreReplaced(old, target, holder string, cause error) error {
	if err := os.Rename(old, target); err != nil {
		return errors.Join(cause, fmt.Errorf("original kept in %s: %w", holder, err))
	}

	_ = os.Remove(holder)

	return cause
}

func Stays(path, dir string) bool {
	source, into := resolvedItem(path), resolvedFolder(dir)

	return filepath.Dir(source) == into || isWithin(into, source)
}

func isWithin(path, dir string) bool {
	_, within := Moved(path, dir, dir)

	return within
}

func resolvedFolder(dir string) string {
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		return real
	}

	if parent := filepath.Dir(dir); parent != dir {
		return filepath.Join(resolvedFolder(parent), filepath.Base(dir))
	}

	return dir
}

func resolvedItem(path string) string {
	return filepath.Join(resolvedFolder(filepath.Dir(path)), filepath.Base(path))
}
