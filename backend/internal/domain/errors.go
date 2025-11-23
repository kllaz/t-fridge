package domain

import "errors"

var (
	ErrUserAlreadyExists   = errors.New("user with this nickname already exists")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrUserNotFound        = errors.New("user not found")
	ErrIngredientNotFound  = errors.New("ingredient not found")
	ErrDuplicateIngredient = errors.New("ingredient already in inventory")
	ErrProductNotFound     = errors.New("product not found")
	ErrRecipeNotFound      = errors.New("recipe not found")
)
