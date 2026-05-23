package domain

import (
	"github.com/google/uuid"
)

type User struct {
	uuid string
}

func NewUser() (User, error) {
	uuid := uuid.New().String()
	return User{uuid: uuid}, nil
}

func (u User) UUID() string {
	return u.uuid
}

func (u User) WithUUID(uuid string) (User, error) {
	if uuid == "" {
		return User{}, ErrEmptyUUID
	}
	return User{uuid: uuid}, nil
}
