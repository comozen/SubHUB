package backend

type ReqToggleLibraryWatch struct {
	Enabled bool `json:"enabled"`
}

type ReplyLibraryWatchStatus struct {
	Enabled   bool   `json:"enabled"`
	Available bool   `json:"available"`
	Reason    string `json:"reason"`
}
