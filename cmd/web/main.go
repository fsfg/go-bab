package main

import (
    "local/udemy/course-app/pkg/config"
    "local/udemy/course-app/pkg/handlers"
    "local/udemy/course-app/pkg/render"
    "fmt"
    "net/http"
    "log"
)

const portNumber = ":8080"

// main is the main function
func main() {
    var app config.AppConfig

    templatesCache, err := render.CreateTemplatesCache()
    if err != nil {
        log.Fatal("cannot create templates cache")
    }

    app.TemplatesCache = templatesCache
    app.UseCache = false

    repo := handlers.NewRepo(&app)
    handlers.NewHandlers(repo)

    render.InitRender(&app)

    http.HandleFunc("/", handlers.Repo.Home)
    http.HandleFunc("/about", handlers.Repo.About)

    fmt.Println(fmt.Sprintf("Staring application on port %s", portNumber))
    _ = http.ListenAndServe(portNumber, nil)
}
