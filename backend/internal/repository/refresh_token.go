package repository

import (
	"database/sql"
	"time"
	"untitled5-solution/internal/domain"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type refreshTokenRepository struct {
	db *sql.DB
}

func NewRefreshTokenRepository(db *sql.DB) domain.RefreshTokenRepository {
	return &refreshTokenRepository{db: db}
}

func (r *refreshTokenRepository) Create(token *domain.RefreshToken) error {
	token.ID = uuid.New().String()
	token.CreatedAt = time.Now()

	query := `INSERT INTO refresh_tokens (id, user_id, token, expires_at, created_at) 
	          VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.Exec(query, token.ID, token.UserID, token.Token, token.ExpiresAt, token.CreatedAt)
	return err
}

func (r *refreshTokenRepository) GetByToken(token string) (*domain.RefreshToken, error) {
	refreshToken := &domain.RefreshToken{}
	query := `SELECT id, user_id, token, expires_at, created_at 
	          FROM refresh_tokens WHERE token = $1`
	err := r.db.QueryRow(query, token).Scan(
		&refreshToken.ID,
		&refreshToken.UserID,
		&refreshToken.Token,
		&refreshToken.ExpiresAt,
		&refreshToken.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return refreshToken, nil
}

func (r *refreshTokenRepository) DeleteByUserID(userID string) error {
	query := `DELETE FROM refresh_tokens WHERE user_id = $1`
	_, err := r.db.Exec(query, userID)
	return err
}
