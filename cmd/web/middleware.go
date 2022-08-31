package main

import (
    "fmt"
    "github.com/justinas/nosurf"
    "gitlab.com/fsfg/bed-and-breakfast/internal/logger"
    "net/http"
)

func writeToConsoleHandler(next http.Handler) func(w http.ResponseWriter, req *http.Request) {
    return func(w http.ResponseWriter, req *http.Request) {
        logger.Info(fmt.Sprintf("%s %s %s", req.RemoteAddr, req.Method, req.URL.Path))
        next.ServeHTTP(w, req)
    }
}

func WriteToConsole(next http.Handler) http.Handler {
    return http.HandlerFunc(writeToConsoleHandler(next))
}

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
