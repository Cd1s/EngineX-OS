package main

import (
	"net/url"
)

type Settings struct {
	Channel int  `json:"channel"`
	Volume  int  `json:"volume"`
	Muted   bool `json:"muted"`
	MaxTabs int  `json:"maxTabs"`
}

type Bookmark struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type StoredTab struct {
	URL   string `json:"url"`
	Title string `json:"title,omitempty"`
}

type Session struct {
	Tabs   []StoredTab `json:"tabs"`
	Active int         `json:"active"`
}

type TabInfo struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	URL    string `json:"url"`
	Active bool   `json:"active"`
}

type InstallState struct {
	Installing  bool   `json:"installing"`
	Done        int    `json:"done"`
	Total       int    `json:"total"`
	Downloaded  int64  `json:"downloaded"`
	TotalBytes  int64  `json:"totalBytes"`
	Current     string `json:"current"`
	Phase       string `json:"phase"`
	Error       string `json:"error,omitempty"`
	LastPackage string `json:"lastPackage,omitempty"`
}

type Status struct {
	Running          bool         `json:"running"`
	Engine           string       `json:"engine"`
	RuntimeInstalled bool         `json:"runtimeInstalled"`
	RuntimeVersion   string       `json:"runtimeVersion,omitempty"`
	Install          InstallState `json:"install"`
	Tabs             []TabInfo    `json:"tabs"`
	ActiveTab        string       `json:"activeTab"`
	Bookmarks        []Bookmark   `json:"bookmarks"`
	Settings         Settings     `json:"settings"`
	Minimized        bool         `json:"minimized"`
	Error            string       `json:"error,omitempty"`
	StateDir         string       `json:"stateDir"`
}

type ActionRequest struct {
	Action  string `json:"action"`
	URL     string `json:"url,omitempty"`
	Title   string `json:"title,omitempty"`
	TabID   string `json:"tab,omitempty"`
	Channel int    `json:"channel,omitempty"`
	Volume  int    `json:"volume,omitempty"`
	Muted   bool   `json:"muted,omitempty"`
	MaxTabs int    `json:"maxTabs,omitempty"`
}

type InputRequest struct {
	Tab  string  `json:"tab,omitempty"`
	Kind string  `json:"kind"`
	X    float64 `json:"x,omitempty"`
	Y    float64 `json:"y,omitempty"`
	Text string  `json:"text,omitempty"`
	Key  string  `json:"key,omitempty"`
	Dy   float64 `json:"dy,omitempty"`
}

type ReaderPage struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	HTML  string `json:"html"`
	Error string `json:"error,omitempty"`
}

func urlQueryEscape(s string) string { return url.QueryEscape(s) }
