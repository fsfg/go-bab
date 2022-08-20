package handlers

import (
	"local/udemy/course-app/pkg/render"
	"local/udemy/course-app/pkg/config"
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
	render.RenderTemplate(w, "home.page.tmpl")
}

// About is the handler for the about page
func (r *Repository) About(w http.ResponseWriter, req *http.Request) {
	render.RenderTemplate(w, "about.page.tmpl")
}
