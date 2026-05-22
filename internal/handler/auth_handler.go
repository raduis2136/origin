package handler

import (
	"net/http"

	"radius/internal/service"
	"radius/pkg/response"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	auth service.AuthService
}

type authRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Nickname string `json:"nickname" binding:"omitempty,max=64"`
}

type authResponse struct {
	TokenType    string      `json:"token_type"`
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresIn    int64       `json:"expires_in"`
	User         interface{} `json:"user,omitempty"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func NewAuthHandler(auth service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 40001, err.Error())
		return
	}
	user, tokens, err := h.auth.Register(req.Email, req.Password, req.Nickname)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 40002, err.Error())
		return
	}
	response.Success(c, buildAuthResponse(tokens.TokenType, tokens.AccessToken, tokens.RefreshToken, tokens.ExpiresIn, user))
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 40001, err.Error())
		return
	}
	user, tokens, err := h.auth.Login(req.Email, req.Password)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, 40101, err.Error())
		return
	}
	response.Success(c, buildAuthResponse(tokens.TokenType, tokens.AccessToken, tokens.RefreshToken, tokens.ExpiresIn, user))
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 40001, err.Error())
		return
	}
	tokens, err := h.auth.Refresh(req.RefreshToken)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, 40102, err.Error())
		return
	}
	response.Success(c, buildAuthResponse(tokens.TokenType, tokens.AccessToken, tokens.RefreshToken, tokens.ExpiresIn, nil))
}

func buildAuthResponse(tokenType string, accessToken string, refreshToken string, expiresIn int64, user interface{}) authResponse {
	return authResponse{TokenType: tokenType, AccessToken: accessToken, RefreshToken: refreshToken, ExpiresIn: expiresIn, User: user}
}
