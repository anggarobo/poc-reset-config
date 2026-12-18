package handler

import (
	"encoding/json"
	"net/http"

	"poc-reset-config/config"
)

func NewConfigHandler(currentConfig func() config.Config) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /config", func(w http.ResponseWriter, _ *http.Request) {
		current := currentConfig()
		response := struct {
			App struct {
				Name     string `json:"name"`
				LogLevel string `json:"log_level"`
			} `json:"app"`
			Database struct {
				Driver  string `json:"driver"`
				Host    string `json:"host"`
				Port    int    `json:"port"`
				Name    string `json:"name"`
				User    string `json:"user"`
				SSLMode string `json:"sslmode"`
			} `json:"database"`
		}{}
		response.App.Name = current.App.Name
		response.App.LogLevel = current.App.LogLevel
		response.Database.Driver = current.Database.Driver
		response.Database.Host = current.Database.Host
		response.Database.Port = current.Database.Port
		response.Database.Name = current.Database.Name
		response.Database.User = current.Database.User
		response.Database.SSLMode = current.Database.SSLMode

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "encode config response", http.StatusInternalServerError)
		}
	})
	return mux
}
