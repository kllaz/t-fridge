package domain

import "time"

type UserIngredient struct {
	ID          string    `json:"id" db:"id"`
	UserID      string    `json:"user_id" db:"user_id"`
	ProductName string    `json:"product_name" db:"product_name"`
	Quantity    int       `json:"quantity" db:"quantity"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type UserIngredientRepository interface {
	Create(ingredient *UserIngredient) error
	GetByID(id string) (*UserIngredient, error)
	GetByUserID(userID string) ([]*UserIngredient, error)
	Update(ingredient *UserIngredient) error
	Delete(id string) error
	GetByUserAndProduct(userID, productName string) (*UserIngredient, error)
}

type UserIngredientService interface {
	AddToInventory(userID, productName string, quantity int) (*UserIngredient, error)
	GetInventory(userID string) ([]*UserIngredient, error)
	UpdateInventoryItem(id string, quantity int) (*UserIngredient, error)
	RemoveFromInventory(id string) error
	UpdateOrAddToInventory(userID, productName string, quantity int) (*UserIngredient, error)
}
