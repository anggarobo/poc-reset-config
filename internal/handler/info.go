package handler

import (
	"encoding/json"
	"net/http"
)

type BuildInfo struct {
	App struct {
		Name string `json:"name"`
	} `json:"app"`
	Commit    string `json:"commit,omitempty"`
	Version   string `json:"version,omitempty"`
	BuildID   string `json:"buildID,omitempty"`
	BuildDate string `json:"buildDate,omitempty"`
}

func NewInfoHandler(appName func() string, info BuildInfo) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		response := info
		response.App.Name = appName()
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "encode build info", http.StatusInternalServerError)
		}
	})
	return mux
}
