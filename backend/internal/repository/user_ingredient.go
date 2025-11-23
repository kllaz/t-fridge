package repository

import (
	"database/sql"
	"time"
	"untitled5-solution/internal/domain"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type userIngredientRepository struct {
	db *sql.DB
}

func NewUserIngredientRepository(db *sql.DB) domain.UserIngredientRepository {
	return &userIngredientRepository{db: db}
}

func (r *userIngredientRepository) Create(ingredient *domain.UserIngredient) error {
	ingredient.ID = uuid.New().String()
	ingredient.CreatedAt = time.Now()
	ingredient.UpdatedAt = time.Now()

	query := `INSERT INTO user_ingredients (id, user_id, product_name, quantity, created_at, updated_at) 
	          VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.Exec(query, ingredient.ID, ingredient.UserID, ingredient.ProductName, ingredient.Quantity, ingredient.CreatedAt, ingredient.UpdatedAt)
	return err
}

func (r *userIngredientRepository) GetByID(id string) (*domain.UserIngredient, error) {
	ingredient := &domain.UserIngredient{}
	query := `SELECT id, user_id, product_name, quantity, created_at, updated_at 
	          FROM user_ingredients WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&ingredient.ID,
		&ingredient.UserID,
		&ingredient.ProductName,
		&ingredient.Quantity,
		&ingredient.CreatedAt,
		&ingredient.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrIngredientNotFound
		}
		return nil, err
	}
	return ingredient, nil
}

func (r *userIngredientRepository) GetByUserID(userID string) ([]*domain.UserIngredient, error) {
	query := `SELECT id, user_id, product_name, quantity, created_at, updated_at 
	          FROM user_ingredients WHERE user_id = $1`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ingredients []*domain.UserIngredient
	for rows.Next() {
		ingredient := &domain.UserIngredient{}
		err := rows.Scan(
			&ingredient.ID,
			&ingredient.UserID,
			&ingredient.ProductName,
			&ingredient.Quantity,
			&ingredient.CreatedAt,
			&ingredient.UpdatedAt,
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

func (r *userIngredientRepository) Update(ingredient *domain.UserIngredient) error {
	ingredient.UpdatedAt = time.Now()

	query := `UPDATE user_ingredients SET quantity = $1, updated_at = $2 WHERE id = $3`
	result, err := r.db.Exec(query, ingredient.Quantity, ingredient.UpdatedAt, ingredient.ID)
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

func (r *userIngredientRepository) Delete(id string) error {
	query := `DELETE FROM user_ingredients WHERE id = $1`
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

func (r *userIngredientRepository) GetByUserAndProduct(userID, productName string) (*domain.UserIngredient, error) {
	ingredient := &domain.UserIngredient{}
	query := `SELECT id, user_id, product_name, quantity, created_at, updated_at 
	          FROM user_ingredients WHERE user_id = $1 AND product_name = $2`
	err := r.db.QueryRow(query, userID, productName).Scan(
		&ingredient.ID,
		&ingredient.UserID,
		&ingredient.ProductName,
		&ingredient.Quantity,
		&ingredient.CreatedAt,
		&ingredient.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return ingredient, nil
}
