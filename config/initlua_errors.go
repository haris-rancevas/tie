package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

const (
	jsonErrorPrefix = "json: "
	numberPrefix    = "number "
)

func settingError(key string, err error) string {
	var typeErr *json.UnmarshalTypeError

	if errors.As(err, &typeErr) && isWholeNumber(typeErr.Value) {
		err = errOutOfRange
	} else if errors.As(err, &typeErr) {
		return fmt.Sprintf("tie.opt.%s: want %s, got %s", settingPath(typeErr.Field), luaTypeName(typeErr.Type), typeErr.Value)
	}

	return fmt.Sprintf("tie.opt.%s: %s", key, strings.TrimPrefix(err.Error(), jsonErrorPrefix))
}

func luaTypeName(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Slice:
		return "list of " + luaTypeName(t.Elem())
	case reflect.String:
		return "string"
	case reflect.Bool:
		return "boolean"
	case reflect.Struct, reflect.Map:
		return "table"
	default:
		return "number"
	}
}

func settingPath(field string) string {
	names := strings.Split(field, ".")

	return strings.Join(slices.DeleteFunc(names, isListIndex), ".")
}

func isListIndex(name string) bool {
	_, err := strconv.Atoi(name)

	return err == nil
}

func isWholeNumber(value string) bool {
	number, isNumber := strings.CutPrefix(value, numberPrefix)
	parsed, err := strconv.ParseFloat(number, 64)

	return isNumber && err == nil && parsed == math.Trunc(parsed)
}
