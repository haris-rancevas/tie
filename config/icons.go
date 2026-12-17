package config

type Icon struct {
	Glyph string `json:"glyph"`
	Color string `json:"color"`
}

type Icons struct {
	Folder      Icon            `json:"folder"`
	FolderOpen  Icon            `json:"folderOpen"`
	File        Icon            `json:"file"`
	ByName      map[string]Icon `json:"byName"`
	ByExtension map[string]Icon `json:"byExtension"`
	UI          UIIcons         `json:"ui"`
}

type UIIcons struct {
	Files               string            `json:"files"`
	Settings            string            `json:"settings"`
	Close               string            `json:"close"`
	Palette             string            `json:"palette"`
	Clock               string            `json:"clock"`
	Errors              string            `json:"errors"`
	Warnings            string            `json:"warnings"`
	Branch              string            `json:"branch"`
	Resize              string            `json:"resize"`
	Grip                string            `json:"grip"`
	Running             string            `json:"running"`
	TabClose            string            `json:"tabClose"`
	FindPrevious        string            `json:"findPrevious"`
	FindNext            string            `json:"findNext"`
	Check               string            `json:"check"`
	CheckboxOn          string            `json:"checkboxOn"`
	UnsupportedTerminal string            `json:"unsupportedTerminal"`
	CheckboxOff         string            `json:"checkboxOff"`
	Preview             string            `json:"preview"`
	Code                string            `json:"code"`
	Back                string            `json:"back"`
	Dropdown            string            `json:"dropdown"`
	Rule                string            `json:"rule"`
	Bullet              string            `json:"bullet"`
	Copy                string            `json:"copy"`
	Copied              string            `json:"copied"`
	CopyHover           string            `json:"copyHover"`
	Breadcrumb          string            `json:"breadcrumb"`
	ExternalLink        string            `json:"externalLink"`
	AnchorLink          string            `json:"anchorLink"`
	Restart             string            `json:"restart"`
	Loading             string            `json:"loading"`
	Alerts              map[string]string `json:"alerts"`
	PreviewTab          string            `json:"previewTab"`
	Jump                string            `json:"jump"`
	Separator           string            `json:"separator"`
	ChangesSeparator    string            `json:"changesSeparator"`
	Symbol              string            `json:"symbol"`
	Problem             string            `json:"problem"`
	Ahead               string            `json:"ahead"`
	Behind              string            `json:"behind"`
	Collapsed           string            `json:"collapsed"`
	Expanded            string            `json:"expanded"`
	Kinds               map[string]Icon   `json:"kinds"`
	GutterRule          string            `json:"gutterRule"`
	IndentGuide         string            `json:"indentGuide"`
	GitHubLink          string            `json:"githubLink"`
	FolderLink          string            `json:"folderLink"`
	FileLink            string            `json:"fileLink"`
	Rounded             map[string]string `json:"rounded"`
}
