package server

import (
	"fmt"
	"net/http"

	"github.com/shahsurajdukhan/shuttle/internal/routes"

)

func Start() {
	routes.RegisterRoutes()

	fmt.Println("===================================")
	fmt.Println("🚖 Shuttle Server Started")
	fmt.Println("Listening on :8080")
	fmt.Println("===================================")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}

}