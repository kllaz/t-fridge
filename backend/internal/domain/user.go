package domain

import "time"

type User struct {
	ID        string    `json:"id" db:"id"`
	Nickname  string    `json:"nickname" db:"nickname"`
	Password  string    `json:"-" db:"password"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type UserRepository interface {
	Create(user *User) error
	GetByID(id string) (*User, error)
	GetByNickname(nickname string) (*User, error)
}

type UserService interface {
	Register(nickname, password string) (*User, error)
	Authenticate(nickname, password string) (*User, error)
	GetUser(id string) (*User, error)
}
