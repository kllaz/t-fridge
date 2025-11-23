package domain

import "time"

type Product struct {
	Name        string    `json:"name" db:"name"`
	Measurement string    `json:"measurement" db:"measurement"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type RecipeIngredient struct {
	ID          string    `json:"id" db:"id"`
	RecipeID    int       `json:"recipe_id" db:"recipe_id"`
	ProductName string    `json:"product_name" db:"product_name"`
	Quantity    int       `json:"quantity" db:"quantity"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type ProductRepository interface {
	Create(product *Product) error
	GetByName(name string) (*Product, error)
	GetAll() ([]*Product, error)
	Update(product *Product) error
	Delete(name string) error
}

type ProductService interface {
	CreateProduct(name, measurement string) (*Product, error)
	GetProduct(name string) (*Product, error)
	GetAllProducts() ([]*Product, error)
	UpdateProduct(name, measurement string) (*Product, error)
	DeleteProduct(name string) error
}

type RecipeIngredientRepository interface {
	Create(ingredient *RecipeIngredient) error
	GetByRecipeID(recipeID int) ([]*RecipeIngredient, error)
	DeleteByRecipeID(recipeID int) error
	Delete(id string) error
}
