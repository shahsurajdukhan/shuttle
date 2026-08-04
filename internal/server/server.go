package server

import (
	"fmt"
	"net/http"

	"go.uber.org/zap"

	"github.com/shahsurajdukhan/shuttle/internal/routes"
	"github.com/shahsurajdukhan/shuttle/internal/config"
	"github.com/shahsurajdukhan/shuttle/internal/logger"

)

func Start() {

	logger.Init()
	defer logger.Log.Sync()

	config.LoadEnv()

	port := config.GetEnv("PORT")

	routes.RegisterRoutes()

	fmt.Println("===================================")
	logger.Log.Info("🚖 Shuttle Server Started")
	logger.Log.Info("Listening on port" , zap.String("port" , port))
	fmt.Println("===================================")

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		panic(err)
	}

}