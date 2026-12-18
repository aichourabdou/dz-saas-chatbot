package internal

import (
	"encoding/json"
	"net/http"
)

const defaultModel = "openai/gpt-oss-20b"

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		defaultModel, models := modelSettings()
		a.respond(w, "index.html", pageData{Models: models, DefaultModel: defaultModel})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req chatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if req.Message == "" {
		http.Error(w, "message is required", http.StatusBadRequest)
		return
	}
	if req.Model == "" {
		req.Model = defaultModel
	}

	response, err := a.chat(req.Message, req.History, req.Model)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(chatResponse{Reply: response})
}

func (a *App) handleAbout(w http.ResponseWriter, r *http.Request) {
	a.respond(w, "about.html", nil)
}
