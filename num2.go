package main

import (
	"fmt"
	"net/http"
)

func query(w http.ResponseWriter, r *http.Request) {

	if r.Method != "GET" {
		w.WriteHeader(405)
		fmt.Fprint(w, "method not allowed", http.StatusMethodNotAllowed)
	}
	value := r.URL.Query().Get("name")

	if value == "" {
		w.Write([]byte("Hello, Guest!"))
	}
	fmt.Fprint(w, "Hello, ", value, "!")

}
