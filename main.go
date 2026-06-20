package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
)

func main() {
	http.HandleFunc("/hello", query)
	http.HandleFunc("/ping", pong)
	http.HandleFunc("/count", counts)
	http.HandleFunc("/calculate", calculating)
	//http.HandleFunc("/agent", headerDetails)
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
		fmt.Fprint(w, "method not allowed", http.StatusMethodNotAllowed)
	}
	value := r.URL.Query().Get("name")

	if value == "" || value == " " {
		w.Write([]byte("hello Guest!"))
	}
	w.Write([]byte(value))

}

//no.3

func counts(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		fmt.Fprint(w, "send a POST request with text ot count words")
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
		fmt.Fprint(w, "operation is unknown", http.StatusBadRequest)
	}

}

// no.5
// func headerDetails(w http.ResponseWriter, r*http.Request){

// 	request:= r.

// }
