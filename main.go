package main

import (
	"fmt"

	"log"
	"net/http"
)

func main() {

	http.HandleFunc("/ping", pong)
	http.HandleFunc("/hello", query)
	http.HandleFunc("/count", counts)
	http.HandleFunc("/calculate", calculating)
	http.HandleFunc("/agent", headerDetails)
	http.HandleFunc("/dashboard", ApiKey)
	http.HandleFunc("/legacy", Redirection)
	http.HandleFunc("/v2", Again)

	fmt.Println("server is runing on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
