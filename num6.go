package main

import (
	"fmt"
	"net/http"
)

func ApiKey(w http.ResponseWriter, r *http.Request) {
	header := r.Header.Get("X-API-Key")
	hardcoded := "secret123"

	if header == hardcoded {
		w.WriteHeader(200)
		fmt.Fprint(w, "Welcome", http.StatusOK)
	} else {
		w.WriteHeader(401)
		fmt.Fprint(w, "bad key", http.StatusUnauthorized)
		return

	}
}
