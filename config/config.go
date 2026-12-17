package config

import (
	"embed"
)

//go:embed *.json samples/* snippets/*
var defaults embed.FS

const (
	changelogFile = "changelog.json"
	iconsFile     = "icons.json"
)
