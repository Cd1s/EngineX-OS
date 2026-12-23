package main

import (
	"net/url"
)

type Settings struct {
	Channel       int    `json:"channel"`
	Volume        int    `json:"volume"`
	Muted         bool   `json:"muted"`
	MaxTabs       int    `json:"maxTabs"`
	DownloadDir   string `json:"downloadDir,omitempty"`
	SiteMode      string `json:"siteMode"`
	Zoom          int    `json:"zoom"`
	SavePasswords bool   `json:"savePasswords"`
	ClearOnExit   bool   `json:"clearOnExit"`
	SearchEngine  string `json:"searchEngine"`
	AudioMode     string `json:"audioMode"`
	Quality       int    `json:"quality"`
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
	Running          bool           `json:"running"`
	Engine           string         `json:"engine"`
	RuntimeInstalled bool           `json:"runtimeInstalled"`
	RuntimeVersion   string         `json:"runtimeVersion,omitempty"`
	Install          InstallState   `json:"install"`
	Tabs             []TabInfo      `json:"tabs"`
	ActiveTab        string         `json:"activeTab"`
	Bookmarks        []Bookmark     `json:"bookmarks"`
	Settings         Settings       `json:"settings"`
	Minimized        bool           `json:"minimized"`
	Error            string         `json:"error,omitempty"`
	StateDir         string         `json:"stateDir"`
	DownloadDir      string         `json:"downloadDir,omitempty"`
	DownloadRoots    []DownloadRoot `json:"downloadRoots"`
	PendingDownloads []DownloadItem `json:"pendingDownloads"`
	LastDownload     string         `json:"lastDownload,omitempty"`
	Passwords        []PasswordMeta `json:"passwords"`
	PendingSave      *pendingSave   `json:"pendingSave,omitempty"`
	Clipboard        string         `json:"clipboard,omitempty"`
	Selection        *SelectionInfo `json:"selection,omitempty"`
}

type SelectionInfo struct {
	Text     string `json:"text,omitempty"`
	Link     string `json:"link,omitempty"`
	Editable bool   `json:"editable,omitempty"`
}

type ActionRequest struct {
	Action        string  `json:"action"`
	URL           string  `json:"url,omitempty"`
	Title         string  `json:"title,omitempty"`
	TabID         string  `json:"tab,omitempty"`
	Channel       int     `json:"channel,omitempty"`
	Volume        int     `json:"volume,omitempty"`
	Muted         bool    `json:"muted,omitempty"`
	MaxTabs       int     `json:"maxTabs,omitempty"`
	Path          string  `json:"path,omitempty"`
	SiteMode      string  `json:"siteMode,omitempty"`
	Zoom          int     `json:"zoom,omitempty"`
	History       bool    `json:"history,omitempty"`
	Cookies       bool    `json:"cookies,omitempty"`
	Cache         bool    `json:"cache,omitempty"`
	Session       bool    `json:"session,omitempty"`
	All           bool    `json:"all,omitempty"`
	Origin        string  `json:"origin,omitempty"`
	Username      string  `json:"username,omitempty"`
	Password      string  `json:"password,omitempty"`
	ID            string  `json:"id,omitempty"`
	Find          string  `json:"find,omitempty"`
	Pins          bool    `json:"pins,omitempty"`
	ClearOnExit   bool    `json:"clearOnExit,omitempty"`
	SavePasswords bool    `json:"savePasswords,omitempty"`
	SearchEngine  string  `json:"searchEngine,omitempty"`
	Engine        string  `json:"engine,omitempty"`
	AudioMode     string  `json:"audioMode,omitempty"`
	Quality       int     `json:"quality,omitempty"`
	X             float64 `json:"x,omitempty"`
	Y             float64 `json:"y,omitempty"`
}

type HistoryEntry struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Visited string `json:"visited"`
}

type InputRequest struct {
	Tab   string  `json:"tab,omitempty"`
	Kind  string  `json:"kind"`
	X     float64 `json:"x,omitempty"`
	Y     float64 `json:"y,omitempty"`
	Text  string  `json:"text,omitempty"`
	Key   string  `json:"key,omitempty"`
	Dy    float64 `json:"dy,omitempty"`
	Focus bool    `json:"focus,omitempty"`
}

type ReaderPage struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	HTML  string `json:"html"`
	Error string `json:"error,omitempty"`
}

func urlQueryEscape(s string) string { return url.QueryEscape(s) }

type DownloadRoot struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type DownloadItem struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type PathEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type PathList struct {
	Path    string         `json:"path"`
	Parent  string         `json:"parent,omitempty"`
	DirName string         `json:"dirName,omitempty"`
	AtRoot  bool           `json:"atRoot"`
	Dirs    []PathEntry    `json:"dirs"`
	Roots   []DownloadRoot `json:"roots,omitempty"`
}
