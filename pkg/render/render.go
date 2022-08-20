package render

import (
	"fmt"
	"html/template"
	"net/http"
	"log"
)

var templateCache = make(map[string]*template.Template)

// RenderTemplate renders a template
func RenderTemplate(writer http.ResponseWriter, tmplName string) {
	var tmpl *template.Template
	var err error

	_, inMap := templateCache[tmplName]

	if !inMap {
		log.Println("creating template and adding to cache")
		err = createTemplateCache(tmplName)
		
		if err != nil {
			log.Println(err)
		}
	} else {
		log.Println("using cached template")
	}

	tmpl = templateCache[tmplName]
	err = tmpl.Execute(writer, nil)

	if err != nil {
		log.Println(err)
	}

}

func createTemplateCache(tmplName string) error {
	templates := []string{
		fmt.Sprintf("./templates/%s", tmplName),
		"./templates/base.layout.tmpl",
	}

	tmpl, err := template.ParseFiles(templates...)

	if err != nil {
		return err
	}

	templateCache[tmplName] = tmpl

	return nil
}
