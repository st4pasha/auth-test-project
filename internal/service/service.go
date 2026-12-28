package service

import (
	"errors"
	"jwt-prohect/internal/dto"
	"jwt-prohect/internal/model"
	"jwt-prohect/internal/repositories"

	"golang.org/x/crypto/bcrypt"
)

var lastID = 0

func RegisterUser(userDTO dto.UserDTO) (model.User, error) {
	hashPass, err := bcrypt.GenerateFromPassword([]byte(userDTO.Password), bcrypt.DefaultCost)

	if err != nil {
		return model.User{}, err
	}

	user := model.User{
		ID:       lastID + 1,
		Username: userDTO.Username,
		HashPass: string(hashPass),
	}

	if err := user.Valid(); err != nil {
		return model.User{}, err
	}

	lastID++

	createdUser, err := repositories.RegisterUser(user)

	if err != nil {
		return model.User{}, err
	}

	return createdUser, nil
}

func LoginUser(username string, pass string) (model.User, error) {

	user, err := repositories.GetUser(username)

	if err != nil {
		return model.User{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.HashPass), []byte(pass)); err != nil {

		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return model.User{}, errors.New("invalid password")
		}

		return model.User{}, err
	}

	return user, nil
}
