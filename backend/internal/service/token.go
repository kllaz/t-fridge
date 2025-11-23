package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
)

type TokenService interface {
	GenerateAccessToken(userID, userNickname string) (string, error)
	GenerateRefreshToken(userID, userNickname string) (string, error)
	ValidateToken(tokenString string, tokenType TokenType) (*Claims, error)
}

type Claims struct {
	UserID       string    `json:"user_id"`
	UserNickname string    `json:"user_nickname"`
	TokenType    TokenType `json:"token_type"`
	jwt.RegisteredClaims
}

type jwtTokenService struct {
	secretKey []byte
}

func NewTokenService(secretKey string) TokenService {
	return &jwtTokenService{
		secretKey: []byte(secretKey),
	}
}

func (s *jwtTokenService) GenerateAccessToken(userID, userNickname string) (string, error) {
	claims := &Claims{
		UserID:       userID,
		UserNickname: userNickname,
		TokenType:    AccessToken,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secretKey)
}

func (s *jwtTokenService) GenerateRefreshToken(userID, userNickname string) (string, error) {
	claims := &Claims{
		UserID:       userID,
		UserNickname: userNickname,
		TokenType:    RefreshToken,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secretKey)
}

func (s *jwtTokenService) ValidateToken(tokenString string, expectedType TokenType) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		if claims.TokenType != expectedType {
			return nil, errors.New("invalid token type")
		}
		return claims, nil
	}

	return nil, errors.New("invalid token")
}
