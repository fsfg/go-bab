package main

import (
    "fmt"
    "github.com/justinas/nosurf"
    "local/udemy/course-app/pkg/logger"
    "net/http"
)

func WriteToConsole(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
        logger.Info.Println(fmt.Sprintf("%s %s %s", req.RemoteAddr, req.Method, req.URL.Path))
        next.ServeHTTP(w, req)
    })
}

func NoSurf(next http.Handler) http.Handler {
    csrfHandler := nosurf.New(next)

    csrfHandler.SetBaseCookie(http.Cookie{
        HttpOnly: true,
        Path: "/",
        Secure: false,
        SameSite: http.SameSiteLaxMode,
    })

    return csrfHandler
}
