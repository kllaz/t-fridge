package repository

import (
	"database/sql"
	"time"
	"untitled5-solution/internal/domain"

	_ "github.com/lib/pq"
)

type productRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) domain.ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(product *domain.Product) error {
	product.CreatedAt = time.Now()
	product.UpdatedAt = time.Now()

	query := `INSERT INTO products (name, measurement, created_at, updated_at) VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(query, product.Name, product.Measurement, product.CreatedAt, product.UpdatedAt)
	return err
}

func (r *productRepository) GetByName(name string) (*domain.Product, error) {
	product := &domain.Product{}
	query := `SELECT name, measurement, created_at, updated_at FROM products WHERE name = $1`
	err := r.db.QueryRow(query, name).Scan(&product.Name, &product.Measurement, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}
	return product, nil
}

func (r *productRepository) GetAll() ([]*domain.Product, error) {
	query := `SELECT name, measurement, created_at, updated_at FROM products ORDER BY name`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*domain.Product
	for rows.Next() {
		product := &domain.Product{}
		err := rows.Scan(&product.Name, &product.Measurement, &product.CreatedAt, &product.UpdatedAt)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *productRepository) Update(product *domain.Product) error {
	product.UpdatedAt = time.Now()

	query := `UPDATE products SET measurement = $1, updated_at = $2 WHERE name = $3`
	result, err := r.db.Exec(query, product.Measurement, product.UpdatedAt, product.Name)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return domain.ErrProductNotFound
	}

	return nil
}

func (r *productRepository) Delete(name string) error {
	query := `DELETE FROM products WHERE name = $1`
	result, err := r.db.Exec(query, name)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return domain.ErrProductNotFound
	}

	return nil
}
