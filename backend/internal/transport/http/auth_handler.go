package http

import (
	"net/http"
	"time"
	"untitled5-solution/internal/domain"
	"untitled5-solution/internal/middleware"
	"untitled5-solution/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	userService  domain.UserService
	tokenService service.TokenService
	refreshRepo  domain.RefreshTokenRepository
}

func NewAuthHandler(
	userService domain.UserService,
	tokenService service.TokenService,
	refreshRepo domain.RefreshTokenRepository,
) *AuthHandler {
	return &AuthHandler{
		userService:  userService,
		tokenService: tokenService,
		refreshRepo:  refreshRepo,
	}
}

type RegisterRequest struct {
	Nickname string `json:"nickname" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Nickname string `json:"nickname" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Message      string       `json:"message"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	User         UserResponse `json:"user"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type RefreshResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type UserResponse struct {
	ID       string `json:"id"`
	Nickname string `json:"nickname"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid request format", Details: err.Error()})
		return
	}

	user, err := h.userService.Register(req.Nickname, req.Password)
	if err != nil {
		status := http.StatusInternalServerError
		if err == domain.ErrUserAlreadyExists {
			status = http.StatusConflict
		}
		c.JSON(status, ErrorResponse{Error: "Failed to register user", Details: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully",
		"user":    UserResponse{ID: user.ID, Nickname: user.Nickname},
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid request format", Details: err.Error()})
		return
	}

	user, err := h.userService.Authenticate(req.Nickname, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid credentials"})
		return
	}

	accessToken, err := h.tokenService.GenerateAccessToken(user.ID, user.Nickname)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to generate access token"})
		return
	}

	refreshTokenStr, err := h.tokenService.GenerateRefreshToken(user.ID, user.Nickname)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to generate refresh token"})
		return
	}

	refreshToken := &domain.RefreshToken{
		UserID:    user.ID,
		Token:     refreshTokenStr,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}
	if err := h.refreshRepo.Create(refreshToken); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to save refresh token"})
		return
	}

	c.JSON(http.StatusOK, LoginResponse{
		Message:      "Login successful",
		AccessToken:  accessToken,
		RefreshToken: refreshTokenStr,
		User:         UserResponse{ID: user.ID, Nickname: user.Nickname},
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid request format", Details: err.Error()})
		return
	}

	claims, err := h.tokenService.ValidateToken(req.RefreshToken, service.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid refresh token"})
		return
	}

	dbToken, err := h.refreshRepo.GetByToken(req.RefreshToken)
	if err != nil || dbToken == nil || dbToken.ExpiresAt.Before(time.Now()) || dbToken.UserID != claims.UserID {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid or expired refresh token"})
		return
	}

	// Ротация: удаляем все refresh-токены пользователя
	_ = h.refreshRepo.DeleteByUserID(claims.UserID)

	newAccess, _ := h.tokenService.GenerateAccessToken(claims.UserID, claims.UserNickname)
	newRefresh, _ := h.tokenService.GenerateRefreshToken(claims.UserID, claims.UserNickname)

	newRefreshEntity := &domain.RefreshToken{
		UserID:    claims.UserID,
		Token:     newRefresh,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}
	_ = h.refreshRepo.Create(newRefreshEntity)

	c.JSON(http.StatusOK, RefreshResponse{
		AccessToken:  newAccess,
		RefreshToken: newRefresh,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Unauthorized"})
		return
	}

	if err := h.refreshRepo.DeleteByUserID(user.ID); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to logout"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Logout successful"})
}

func (h *AuthHandler) GetUser(c *gin.Context) {
	userID := c.Param("id")
	user, err := h.userService.GetUser(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "User not found"})
		return
	}

	c.JSON(http.StatusOK, UserResponse{
		ID:       user.ID,
		Nickname: user.Nickname,
	})
}
