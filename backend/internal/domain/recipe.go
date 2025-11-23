package domain

import "time"

type Recipe struct {
	ID          int                 `json:"id" db:"id"`
	Title       string              `json:"title" db:"title"`
	Description string              `json:"description" db:"description"`
	Steps       string              `json:"steps" db:"steps"`
	AuthorID    string              `json:"author_id" db:"author_id"`
	Author      string              `json:"author" db:"author"`
	CreatedAt   time.Time           `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at" db:"updated_at"`
	Ingredients []*RecipeIngredient `json:"ingredients"`
}

type RecipeRepository interface {
	Create(recipe *Recipe) error
	GetByID(id int) (*Recipe, error)
	GetAll() ([]*Recipe, error)
	GetByAuthorID(authorID string) ([]*Recipe, error)
	Update(recipe *Recipe) error
	Delete(id int) error
}

type RecipeService interface {
	CreateRecipe(title, description, steps string, ingredients []*RecipeIngredient, authorID, authorNickname string) (*Recipe, error)
	GetRecipe(id int) (*Recipe, error)
	GetAllRecipes() ([]*Recipe, error)
	GetUserRecipes(userID string) ([]*Recipe, error)
	UpdateRecipe(id int, title, description, steps string, ingredients []*RecipeIngredient, authorID string) (*Recipe, error)
	DeleteRecipe(id int, authorID string) error
}
