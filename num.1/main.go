package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/ping", pong)
	fmt.Println("server is runing on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func pong(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "pong")
}
