package render

import (
	"html/template"
	"net/http"
	"log"
	"bytes"
	"path/filepath"
	"local/udemy/course-app/pkg/logger"
	"local/udemy/course-app/pkg/config"
)

const pagesTemplatesGlob = "./templates/*.page.tmpl"
const layoutsGlob = "./templates/*.layout.tmpl"

var app *config.AppConfig

// 
func InitRender(a *config.AppConfig) {
	app = a
}

// RenderTemplate renders a template
func RenderTemplate(writer http.ResponseWriter, tmplName string) {
	var cache map[string]*template.Template

	if app.UseCache {
		cache = app.TemplatesCache
	} else {
		cache, _ = CreateTemplatesCache()
	}

	// get requested template from cache
	tmpl, ok := cache[tmplName]
	if !ok {
		log.Fatal(ok)
	}

	// write template to buffer for errors checking
	buf := new(bytes.Buffer)
	_ = tmpl.Execute(buf, nil)

	// render the template
	_, err := buf.WriteTo(writer)
	if err != nil {
		logger.Warn.Println(err)
	}
}

// createTemplatesCache creates templates cache
func CreateTemplatesCache() (map[string]*template.Template, error) {
	cache := map[string]*template.Template{}

	// get all the pages templates
	pages, err := filepath.Glob(pagesTemplatesGlob)
	if err != nil {
		return cache, err
	}

	// fill out the cache
	for _, page := range pages {
		tmplName := filepath.Base(page)

		tmplSet, err := template.New(tmplName).ParseFiles(page)
		if err != nil {
			logger.Warn.Println(err)
			return cache, err
		}

		layouts, err := filepath.Glob(layoutsGlob)
		if err != nil {
			logger.Warn.Println(err)
			return cache, err
		}

		if len(layouts) > 0 {
			tmplSet, err = tmplSet.ParseGlob(layoutsGlob)
			if err != nil {
				logger.Warn.Println(err)
				return cache, err
			}
		}

		cache[tmplName] = tmplSet
	}

	return cache, nil
}
