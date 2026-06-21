package main

import (
	"fmt"
	"net/http"
)

func Redirection(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/v2", 301)
}

func Again(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Welcome to version 2")
}
