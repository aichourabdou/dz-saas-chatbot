package internal

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
)

type App struct {
	tmpl *template.Template
	mux  *http.ServeMux
}

type pageData struct {
	Models       []string
	DefaultModel string
}

func New() *App {
	tmpl := template.Must(template.ParseGlob("web/*.html"))
	mux := http.NewServeMux()
	app := &App{tmpl: tmpl, mux: mux}
	app.routes()
	return app
}

func (a *App) routes() {
	a.mux.HandleFunc("/about", a.handleAbout)
	a.mux.HandleFunc("/styles.css", a.staticFile("web/styles.css"))
	a.mux.HandleFunc("/app.js", a.staticFile("web/app.js"))
	a.mux.HandleFunc("/", a.handleIndex)
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mux.ServeHTTP(w, r)
}

func (a *App) staticFile(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, path)
	}
}

func (a *App) respond(w http.ResponseWriter, name string, data any) {
	if err := a.tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("template %s: %v", name, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func cleanValue(value string) string {
	return strings.Trim(strings.TrimSpace(value), "'\"")
}

func modelSettings() (string, []string) {
	data, err := os.ReadFile("config/config.yaml")
	if err != nil {
		return "", nil
	}

	defaultModel := ""
	models := []string{}
	inModels := false

	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "default_model:") {
			defaultModel = cleanValue(strings.TrimPrefix(line, "default_model:"))
			continue
		}
		if strings.HasPrefix(line, "available_models:") {
			inModels = true
			continue
		}
		if inModels {
			if strings.HasPrefix(line, "- ") {
				models = append(models, cleanValue(strings.TrimPrefix(line, "- ")))
				continue
			}
			if line != "" && !strings.HasPrefix(line, "#") {
				break
			}
		}
	}

	if defaultModel == "" && len(models) > 0 {
		defaultModel = models[0]
	}
	return defaultModel, models
}
