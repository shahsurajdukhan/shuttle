package main

import (
	"fmt"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to Shuttle Api 🚖")
}

func main() {

	http.HandleFunc("/", homeHandler)

	fmt.Println("===================================")
	fmt.Println("🚖 Shuttle Server Started")
	fmt.Println("Listening on :8080")
	fmt.Println("===================================")

	err := http.ListenAndServe(":8080",nil)
	if err !=nil {
		fmt.Println(err)
	}
}