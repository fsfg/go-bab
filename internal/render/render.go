package render

import (
    "bytes"
    "fmt"
    "github.com/justinas/nosurf"
    "gitlab.com/fsfg/bed-and-breakfast/internal/config"
    "gitlab.com/fsfg/bed-and-breakfast/internal/logger"
    "gitlab.com/fsfg/bed-and-breakfast/internal/models"
    "html/template"
    "log"
    "net/http"
    "path/filepath"
)

var pathToTemplates = "./templates"
var pagesTemplatesGlob = fmt.Sprintf("%s/*.page.tmpl", pathToTemplates)
var layoutsGlob = fmt.Sprintf("%s/*.layout.tmpl", pathToTemplates)

var app *config.AppConfig

var functions = template.FuncMap{}

//
func InitRender(a *config.AppConfig) {
    app = a
}

func addDefaultData(tmplData *models.TemplateData, req *http.Request) *models.TemplateData{
    tmplData.Flash = app.Session.PopString(req.Context(), "flash")
    tmplData.Warning = app.Session.PopString(req.Context(), "warning")
    tmplData.Error = app.Session.PopString(req.Context(), "error")
    tmplData.CSRFToken = nosurf.Token(req)
    return tmplData
}

// RenderTemplate renders a template
func RenderTemplate(writer http.ResponseWriter, req *http.Request, tmplName string, tmplData *models.TemplateData) {
    var cache map[string]*template.Template

    if app.UseCache {
        cache = app.TemplatesCache
    } else {
        cache, _ = CreateTemplatesCache()
    }

    // get requested template from cache
    tmpl, ok := cache[tmplName]
    if !ok {
        log.Fatal(fmt.Sprintf("Template \"%s\" doesn't exist", tmplName))
    }

    // populate default templates data
    tmplData = addDefaultData(tmplData, req)

    // write template to buffer for errors checking
    buf := new(bytes.Buffer)
    _ = tmpl.Execute(buf, tmplData)

    // render the template
    _, err := buf.WriteTo(writer)
    if err != nil {
        logger.Warn(err)
    }
}

// CreateTemplatesCache creates templates cache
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

        tmplSet, err := template.New(tmplName).Funcs(functions).ParseFiles(page)
        if err != nil {
            logger.Warn(err)
            return cache, err
        }

        layouts, err := filepath.Glob(layoutsGlob)
        if err != nil {
            logger.Warn(err)
            return cache, err
        }

        if len(layouts) > 0 {
            tmplSet, err = tmplSet.ParseGlob(layoutsGlob)
            if err != nil {
                logger.Warn(err)
                return cache, err
            }
        }

        cache[tmplName] = tmplSet
    }

    return cache, nil
}
