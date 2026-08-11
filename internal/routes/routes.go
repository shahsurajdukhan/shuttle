package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/shahsurajdukhan/shuttle/internal/handler"
)

func Setup() *gin.Engine {
	router := gin.Default()

	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", handler.Health)
	}
	return router
}