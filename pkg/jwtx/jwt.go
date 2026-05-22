package jwtx

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	AccessTokenType  = "access"
	RefreshTokenType = "refresh"
)

type Claims struct {
	UserID    uint   `json:"user_id"`
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

type Manager struct {
	secret           []byte
	issuer           string
	accessExpiresIn  time.Duration
	refreshExpiresIn time.Duration
}

func NewManager(secret string, issuer string, accessExpiresIn time.Duration, refreshExpiresIn time.Duration) *Manager {
	return &Manager{secret: []byte(secret), issuer: issuer, accessExpiresIn: accessExpiresIn, refreshExpiresIn: refreshExpiresIn}
}

func (m *Manager) GeneratePair(userID uint) (*TokenPair, error) {
	accessToken, err := m.generate(userID, AccessTokenType, m.accessExpiresIn)
	if err != nil {
		return nil, err
	}
	refreshToken, err := m.generate(userID, RefreshTokenType, m.refreshExpiresIn)
	if err != nil {
		return nil, err
	}
	return &TokenPair{AccessToken: accessToken, RefreshToken: refreshToken, TokenType: "Bearer", ExpiresIn: int64(m.accessExpiresIn.Seconds())}, nil
}

func (m *Manager) ParseAccessToken(tokenString string) (*Claims, error) {
	return m.parseWithType(tokenString, AccessTokenType)
}

func (m *Manager) ParseRefreshToken(tokenString string) (*Claims, error) {
	return m.parseWithType(tokenString, RefreshTokenType)
}

func (m *Manager) generate(userID uint, tokenType string, expiresIn time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:    userID,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(expiresIn)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

func (m *Manager) parseWithType(tokenString string, expectedType string) (*Claims, error) {
	claims, err := m.parse(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.TokenType != expectedType {
		return nil, fmt.Errorf("invalid token type")
	}
	return claims, nil
}

func (m *Manager) parse(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}
