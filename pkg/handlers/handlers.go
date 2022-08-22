package handlers

import (
    "gitlab.com/fsfg/bed-and-breakfast/pkg/config"
    "gitlab.com/fsfg/bed-and-breakfast/pkg/models"
    "gitlab.com/fsfg/bed-and-breakfast/pkg/render"
    "net/http"
)

type Repository struct {
    App *config.AppConfig
}

// Repo the repository used by the handlers
var Repo *Repository

// NewRepo creates a new repository
func NewRepo(app *config.AppConfig) (r *Repository) {
    r = &Repository{
        App: app,
    }
    return
}

// NewHandlers sets repository for the handlers
func NewHandlers(repo *Repository) {
    Repo = repo
}

// Home is the handler for the home page
func (r *Repository) Home(w http.ResponseWriter, req *http.Request) {
    remoteAddr := req.RemoteAddr
    r.App.Session.Put(req.Context(), "remote_addr", remoteAddr)

    render.RenderTemplate(w, "home.page.tmpl", &models.TemplateData{})
}

// About is the handler for the about page
func (r *Repository) About(w http.ResponseWriter, req *http.Request) {
    stringMap := map[string]string{
        "test": "Hello, again",
    }

    remoteAddr := r.App.Session.GetString(req.Context(), "remote_addr")
    stringMap["remote_addr"] = remoteAddr

    render.RenderTemplate(w, "about.page.tmpl", &models.TemplateData{StringMap: stringMap})
}
