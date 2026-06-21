package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
)

func counts(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		fmt.Fprint(w, "Send a POST request with text to count words")
		return
	} else if r.Method == http.MethodPost {
		reading, _ := io.ReadAll(r.Body)
		value := len(string(reading))
		actual_value := strconv.Itoa(value)
		fmt.Fprint(w, "the length of the value entered is", actual_value)
	}
}
