package repository

import (
	"database/sql"
	"time"
	"untitled5-solution/internal/domain"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(user *domain.User) error {
	user.ID = uuid.New().String()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	query := `INSERT INTO users (id, nickname, password, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.Exec(query, user.ID, user.Nickname, user.Password, user.CreatedAt, user.UpdatedAt)
	return err
}

func (r *userRepository) GetByID(id string) (*domain.User, error) {
	user := &domain.User{}
	query := `SELECT id, nickname, password, created_at, updated_at FROM users WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&user.ID, &user.Nickname, &user.Password, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

func (r *userRepository) GetByNickname(nickname string) (*domain.User, error) {
	user := &domain.User{}
	query := `SELECT id, nickname, password, created_at, updated_at FROM users WHERE nickname = $1`
	err := r.db.QueryRow(query, nickname).Scan(&user.ID, &user.Nickname, &user.Password, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}
