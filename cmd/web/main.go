package main

import (
    "encoding/gob"
    "fmt"
    "github.com/alexedwards/scs/v2"
    "gitlab.com/fsfg/bed-and-breakfast/internal/config"
    "gitlab.com/fsfg/bed-and-breakfast/internal/handlers"
    "gitlab.com/fsfg/bed-and-breakfast/internal/models"
    "gitlab.com/fsfg/bed-and-breakfast/internal/render"
    "log"
    "net/http"
    "time"
)

const portNumber = ":8080"

var app config.AppConfig
var session *scs.SessionManager

// main is the main function
func main() {
    err := run()
    if err != nil {
        log.Fatal(err)
    }

    srv := &http.Server {
        Addr: portNumber,
        Handler: routes(&app),
    }

    fmt.Println(fmt.Sprintf("Staring application on port %s", portNumber))
    err = srv.ListenAndServe()

    if err != nil {
        log.Fatal(err)
    }
}

func run() error {
    gob.Register(models.Reservation{})

    app.Debug = true

    session = scs.New()
    session.Lifetime = 24 * time.Hour
    session.Cookie.Persist = true
    session.Cookie.SameSite = http.SameSiteLaxMode
    session.Cookie.Secure = !app.Debug

    app.Session = session

    templatesCache, err := render.CreateTemplatesCache()
    if err != nil {
        // log.Fatal("cannot create templates cache")
        return err
    }

    app.TemplatesCache = templatesCache
    app.UseCache = false

    repo := handlers.NewRepo(&app)
    handlers.NewHandlers(repo)

    render.InitRender(&app)

    return nil
}
