package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func calculating(w http.ResponseWriter, r *http.Request) {
	operator := r.URL.Query().Get("op")
	val1 := r.URL.Query().Get("a")
	val2 := r.URL.Query().Get("b")

	value1, _ := strconv.Atoi(val1)
	value2, _ := strconv.Atoi(val2)

	if operator != "add" && operator != "subtract" && operator != "multiply" {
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
