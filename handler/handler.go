package handler

import (
	"galactus/models"
	"galactus/service"

	"github.com/gin-gonic/gin"
)

func Health(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "OK",
	})
}

func GetAllUsersHandler(c *gin.Context) {

	users := service.GetAllUsers()
	c.JSON(200, gin.H{
		"Users": users,
	})
}

func CreateNewUserHandler(c *gin.Context) {

	var userReq models.User
	if err := c.ShouldBindJSON(&userReq); err != nil {
		c.JSON(400, gin.H{
			"message": "Invalid request body",
		})
	}

	user := service.CreateUser(userReq)

	c.JSON(200, gin.H{
		"User created": user,
	})
}
