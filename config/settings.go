package config

import (
	"time"
)

type Settings struct {
	TabWidth          int       `json:"tabWidth"`
	WordWrap          bool      `json:"wordWrap"`
	Minimap           bool      `json:"minimap"`
	MediaQuality      int       `json:"mediaQuality"`
	SidebarWidth      int       `json:"sidebarWidth"`
	SyntaxTheme       string    `json:"syntaxTheme"`
	HoverDelayMs      int       `json:"hoverDelayMs"`
	MultiClickMs      int       `json:"multiClickMs"`
	MaxFileBytes      int64     `json:"maxFileBytes"`
	ShowHiddenFiles   bool      `json:"showHiddenFiles"`
	ShowIgnored       bool      `json:"showIgnoredFiles"`
	CheckUpdates      bool      `json:"checkForUpdates"`
	FormatOnSave      bool      `json:"formatOnSave"`
	FormatOnType      bool      `json:"formatOnType"`
	Suggestions       string    `json:"suggestions"`
	SuggestionDocs    bool      `json:"suggestionDocs"`
	SuggestionPreview bool      `json:"suggestionPreview"`
	SuggestFileWords  string    `json:"fileWords"`
	ArgumentHints     bool      `json:"argumentHints"`
	StatusBar         StatusBar `json:"statusBar"`
}

type StatusBar struct {
	Left   []string `json:"left"`
	Center []string `json:"center"`
	Right  []string `json:"right"`
	Drop   []string `json:"drop"`
}

func (s Settings) HoverDelay() time.Duration { return time.Duration(s.HoverDelayMs) * time.Millisecond }
func (s Settings) MultiClick() time.Duration { return time.Duration(s.MultiClickMs) * time.Millisecond }
