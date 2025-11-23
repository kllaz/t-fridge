package http

import (
	"net/http"
	"strconv"
	"strings"
	"time"
	"untitled5-solution/internal/domain"
	"untitled5-solution/internal/middleware"

	"github.com/gin-gonic/gin"
)

type RecipeHandler struct {
	recipeService domain.RecipeService
}

func NewRecipeHandler(recipeService domain.RecipeService) *RecipeHandler {
	return &RecipeHandler{
		recipeService: recipeService,
	}
}

type CreateRecipeRequest struct {
	Title       string                    `json:"title" binding:"required,min=1,max=255"`
	Description string                    `json:"description"`
	Ingredients []RecipeIngredientRequest `json:"ingredients" binding:"required,min=1"`
	Steps       []string                  `json:"steps" binding:"required,min=1"`
}

type RecipeIngredientRequest struct {
	ProductName string `json:"product_name" binding:"required"`
	Quantity    int    `json:"quantity" binding:"required,gt=0"`
}

type UpdateRecipeRequest struct {
	Title       string                    `json:"title" binding:"required,min=1,max=255"`
	Description string                    `json:"description"`
	Ingredients []RecipeIngredientRequest `json:"ingredients" binding:"required,min=1"`
	Steps       []string                  `json:"steps" binding:"required,min=1"`
}

type RecipeResponse struct {
	ID          int                        `json:"id"`
	Title       string                     `json:"title"`
	Description string                     `json:"description"`
	Ingredients []RecipeIngredientResponse `json:"ingredients"`
	Steps       string                     `json:"steps"`
	AuthorID    string                     `json:"author_id"`
	Author      string                     `json:"author"`
	CreatedAt   time.Time                  `json:"created_at"`
	UpdatedAt   time.Time                  `json:"updated_at"`
}

type RecipeIngredientResponse struct {
	ID          string    `json:"id"`
	RecipeID    int       `json:"recipe_id"`
	ProductName string    `json:"product_name"`
	Quantity    int       `json:"quantity"`
	CreatedAt   time.Time `json:"created_at"`
}

func (h *RecipeHandler) CreateRecipe(c *gin.Context) {
	var req CreateRecipeRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request format",
			Details: err.Error(),
		})
		return
	}

	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error: "User not found",
		})
		return
	}

	// Конвертируем шаги в строку (например, JSON или разделенные символом)
	stepsStr := h.convertStepsToString(req.Steps)

	// Конвертируем ингредиенты в доменную модель
	var ingredients []*domain.RecipeIngredient
	for _, ing := range req.Ingredients {
		ingredients = append(ingredients, &domain.RecipeIngredient{
			ProductName: ing.ProductName,
			Quantity:    ing.Quantity,
		})
	}

	recipe, err := h.recipeService.CreateRecipe(req.Title, req.Description, stepsStr, ingredients, user.ID, user.Nickname)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to create recipe",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, h.convertToResponse(recipe))
}

func (h *RecipeHandler) GetRecipe(c *gin.Context) {
	recipeIDStr := c.Param("id")
	recipeID, err := strconv.Atoi(recipeIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid recipe ID",
		})
		return
	}

	recipe, err := h.recipeService.GetRecipe(recipeID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error: "Recipe not found",
		})
		return
	}

	c.JSON(http.StatusOK, h.convertToResponse(recipe))
}

func (h *RecipeHandler) GetAllRecipes(c *gin.Context) {
	recipes, err := h.recipeService.GetAllRecipes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get recipes",
			Details: err.Error(),
		})
		return
	}

	var response []RecipeResponse
	for _, recipe := range recipes {
		response = append(response, h.convertToResponse(recipe))
	}

	c.JSON(http.StatusOK, response)
}

func (h *RecipeHandler) GetUserRecipes(c *gin.Context) {
	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error: "User not found",
		})
		return
	}

	recipes, err := h.recipeService.GetUserRecipes(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get user recipes",
			Details: err.Error(),
		})
		return
	}

	var response []RecipeResponse
	for _, recipe := range recipes {
		response = append(response, h.convertToResponse(recipe))
	}

	c.JSON(http.StatusOK, response)
}

func (h *RecipeHandler) UpdateRecipe(c *gin.Context) {
	recipeIDStr := c.Param("id")
	recipeID, err := strconv.Atoi(recipeIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid recipe ID",
		})
		return
	}

	var req UpdateRecipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request format",
			Details: err.Error(),
		})
		return
	}

	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error: "User not found",
		})
		return
	}

	// Конвертируем шаги в строку
	stepsStr := h.convertStepsToString(req.Steps)

	// Конвертируем ингредиенты в доменную модель
	var ingredients []*domain.RecipeIngredient
	for _, ing := range req.Ingredients {
		ingredients = append(ingredients, &domain.RecipeIngredient{
			ProductName: ing.ProductName,
			Quantity:    ing.Quantity,
		})
	}

	recipe, err := h.recipeService.UpdateRecipe(recipeID, req.Title, req.Description, stepsStr, ingredients, user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to update recipe",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, h.convertToResponse(recipe))
}

func (h *RecipeHandler) DeleteRecipe(c *gin.Context) {
	recipeIDStr := c.Param("id")
	recipeID, err := strconv.Atoi(recipeIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid recipe ID",
		})
		return
	}

	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error: "User not found",
		})
		return
	}

	err = h.recipeService.DeleteRecipe(recipeID, user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to delete recipe",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Recipe deleted successfully",
	})
}

func (h *RecipeHandler) convertStepsToString(steps []string) string {
	// Простой способ: соединяем шаги через разделитель "|STEP|"
	return strings.Join(steps, "|STEP|")
}

func (h *RecipeHandler) convertStringToSteps(stepsStr string) []string {
	// Разделяем строку обратно на массив шагов
	return strings.Split(stepsStr, "|STEP|")
}

func (h *RecipeHandler) convertToResponse(recipe *domain.Recipe) RecipeResponse {
	var ingredients []RecipeIngredientResponse
	for _, ing := range recipe.Ingredients {
		ingredients = append(ingredients, RecipeIngredientResponse{
			ID:          ing.ID,
			RecipeID:    ing.RecipeID,
			ProductName: ing.ProductName,
			Quantity:    ing.Quantity,
			CreatedAt:   ing.CreatedAt,
		})
	}

	// Конвертируем строку шагов обратно в массив для ответа
	stepsArray := h.convertStringToSteps(recipe.Steps)

	return RecipeResponse{
		ID:          recipe.ID,
		Title:       recipe.Title,
		Description: recipe.Description,
		Ingredients: ingredients,
		Steps:       strings.Join(stepsArray, "|STEP|"), // Или можно вернуть как массив, но в домене у нас строка
		AuthorID:    recipe.AuthorID,
		Author:      recipe.Author,
		CreatedAt:   recipe.CreatedAt,
		UpdatedAt:   recipe.UpdatedAt,
	}
}
