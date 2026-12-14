package ui

const (
	PointerDefault = "default"
	PointerHand    = "pointer"
	PointerText    = "text"
	PointerResize  = "ew-resize"
	PointerDrag    = "grabbing"
	PointerNoDrop  = "no-drop"
)

func X11PointerNames() map[string]string {
	return map[string]string{
		PointerDefault: "left_ptr",
		PointerHand:    "hand2",
		PointerText:    "xterm",
		PointerResize:  "sb_h_double_arrow",
		PointerDrag:    "fleur",
		PointerNoDrop:  "crossed_circle",
	}
}

func HandIf(clickable bool) string {
	if clickable {
		return PointerHand
	}

	return PointerDefault
}

func DropPointer(canDrop bool) string {
	if canDrop {
		return PointerDrag
	}

	return PointerNoDrop
}
