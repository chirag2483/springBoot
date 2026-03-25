package service

import (
	"galactus/models"
)

func GetAllUsers() map[int32]models.User {

	res := models.Users

	return res

}

func CreateUser(req models.User) models.User {
	user := models.User{
		Id:          models.CurrId,
		Name:        req.Name,
		PhoneNumber: req.PhoneNumber,
		Email:       req.Email,
	}
	models.Users[models.CurrId] = user
	models.CurrId++

	return user
}
