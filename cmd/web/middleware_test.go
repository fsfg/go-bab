package main

import (
    "fmt"
    "net/http"
    "testing"
)

func TestNoSurf(t *testing.T) {
    var mh dumbHTTPHandler

    h := NoSurf(&mh)

    switch v := h.(type) {
    case http.Handler:
    default:
        t.Error(fmt.Sprintf("type isnot http.Handler but %T", v))
    }
}

func TestSessionLoad(t *testing.T) {
    var mh dumbHTTPHandler

    h := SessionLoad(&mh)

    switch v := h.(type) {
    case http.Handler:
    default:
        t.Error(fmt.Sprintf("type isnot http.Handler but %T", v))
    }
}

func TestWriteToConsole(t *testing.T) {
    var mh dumbHTTPHandler

    h := WriteToConsole(&mh)

    switch v := h.(type) {
    case http.Handler:
    default:
        t.Error(fmt.Sprintf("type isnot http.Handler but %T", v))
    }
}
