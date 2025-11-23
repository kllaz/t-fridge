package repository

import (
	"database/sql"
	"time"
	"untitled5-solution/internal/domain"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type recipeIngredientRepository struct {
	db *sql.DB
}

func NewRecipeIngredientRepository(db *sql.DB) domain.RecipeIngredientRepository {
	return &recipeIngredientRepository{db: db}
}

func (r *recipeIngredientRepository) Create(ingredient *domain.RecipeIngredient) error {
	ingredient.ID = uuid.New().String()
	ingredient.CreatedAt = time.Now()

	query := `INSERT INTO recipe_ingredients (id, recipe_id, product_name, quantity, created_at) 
	          VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.Exec(query, ingredient.ID, ingredient.RecipeID, ingredient.ProductName, ingredient.Quantity, ingredient.CreatedAt)
	return err
}

func (r *recipeIngredientRepository) GetByRecipeID(recipeID int) ([]*domain.RecipeIngredient, error) {
	query := `SELECT id, recipe_id, product_name, quantity, created_at 
	          FROM recipe_ingredients WHERE recipe_id = $1`
	rows, err := r.db.Query(query, recipeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ingredients []*domain.RecipeIngredient
	for rows.Next() {
		ingredient := &domain.RecipeIngredient{}
		err := rows.Scan(
			&ingredient.ID,
			&ingredient.RecipeID,
			&ingredient.ProductName,
			&ingredient.Quantity,
			&ingredient.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		ingredients = append(ingredients, ingredient)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return ingredients, nil
}

func (r *recipeIngredientRepository) DeleteByRecipeID(recipeID int) error {
	query := `DELETE FROM recipe_ingredients WHERE recipe_id = $1`
	_, err := r.db.Exec(query, recipeID)
	return err
}

func (r *recipeIngredientRepository) Delete(id string) error {
	query := `DELETE FROM recipe_ingredients WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return domain.ErrIngredientNotFound
	}

	return nil
}
