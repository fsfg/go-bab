package main

import (
	"net/http"
	"testing"
)

func TestNoSurf(t *testing.T) {
	var httpHandler dumbHTTPHandler

	h := NoSurf(&httpHandler)

	switch v := h.(type) {
	case http.Handler: /*do nothing*/
	default:
		t.Errorf("Type is not http.Handler but is %T", v)
	}
}

func TestSessionLoad(t *testing.T) {
	var httpHandler dumbHTTPHandler

	h := SessionLoad(&httpHandler)

	switch v := h.(type) {
	case http.Handler: /*do nothing*/
	default:
		t.Errorf("Type is not http.Handler but is %T", v)
	}
}
