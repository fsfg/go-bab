package render

import (
	"fmt"
	"net/http"
	"testing"

	"gitlab.com/fsfg/bed-and-breakfast/internal/models"
)

const flashMsg = "flash message"

func TestAddDefaultData(t *testing.T) {
	var tmplData models.TemplateData

	req, err := getSession()
	if err != nil {
		t.Error(err)
	}

	session.Put(req.Context(), "flash", flashMsg)

	result := addDefaultData(&tmplData, req)

	if result.Flash != flashMsg {
		t.Errorf("\"%s\" not fount in session", flashMsg)
	}
}

func getSession() (*http.Request, error) {
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		return nil, err
	}

	ctx := req.Context()
	ctx, _ = session.Load(ctx, req.Header.Get("X-Session"))
	req = req.WithContext(ctx)

	return req, nil
}

func TestRenderTemplate(t *testing.T) {
	pathToTemplates = "./../../templates"
	pagesTemplatesGlob = fmt.Sprintf("%s/*.page.tmpl", pathToTemplates)
	layoutsGlob = fmt.Sprintf("%s/*.layout.tmpl", pathToTemplates)

	tmplCache, err := CreateTemplatesCache()
	if err != nil {
		t.Error(err)
	}

	app.TemplatesCache = tmplCache

	req, err := getSession()
	if err != nil {
		t.Error(err)
	}

	var ww dumbResponseWriter

	err = RenderTemplate(&ww, req, "home.page.tmpl", &models.TemplateData{})
	if err != nil {
		t.Error("error writing the template to browser")
	}

	err = RenderTemplate(&ww, req, "non-existent.page.tmpl", &models.TemplateData{})
	if err == nil {
		t.Error("rendered template that doesn't exist")
	}
}

func TestInitRender(t *testing.T) {
	InitRender(app)
}

func TestCreateTemplatesCache(t *testing.T) {
	pathToTemplates = "./../../templates"
	pagesTemplatesGlob = fmt.Sprintf("%s/*.page.tmpl", pathToTemplates)
	layoutsGlob = fmt.Sprintf("%s/*.layout.tmpl", pathToTemplates)

	_, err := CreateTemplatesCache()
	if err != nil {
		t.Error(err)
	}
}
