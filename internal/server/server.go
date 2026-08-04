package server

import (
	"fmt"
	"net/http"

	"github.com/shahsurajdukhan/shuttle/internal/routes"
	"github.com/shahsurajdukhan/shuttle/internal/config"

)

func Start() {

	config.LoadEnv()

	port := config.GetEnv("PORT")

	routes.RegisterRoutes()

	fmt.Println("===================================")
	fmt.Println("🚖 Shuttle Server Started")
	fmt.Println("Listening on " + config.GetEnv("PORT"))
	fmt.Println("===================================")

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		panic(err)
	}

}