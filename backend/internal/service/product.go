package service

import (
	"errors"
	"strings"
	"untitled5-solution/internal/domain"
)

type productService struct {
	productRepo domain.ProductRepository
}

func NewProductService(productRepo domain.ProductRepository) domain.ProductService {
	return &productService{
		productRepo: productRepo,
	}
}

func (s *productService) CreateProduct(name, measurement string) (*domain.Product, error) {
	if name == "" {
		return nil, errors.New("product name cannot be empty")
	}
	if measurement == "" {
		return nil, errors.New("measurement cannot be empty")
	}

	name = strings.TrimSpace(strings.ToLower(name))
	measurement = strings.TrimSpace(measurement)

	existingProduct, _ := s.productRepo.GetByName(name)
	if existingProduct != nil {
		return nil, errors.New("product already exists")
	}

	product := &domain.Product{
		Name:        name,
		Measurement: measurement,
	}

	err := s.productRepo.Create(product)
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (s *productService) GetProduct(name string) (*domain.Product, error) {
	name = strings.TrimSpace(strings.ToLower(name))
	return s.productRepo.GetByName(name)
}

func (s *productService) GetAllProducts() ([]*domain.Product, error) {
	return s.productRepo.GetAll()
}

func (s *productService) UpdateProduct(name, measurement string) (*domain.Product, error) {
	if name == "" {
		return nil, errors.New("product name cannot be empty")
	}
	if measurement == "" {
		return nil, errors.New("measurement cannot be empty")
	}

	name = strings.TrimSpace(strings.ToLower(name))
	measurement = strings.TrimSpace(measurement)

	product, err := s.productRepo.GetByName(name)
	if err != nil {
		return nil, domain.ErrProductNotFound
	}

	product.Measurement = measurement
	err = s.productRepo.Update(product)
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (s *productService) DeleteProduct(name string) error {
	name = strings.TrimSpace(strings.ToLower(name))
	return s.productRepo.Delete(name)
}
