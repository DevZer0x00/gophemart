package model

import "time"

// User модель пользователя
type User struct {
	ID           *uint64
	Username     string
	PasswordHash string
	UserBalance
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserBalance struct {
	Balance   Money
	Withdrawn Money
}

func CreateNewUser(username string, passwordHash string) *User {
	return &User{
		Username:     username,
		PasswordHash: passwordHash,
		Balance:      0,
		Withdrawn:    0,
		CreatedAt:    time.Now(),
	}
}
