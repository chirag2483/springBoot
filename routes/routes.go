package routes

import (
	"github.com/gin-gonic/gin"

	"galactus/handler"
)

func SetupRoutes(r *gin.Engine) {

	router := r.Group("/v1")

	router.GET("/health", handler.Health)
	router.GET("/user", handler.GetAllUsersHandler)
	router.POST("/user", handler.CreateNewUserHandler)

}
