package main

import (
	"fmt"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "It works!")
}

func main() {
	http.HandleFunc("/", helloHandler)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}
}
