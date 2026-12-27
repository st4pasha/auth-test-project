package repositories

import (
	"errors"
	"jwt-prohect/internal/model"
)

var users = []model.User{}

func RegisterUser(user model.User) (model.User, error) {

	if _, err := GetUser(user.Username); err == nil {
		return model.User{}, err
	}

	users = append(users, user)

	return user, nil
}

func GetUser(username string) (model.User, error) {
	for _, v := range users {
		if v.Username == username {
			return v, nil
		}
	}

	return model.User{}, errors.New("user not found")
}

func LoginUser(username string, hashPass string) (model.User, error) {
	for _, v := range users {
		if v.Username == username && v.HashPass == hashPass {
			return v, nil
		}
	}

	return model.User{}, errors.New("invalid data")
}
