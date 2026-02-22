package service

import (
	"bola-api-xyz/internal/repository"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Login(username, password string) (string, error)
}

type authService struct {
	jwtService JWTService
}

func NewAuthService(jwt JWTService) AuthService {
	return &authService{jwtService: jwt}
}

func (s *authService) Login(username, password string) (string, error) {
	user, err := repository.GetUserByUsername(username)
	if err != nil {
		return "", errors.New("invalid username or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("invalid username or password")
	}

	return s.jwtService.GenerateToken(user.ID, user.Username)
}
