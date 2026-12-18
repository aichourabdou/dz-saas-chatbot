package internal

import (
	"html/template"
	"log"
	"net/http"
)

type App struct {
	tmpl *template.Template
	mux  *http.ServeMux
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
