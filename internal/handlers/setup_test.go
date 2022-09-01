package handlers

import (
    "encoding/gob"
    "fmt"
    "github.com/alexedwards/scs/v2"
    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "github.com/justinas/nosurf"
    "gitlab.com/fsfg/bed-and-breakfast/internal/config"
    "gitlab.com/fsfg/bed-and-breakfast/internal/logger"
    "gitlab.com/fsfg/bed-and-breakfast/internal/models"
    "gitlab.com/fsfg/bed-and-breakfast/internal/render"
    "html/template"
    "log"
    "net/http"
    "path/filepath"
    "time"
)

var app config.AppConfig
var session *scs.SessionManager
var pathToTemplates = "./../../templates"
var pagesTemplatesGlob = fmt.Sprintf("%s/*.page.tmpl", pathToTemplates)
var layoutsGlob = fmt.Sprintf("%s/*.layout.tmpl", pathToTemplates)
var functions = template.FuncMap{}

func getRoutes() http.Handler {
    gob.Register(models.Reservation{})

    app.Debug = true

    session = scs.New()
    session.Lifetime = 24 * time.Hour
    session.Cookie.Persist = true
    session.Cookie.SameSite = http.SameSiteLaxMode
    session.Cookie.Secure = !app.Debug

    app.Session = session

    templatesCache, err := CreateTestTemplatesCache()
    if err != nil {
        log.Fatal("cannot create templates cache")
    }

    app.TemplatesCache = templatesCache
    app.UseCache = true

    repo := NewRepo(&app)
    NewHandlers(repo)

    render.InitRender(&app)

    mux := chi.NewRouter()

    mux.Use(middleware.Recoverer)
    mux.Use(LogAccess)
    // mux.Use(NoSurf)
    mux.Use(SessionLoad)

    mux.Get("/", Repo.Home)
    mux.Get("/about", Repo.About)
    mux.Get("/generals-quarters", Repo.Generals)
    mux.Get("/majors-suite", Repo.Majors)
    mux.Get("/search-availability", Repo.Availability)
    mux.Post("/search-availability", Repo.PostAvailability)
    mux.Post("/search-availability-json", Repo.AvailabilityJson)
    mux.Get("/contact", Repo.Contact)
    mux.Get("/make-reservation", Repo.Reservation)
    mux.Post("/make-reservation", Repo.PostReservation)
    mux.Get("/reservation-summary", Repo.ReservationSummary)

    fileserver := http.FileServer(http.Dir("./static/"))
    mux.Handle("/static/*", http.StripPrefix("/static", fileserver))

    return mux
}

// logAccessHandler writes request data to console
func logAccessHandler(next http.Handler) func(w http.ResponseWriter, req *http.Request) {
    return func(w http.ResponseWriter, req *http.Request) {
        logger.Info(fmt.Sprintf("%s %s %s", req.RemoteAddr, req.Method, req.URL.Path))
        next.ServeHTTP(w, req)
    }
}

// LogAccess logs access attempts
func LogAccess(next http.Handler) http.Handler {
    return http.HandlerFunc(logAccessHandler(next))
}

// NoSurf handles CSRF
func NoSurf(next http.Handler) http.Handler {
    csrfHandler := nosurf.New(next)

    csrfHandler.SetBaseCookie(http.Cookie{
        HttpOnly: true,
        Path: "/",
        Secure: !app.Debug,
        SameSite: http.SameSiteLaxMode,
    })

    return csrfHandler
}

// SessionLoad loads and save the session on every request
func SessionLoad(next http.Handler) http.Handler {
    return session.LoadAndSave(next)
}

// CreateTestTemplatesCache creates templates cache
func CreateTestTemplatesCache() (map[string]*template.Template, error) {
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
