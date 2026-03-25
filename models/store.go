package models

type User struct {
	Id          int32  `json:"id"`
	Name        string `json:"name"`
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"`
}

var Users = make(map[int32]User)
var CurrId int32 = 1
