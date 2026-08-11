package app

import (
	"github.com/shahsurajdukhan/shuttle/internal/config"
	"github.com/shahsurajdukhan/shuttle/internal/logger"
	"github.com/shahsurajdukhan/shuttle/internal/routes"
	"github.com/shahsurajdukhan/shuttle/internal/server"
)

func Run() {
	config.LoadEnv()

	logger.Init()
	defer logger.Log.Sync()

	port := config.GetEnv("PORT")

	router := routes.Setup()

	server.Start(router, port)

}