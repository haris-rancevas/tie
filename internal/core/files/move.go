package files

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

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
