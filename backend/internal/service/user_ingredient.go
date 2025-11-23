package service

import (
	"errors"
	"untitled5-solution/internal/domain"
)

type userIngredientService struct {
	repo        domain.UserIngredientRepository
	productRepo domain.ProductRepository
}

func NewUserIngredientService(repo domain.UserIngredientRepository, productRepo domain.ProductRepository) domain.UserIngredientService {
	return &userIngredientService{
		repo:        repo,
		productRepo: productRepo,
	}
}

func (s *userIngredientService) AddToInventory(userID, productName string, quantity int) (*domain.UserIngredient, error) {
	if quantity <= 0 {
		return nil, errors.New("quantity must be greater than zero")
	}

	// Проверяем существование продукта
	_, err := s.productRepo.GetByName(productName)
	if err != nil {
		return nil, domain.ErrProductNotFound
	}

	// Проверяем, есть ли уже такой продукт у пользователя
	existing, _ := s.repo.GetByUserAndProduct(userID, productName)
	if existing != nil {
		return nil, domain.ErrDuplicateIngredient
	}

	ingredient := &domain.UserIngredient{
		UserID:      userID,
		ProductName: productName,
		Quantity:    quantity,
	}

	if err := s.repo.Create(ingredient); err != nil {
		return nil, err
	}

	return s.repo.GetByID(ingredient.ID)
}

func (s *userIngredientService) UpdateOrAddToInventory(userID, productName string, quantity int) (*domain.UserIngredient, error) {
	if quantity <= 0 {
		return nil, errors.New("quantity must be greater than zero")
	}

	// Проверяем существование продукта
	_, err := s.productRepo.GetByName(productName)
	if err != nil {
		return nil, domain.ErrProductNotFound
	}

	// Проверяем, есть ли уже такой продукт у пользователя
	existing, _ := s.repo.GetByUserAndProduct(userID, productName)
	if existing != nil {
		existing.Quantity = quantity
		if err := s.repo.Update(existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	ingredient := &domain.UserIngredient{
		UserID:      userID,
		ProductName: productName,
		Quantity:    quantity,
	}

	if err := s.repo.Create(ingredient); err != nil {
		return nil, err
	}

	return s.repo.GetByID(ingredient.ID)
}

func (s *userIngredientService) GetInventory(userID string) ([]*domain.UserIngredient, error) {
	return s.repo.GetByUserID(userID)
}

func (s *userIngredientService) UpdateInventoryItem(id string, quantity int) (*domain.UserIngredient, error) {
	if quantity <= 0 {
		return nil, errors.New("quantity must be greater than zero")
	}

	ingredient, err := s.repo.GetByID(id)
	if err != nil {
		return nil, domain.ErrIngredientNotFound
	}

	ingredient.Quantity = quantity
	if err := s.repo.Update(ingredient); err != nil {
		return nil, err
	}

	return ingredient, nil
}

func (s *userIngredientService) RemoveFromInventory(id string) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return domain.ErrIngredientNotFound
	}
	return s.repo.Delete(id)
}
