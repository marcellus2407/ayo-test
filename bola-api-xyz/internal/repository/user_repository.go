package repository

import (
	"bola-api-xyz/internal/config"
	"bola-api-xyz/internal/domain"
	"errors"
)

func GetUserByUsername(username string) (*domain.User, error) {
	row := config.DB.QueryRow("SELECT id, username, password FROM users WHERE username = ?", username)
	user := &domain.User{}
	err := row.Scan(&user.ID, &user.Username, &user.Password)
	if err != nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}
