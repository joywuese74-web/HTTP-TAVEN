package main

import (
	"fmt"
	"net/http"
)

func headerDetails(w http.ResponseWriter, r *http.Request) {
	//header:=request
	request := r.Header.Get("User-Agent")
	if request == "" || request == " " {
		fmt.Fprint(w, "header is missing")
	}
	fmt.Fprint(w, "You are visiting us using: [User-Agent Info]", request)

}
