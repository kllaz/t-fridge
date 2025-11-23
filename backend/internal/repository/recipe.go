package repository

import (
	"database/sql"
	"time"
	"untitled5-solution/internal/domain"

	_ "github.com/lib/pq"
)

type recipeRepository struct {
	db *sql.DB
}

func NewRecipeRepository(db *sql.DB) domain.RecipeRepository {
	return &recipeRepository{db: db}
}

func (r *recipeRepository) Create(recipe *domain.Recipe) error {
	recipe.CreatedAt = time.Now()
	recipe.UpdatedAt = time.Now()

	query := `INSERT INTO recipes (title, description, steps, author_id, author, created_at, updated_at) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`
	err := r.db.QueryRow(
		query,
		recipe.Title,
		recipe.Description,
		recipe.Steps,
		recipe.AuthorID,
		recipe.Author,
		recipe.CreatedAt,
		recipe.UpdatedAt,
	).Scan(&recipe.ID)

	return err
}

func (r *recipeRepository) GetByID(id int) (*domain.Recipe, error) {
	recipe := &domain.Recipe{}
	query := `SELECT id, title, description, steps, author_id, author, created_at, updated_at 
	          FROM recipes WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&recipe.ID,
		&recipe.Title,
		&recipe.Description,
		&recipe.Steps,
		&recipe.AuthorID,
		&recipe.Author,
		&recipe.CreatedAt,
		&recipe.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrRecipeNotFound
		}
		return nil, err
	}
	return recipe, nil
}

func (r *recipeRepository) GetAll() ([]*domain.Recipe, error) {
	query := `SELECT id, title, description, steps, author_id, author, created_at, updated_at 
	          FROM recipes ORDER BY created_at DESC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recipes []*domain.Recipe
	for rows.Next() {
		recipe := &domain.Recipe{}
		err := rows.Scan(
			&recipe.ID,
			&recipe.Title,
			&recipe.Description,
			&recipe.Steps,
			&recipe.AuthorID,
			&recipe.Author,
			&recipe.CreatedAt,
			&recipe.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		recipes = append(recipes, recipe)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return recipes, nil
}

func (r *recipeRepository) GetByAuthorID(authorID string) ([]*domain.Recipe, error) {
	query := `SELECT id, title, description, steps, author_id, author, created_at, updated_at 
	          FROM recipes WHERE author_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(query, authorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recipes []*domain.Recipe
	for rows.Next() {
		recipe := &domain.Recipe{}
		err := rows.Scan(
			&recipe.ID,
			&recipe.Title,
			&recipe.Description,
			&recipe.Steps,
			&recipe.AuthorID,
			&recipe.Author,
			&recipe.CreatedAt,
			&recipe.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		recipes = append(recipes, recipe)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return recipes, nil
}

func (r *recipeRepository) Update(recipe *domain.Recipe) error {
	recipe.UpdatedAt = time.Now()

	query := `UPDATE recipes SET title = $1, description = $2, steps = $3, updated_at = $4 WHERE id = $5`
	result, err := r.db.Exec(query, recipe.Title, recipe.Description, recipe.Steps, recipe.UpdatedAt, recipe.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return domain.ErrRecipeNotFound
	}

	return nil
}

func (r *recipeRepository) Delete(id int) error {
	query := `DELETE FROM recipes WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return domain.ErrRecipeNotFound
	}

	return nil
}
