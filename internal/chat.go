package internal

import "net/http"

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		a.respond(w, "index.html", nil)
		return
	}

	message := r.FormValue("message")
	if message == "" {
		http.Error(w, "message is required", http.StatusBadRequest)
		return
	}

	model := r.FormValue("model")
	if model == "" {
		model = "gpt-3.5-turbo"
	}

	response, err := a.chat(message, model)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	a.respond(w, "index.html", response)
}

func (a *App) handleAbout(w http.ResponseWriter, r *http.Request) {
	a.respond(w, "about.html", nil)
}
