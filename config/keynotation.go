package config

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

var vimModifiers = map[string]string{"c": "ctrl", "m": "alt", "s": "shift"}

var modifierOrder = []string{"alt", "ctrl", "shift"}

const (
	vimOpen          = "<"
	vimClose         = ">"
	vimSeparator     = "-"
	tieSeparator     = "+"
	shiftModifier    = "shift"
	ctrlModifier     = "ctrl"
	unsupportedFound = "unsupported key %q"
	ctrlShiftLetter  = unsupportedFound + ": terminals send ctrl+shift+letter as ctrl+letter"
	shiftNotSent     = unsupportedFound + ": terminals don't send shift with this key"
	spaceKey         = " "
	ctrlSpace        = "@"
	mouseClick       = "click"
)

type keyParts struct {
	held map[string]bool
	base string
}

func tieKey(written string) (string, error) {
	parts, ok := splitKey(written)

	if !ok {
		return "", fmt.Errorf(unsupportedFound, written)
	}

	if parts.base == mouseClick && len(parts.held) == 0 {
		return "", fmt.Errorf(unsupportedFound, written)
	}

	return parts.join(written)
}

func splitKey(written string) (keyParts, bool) {
	inner, isVim := strings.CutPrefix(written, vimOpen)

	if !isVim {
		return splitWith(written, tieSeparator, modifierNames(), tieBase)
	}

	inner, closed := strings.CutSuffix(inner, vimClose)
	parts, ok := splitWith(inner, vimSeparator, vimModifiers, vimBase)

	return parts, ok && closed
}

func splitWith(written, separator string, modifiers map[string]string, base func(string) (string, bool)) (keyParts, bool) {
	fields := strings.Split(written, separator)
	parts := keyParts{held: map[string]bool{}}

	for _, field := range fields[:len(fields)-1] {
		modifier, known := modifiers[strings.ToLower(field)]

		if !known || parts.held[modifier] {
			return parts, false
		}

		parts.held[modifier] = true
	}

	name, known := base(fields[len(fields)-1])
	parts.base = name

	return parts, known
}

func modifierNames() map[string]string {
	names := map[string]string{}

	for _, modifier := range modifierOrder {
		names[modifier] = modifier
	}

	return names
}

func (k keyParts) join(written string) (string, error) {
	normalized, err := k.normalize(written)

	if err != nil {
		return "", err
	}

	var key strings.Builder

	for _, modifier := range modifierOrder {
		if normalized.held[modifier] {
			key.WriteString(modifier + tieSeparator)
		}
	}

	return key.String() + normalized.base, nil
}

func (k keyParts) normalize(written string) (keyParts, error) {
	if k.isLetter() {
		return k.normalizeLetter(written)
	}

	if k.held[shiftModifier] && k.base != mouseClick && !slices.Contains(shiftedKeyNames(), k.base) {
		return k, fmt.Errorf(shiftNotSent, written)
	}

	if k.base == spaceKey && k.held[ctrlModifier] {
		k.base = ctrlSpace
	}

	return k, nil
}

func (k keyParts) isLetter() bool {
	runes := []rune(k.base)

	return len(runes) == 1 && unicode.IsLetter(runes[0])
}

func (k keyParts) normalizeLetter(written string) (keyParts, error) {
	switch {
	case k.held[ctrlModifier] && k.held[shiftModifier]:
		return k, fmt.Errorf(ctrlShiftLetter, written)
	case k.held[shiftModifier]:
		k.base, k.held[shiftModifier] = strings.ToUpper(k.base), false
	case k.held[ctrlModifier]:
		k.base = strings.ToLower(k.base)
	}

	return k, nil
}
