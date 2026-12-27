package model

import "errors"

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	HashPass string `json:"-"`
}

func (u *User) Valid() error {
	if u.Username == "" {
		return errors.New("invalid name")
	}

	return nil
}
