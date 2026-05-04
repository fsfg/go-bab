/*
Package render
*/
package render

import (
	"bytes"
	"errors"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/justinas/nosurf"
	"gitlab.com/fsfg/bed-and-breakfast/internal/config"
	"gitlab.com/fsfg/bed-and-breakfast/internal/helpers"
	"gitlab.com/fsfg/bed-and-breakfast/internal/models"
)

var functions = template.FuncMap{
	"humanDate":  helpers.HumanDate,
	"formatDate": helpers.FormatDate,
	"iterate":    helpers.Iterate,
	"add":        helpers.Add,
	"itoa":       strconv.Itoa,
}

var app *config.AppConfig

var pathToTemplates = "./templates"

// NewRenderer sets the config for the render package
func NewRenderer(a *config.AppConfig) {
	app = a
}

func addDefaultData(td *models.TemplateData, r *http.Request) *models.TemplateData {
	td.Flash = app.Session.PopString(r.Context(), "flash")
	td.Warning = app.Session.PopString(r.Context(), "warning")
	td.Error = app.Session.PopString(r.Context(), "error")
	td.CSRFToken = nosurf.Token(r)
	if app.Session.Exists(r.Context(), "user_id") {
		td.IsAuthenticated = true
	}
	return td
}

func Template(w http.ResponseWriter, r *http.Request, tmpl string, td *models.TemplateData) error {
	var tc map[string]*template.Template

	if app.UseCache {
		// get the template cache from app config
		tc = app.TemplateCache
	} else {
		tc, _ = CreateTemplateCache()
	}

	// get requested template from the cache
	t, ok := tc[tmpl]
	if !ok {
		return errors.New("cannot get template from cache")
	}

	buf := new(bytes.Buffer)

	td = addDefaultData(td, r)

	err := t.Execute(buf, td)
	if err != nil {
		log.Fatal(err)
	}

	_, err = buf.WriteTo(w)
	if err != nil {
		log.Println(err)
		return err
	}

	return nil
}

var pagesGlob = pathToTemplates + "/*.page.tmpl"
var layoutsGlob = pathToTemplates + "/*.layout.tmpl"

func CreateTemplateCache() (map[string]*template.Template, error) {
	// myCache := make(map[string]*template.Template)
	myCache := map[string]*template.Template{}

	pages, err := filepath.Glob(pagesGlob)
	if err != nil {
		return myCache, err
	}

	for _, page := range pages {
		name := filepath.Base(page)
		ts /*templates set*/, err := template.New(name).Funcs(functions).ParseFiles((page))
		if err != nil {
			return myCache, err
		}

		matches, err := filepath.Glob(layoutsGlob)
		if err != nil {
			return myCache, err
		}

		if len(matches) > 0 {
			ts, err = ts.ParseGlob(layoutsGlob)
			if err != nil {
				return myCache, err
			}
		}

		myCache[name] = ts
	}

	return myCache, nil
}
