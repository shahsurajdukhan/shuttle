package routes

import (
	"net/http"

	"github.com/shahsurajdukhan/shuttle/internal/handler"
)

func RegisterRoutes() {
	http.HandleFunc("/", handler.Home)
}