package config

type Theme struct {
	Name            string            `json:"name"`
	SyntaxTheme     string            `json:"syntaxTheme"`
	Background      string            `json:"background"`
	PanelBackground string            `json:"panelBackground"`
	Border          string            `json:"border"`
	Foreground      string            `json:"foreground"`
	Muted           string            `json:"muted"`
	Accent          string            `json:"accent"`
	ModalBorder     string            `json:"modalBorder"`
	Success         string            `json:"success"`
	Selection       string            `json:"selection"`
	SearchMatch     string            `json:"searchMatch"`
	CursorLine      string            `json:"cursorLine"`
	Error           string            `json:"error"`
	Warning         string            `json:"warning"`
	StatusBar       string            `json:"statusBar"`
	BrightText      string            `json:"brightText"`
	DarkText        string            `json:"darkText"`
	Git             map[string]Marker `json:"git"`
}

type Marker struct {
	Color string `json:"color"`
	Badge string `json:"badge"`
}
