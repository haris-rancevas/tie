package ui

const unsavedMarker = "*"

func UnsavedMark(dirty bool) string {
	if dirty {
		return unsavedMarker
	}

	return ""
}
