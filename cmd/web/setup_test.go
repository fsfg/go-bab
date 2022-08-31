package main

import (
    "net/http"
    "os"
    "testing"
)

func TestMain(m *testing.M) {

    os.Exit(m.Run())
}


type dumbHTTPHandler struct{}

func (mh *dumbHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {}
