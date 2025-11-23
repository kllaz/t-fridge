package service

import (
	"errors"
	"untitled5-solution/internal/domain"
)

type recipeService struct {
	recipeRepo           domain.RecipeRepository
	productRepo          domain.ProductRepository
	recipeIngredientRepo domain.RecipeIngredientRepository
}

func NewRecipeService(recipeRepo domain.RecipeRepository, productRepo domain.ProductRepository, recipeIngredientRepo domain.RecipeIngredientRepository) domain.RecipeService {
	return &recipeService{
		recipeRepo:           recipeRepo,
		productRepo:          productRepo,
		recipeIngredientRepo: recipeIngredientRepo,
	}
}

func (s *recipeService) CreateRecipe(title, description, steps string, ingredients []*domain.RecipeIngredient, authorID, authorNickname string) (*domain.Recipe, error) {
	if title == "" {
		return nil, errors.New("title cannot be empty")
	}
	if steps == "" {
		return nil, errors.New("steps cannot be empty")
	}
	if len(ingredients) == 0 {
		return nil, errors.New("ingredients cannot be empty")
	}

	// Проверяем существование всех продуктов
	for _, ingredient := range ingredients {
		_, err := s.productRepo.GetByName(ingredient.ProductName)
		if err != nil {
			return nil, errors.New("product not found: " + ingredient.ProductName)
		}
	}

	recipe := &domain.Recipe{
		Title:       title,
		Description: description,
		Steps:       steps,
		AuthorID:    authorID,
		Author:      authorNickname,
	}

	err := s.recipeRepo.Create(recipe)
	if err != nil {
		return nil, err
	}

	// Создаем ингредиенты для рецепта
	for _, ingredient := range ingredients {
		ingredient.RecipeID = recipe.ID
		err = s.recipeIngredientRepo.Create(ingredient)
		if err != nil {
			s.recipeRepo.Delete(recipe.ID)
			return nil, err
		}
	}

	return s.GetRecipe(recipe.ID)
}

func (s *recipeService) GetRecipe(id int) (*domain.Recipe, error) {
	recipe, err := s.recipeRepo.GetByID(id)
	if err != nil {
		return nil, domain.ErrRecipeNotFound
	}

	ingredients, err := s.recipeIngredientRepo.GetByRecipeID(id)
	if err != nil {
		return nil, err
	}

	recipe.Ingredients = ingredients
	return recipe, nil
}

func (s *recipeService) GetAllRecipes() ([]*domain.Recipe, error) {
	recipes, err := s.recipeRepo.GetAll()
	if err != nil {
		return nil, err
	}

	for _, recipe := range recipes {
		ingredients, err := s.recipeIngredientRepo.GetByRecipeID(recipe.ID)
		if err != nil {
			return nil, err
		}
		recipe.Ingredients = ingredients
	}

	return recipes, nil
}

func (s *recipeService) GetUserRecipes(userID string) ([]*domain.Recipe, error) {
	recipes, err := s.recipeRepo.GetByAuthorID(userID)
	if err != nil {
		return nil, err
	}

	for _, recipe := range recipes {
		ingredients, err := s.recipeIngredientRepo.GetByRecipeID(recipe.ID)
		if err != nil {
			return nil, err
		}
		recipe.Ingredients = ingredients
	}

	return recipes, nil
}

func (s *recipeService) UpdateRecipe(id int, title, description, steps string, ingredients []*domain.RecipeIngredient, authorID string) (*domain.Recipe, error) {
	recipe, err := s.recipeRepo.GetByID(id)
	if err != nil {
		return nil, domain.ErrRecipeNotFound
	}

	if recipe.AuthorID != authorID {
		return nil, errors.New("you can only update your own recipes")
	}

	// Проверяем существование всех продуктов
	for _, ingredient := range ingredients {
		_, err := s.productRepo.GetByName(ingredient.ProductName)
		if err != nil {
			return nil, errors.New("product not found: " + ingredient.ProductName)
		}
	}

	recipe.Title = title
	recipe.Description = description
	recipe.Steps = steps

	err = s.recipeRepo.Update(recipe)
	if err != nil {
		return nil, err
	}

	// Удаляем старые ингредиенты и создаем новые
	err = s.recipeIngredientRepo.DeleteByRecipeID(id)
	if err != nil {
		return nil, err
	}

	for _, ingredient := range ingredients {
		ingredient.RecipeID = id
		err = s.recipeIngredientRepo.Create(ingredient)
		if err != nil {
			return nil, err
		}
	}

	return s.GetRecipe(id)
}

func (s *recipeService) DeleteRecipe(id int, authorID string) error {
	recipe, err := s.recipeRepo.GetByID(id)
	if err != nil {
		return domain.ErrRecipeNotFound
	}

	if recipe.AuthorID != authorID {
		return errors.New("you can only delete your own recipes")
	}

	err = s.recipeIngredientRepo.DeleteByRecipeID(id)
	if err != nil {
		return err
	}

	return s.recipeRepo.Delete(id)
}
