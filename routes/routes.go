package routes

import (
	"UrlShorterGo/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()

	r.POST("/shorten", handlers.CreateLink)
	r.GET("/:code", handlers.RedirectLink)
	r.GET("/links", handlers.GetAllLinks)
	r.DELETE("/links/:code", handlers.DeleteLink)

	return r

}
