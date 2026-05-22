package service

import (
	"errors"

	"radius/internal/model"
	"radius/internal/repository"
	"radius/pkg/jwtx"

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(email string, password string, nickname string) (*model.User, *jwtx.TokenPair, error)
	Login(email string, password string) (*model.User, *jwtx.TokenPair, error)
	Refresh(refreshToken string) (*jwtx.TokenPair, error)
}

type authService struct {
	users repository.UserRepository
	jwt   *jwtx.Manager
}

func NewAuthService(users repository.UserRepository, jwtManager *jwtx.Manager) AuthService {
	return &authService{users: users, jwt: jwtManager}
}

func (s *authService) Register(email string, password string, nickname string) (*model.User, *jwtx.TokenPair, error) {
	existing, err := s.users.FindByEmail(email)
	if err != nil {
		return nil, nil, err
	}
	if existing != nil {
		return nil, nil, errors.New("email already exists")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, err
	}
	user := &model.User{Email: email, PasswordHash: string(hash), Nickname: nickname}
	if err := s.users.Create(user); err != nil {
		return nil, nil, err
	}
	tokens, err := s.jwt.GeneratePair(user.ID)
	return user, tokens, err
}

func (s *authService) Login(email string, password string) (*model.User, *jwtx.TokenPair, error) {
	user, err := s.users.FindByEmail(email)
	if err != nil {
		return nil, nil, err
	}
	if user == nil {
		return nil, nil, errors.New("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, nil, errors.New("invalid credentials")
	}
	tokens, err := s.jwt.GeneratePair(user.ID)
	return user, tokens, err
}

func (s *authService) Refresh(refreshToken string) (*jwtx.TokenPair, error) {
	claims, err := s.jwt.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}
	user, err := s.users.FindByID(claims.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}
	return s.jwt.GeneratePair(claims.UserID)
}
