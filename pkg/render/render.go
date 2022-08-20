package render

import (
	"html/template"
	"net/http"
	"log"
	"bytes"
	"path/filepath"
	"local/udemy/course-app/pkg/logger"
)

const pagesTemplatesGlob = "./templates/*.page.tmpl"
const layoutsGlob = "./templates/*.layout.tmpl"
// var templateCache = make(map[string]*template.Template)

// RenderTemplate renders a template
func RenderTemplate(writer http.ResponseWriter, tmplName string) {
	// create templates cache
	cache, err := createTemplatesCache()

	// get requested template from cache
	tmpl, ok := cache[tmplName]
	if !ok {
		log.Fatal(err)
	}

	// write template to buffer for errors checking
	buf := new(bytes.Buffer)
	err = tmpl.Execute(buf, nil)
	if err != nil {
		logger.Warn.Println(err)
	}

	// render the template
	_, err = buf.WriteTo(writer)
	if err != nil {
		logger.Warn.Println(err)
	}
}

// createTemplatesCache creates templates cache
func createTemplatesCache() (map[string]*template.Template, error) {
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
