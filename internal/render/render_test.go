package render

import (
	"net/http"
	"testing"

	"gitlab.com/fsfg/bed-and-breakfast/internal/models"
)

func TestAddDefaultData(t *testing.T) {
	var td models.TemplateData

	r, err := getSession()
	if err != nil {
		t.Error(err)
	}

	session.Put(r.Context(), "flash", "123")

	result := addDefaultData(&td, r)
	if result.Flash != "123" {
		t.Error("Flash value of \"123\" not found in session")
	}
}

func getSession() (*http.Request, error) {
	r, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		return nil, err
	}

	ctx := r.Context()
	ctx, _ = session.Load(ctx, r.Header.Get("X-Session"))
	r = r.WithContext(ctx)

	return r, nil
}

func TestRenderTemplate(t *testing.T) {
	pathToTemplates = "./../../templates"
	pagesGlob = pathToTemplates + "/*.page.tmpl"
	layoutsGlob = pathToTemplates + "/*.layout.tmpl"

	tc, err := CreateTemplateCache()
	if err != nil {
		t.Error(err)
	}

	app.TemplateCache = tc

	var ww myWriter

	r, err := getSession()
	if err != nil {
		t.Error(err)
	}

	err = RenderTemplate(&ww, r, "home.page.tmpl", &models.TemplateData{})
	if err != nil {
		t.Error("error writing templates to browser")
	}

	err = RenderTemplate(&ww, r, "non-existing.page.tmpl", &models.TemplateData{})
	if err == nil {
		t.Error("rendered template that does not exist")
	}
}

func TestNewTemplates(t *testing.T) {
	NewTemplates(&testApp)
}

func TestCreateTemplateCache(t *testing.T) {
	pathToTemplates = "./../../templates"
	pagesGlob = pathToTemplates + "/*.page.tmpl"
	layoutsGlob = pathToTemplates + "/*.layout.tmpl"

	_, err := CreateTemplateCache()
	if err != nil {
		t.Error(err)
	}
}
