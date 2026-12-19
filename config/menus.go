package config

type Keymap struct {
	Global map[string]string `json:"global"`
	Editor map[string]string `json:"editor"`
	Tree   map[string]string `json:"tree"`
}

type MenuItem struct {
	Label  string `json:"label"`
	Action string `json:"action"`
	Apart  bool   `json:"apart,omitempty"`
}

func (i MenuItem) IsSeparator() bool { return i.Label == "-" }

type Menu struct {
	Title string     `json:"title"`
	Items []MenuItem `json:"items"`
}

type Menus struct {
	MenuBar        []Menu     `json:"menuBar"`
	ExplorerItem   []MenuItem `json:"explorerItem"`
	ExplorerEmpty  []MenuItem `json:"explorerEmpty"`
	ConfirmDelete  []MenuItem `json:"confirmDelete"`
	ConfirmReplace []MenuItem `json:"confirmReplace"`
	ConfirmClose   []MenuItem `json:"confirmClose"`
	ConfirmQuit    []MenuItem `json:"confirmQuit"`
	ConfirmInstall []MenuItem `json:"confirmInstall"`
	ConfirmUpdate  []MenuItem `json:"confirmUpdate"`
	ServerFailed   []MenuItem `json:"serverFailed"`
	ServerRunning  []MenuItem `json:"serverRunning"`
	AddServer      []MenuItem `json:"addServer"`
	Palette        []MenuItem `json:"palette"`
}
