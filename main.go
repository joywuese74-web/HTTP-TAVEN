package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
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

//no.1

func pong(w http.ResponseWriter, r *http.Request) {

	w.Write([]byte("pong"))
}

//no.2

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

//no.3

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

// no.4

func calculating(w http.ResponseWriter, r *http.Request) {
	operator := r.URL.Query().Get("op")
	val1 := r.URL.Query().Get("a")
	val2 := r.URL.Query().Get("b")

	value1, _ := strconv.Atoi(val1)
	value2, _ := strconv.Atoi(val2)

	if operator != "add" || operator != "subtract" || operator != "multiply" {
		w.WriteHeader(400)
		fmt.Fprint(w, "operator is unknown", http.StatusBadRequest)
	}

	result1 := 0

	switch operator {
	case "add":
		result1 = value1 + value2
		fmt.Fprint(w, "the result is ", result1)
	case "subtract":
		result1 = value1 - value2
		fmt.Fprint(w, "the result is ", result1)
	case "multiply":
		result1 = value1 * value2
		fmt.Fprint(w, "the result is ", result1)
	default:
		fmt.Fprint(w, "operation is unknown")
	}

}

// no.5
func headerDetails(w http.ResponseWriter, r *http.Request) {
	//header:=request
	request := r.Header.Get("User-Agent")
	if request == "" || request == " " {
		fmt.Fprint(w, "header is missing")
	}
	fmt.Fprint(w, "You are visiting us using: [User-Agent Info]", request)

}

//no.6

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

//no.7

func Redirection(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/v2", 301)
}

func Again(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Welcome to version 2")
}
