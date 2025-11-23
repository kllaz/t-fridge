package http

import (
	"net/http"
	"time"
	"untitled5-solution/internal/domain"
	"untitled5-solution/internal/middleware"

	"github.com/gin-gonic/gin"
)

type UserIngredientHandler struct {
	service domain.UserIngredientService
}

func NewUserIngredientHandler(service domain.UserIngredientService) *UserIngredientHandler {
	return &UserIngredientHandler{service: service}
}

type AddToInventoryRequest struct {
	ProductName string `json:"product_name" binding:"required"`
	Quantity    int    `json:"quantity" binding:"required,gt=0"`
}

type UpdateInventoryRequest struct {
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

type UserIngredientResponse struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	ProductName string    `json:"product_name"`
	Quantity    int       `json:"quantity"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (h *UserIngredientHandler) AddToInventory(c *gin.Context) {
	var req AddToInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid request", Details: err.Error()})
		return
	}

	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Unauthorized"})
		return
	}

	ingredient, err := h.service.AddToInventory(user.ID, req.ProductName, req.Quantity)
	if err != nil {
		status := http.StatusInternalServerError
		if err == domain.ErrDuplicateIngredient {
			status = http.StatusConflict
		} else if err == domain.ErrProductNotFound {
			status = http.StatusBadRequest
		}
		c.JSON(status, ErrorResponse{Error: "Failed to add to inventory", Details: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, h.convertToResponse(ingredient))
}

func (h *UserIngredientHandler) UpdateOrAddToInventory(c *gin.Context) {
	var req AddToInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid request", Details: err.Error()})
		return
	}

	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Unauthorized"})
		return
	}

	ingredient, err := h.service.UpdateOrAddToInventory(user.ID, req.ProductName, req.Quantity)
	if err != nil {
		status := http.StatusInternalServerError
		if err == domain.ErrProductNotFound {
			status = http.StatusBadRequest
		}
		c.JSON(status, ErrorResponse{Error: "Failed to update inventory", Details: err.Error()})
		return
	}

	c.JSON(http.StatusOK, h.convertToResponse(ingredient))
}

func (h *UserIngredientHandler) GetInventory(c *gin.Context) {
	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Unauthorized"})
		return
	}

	inventory, err := h.service.GetInventory(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to get inventory", Details: err.Error()})
		return
	}

	var response []UserIngredientResponse
	for _, ing := range inventory {
		response = append(response, h.convertToResponse(ing))
	}

	c.JSON(http.StatusOK, response)
}

func (h *UserIngredientHandler) UpdateInventoryItem(c *gin.Context) {
	id := c.Param("id")

	var req UpdateInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid request", Details: err.Error()})
		return
	}

	ingredient, err := h.service.UpdateInventoryItem(id, req.Quantity)
	if err != nil {
		status := http.StatusInternalServerError
		if err == domain.ErrIngredientNotFound {
			status = http.StatusNotFound
		}
		c.JSON(status, ErrorResponse{Error: "Failed to update", Details: err.Error()})
		return
	}

	c.JSON(http.StatusOK, h.convertToResponse(ingredient))
}

func (h *UserIngredientHandler) RemoveFromInventory(c *gin.Context) {
	id := c.Param("id")

	err := h.service.RemoveFromInventory(id)
	if err != nil {
		status := http.StatusInternalServerError
		if err == domain.ErrIngredientNotFound {
			status = http.StatusNotFound
		}
		c.JSON(status, ErrorResponse{Error: "Failed to remove", Details: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item removed from inventory"})
}

func (h *UserIngredientHandler) convertToResponse(ing *domain.UserIngredient) UserIngredientResponse {
	return UserIngredientResponse{
		ID:          ing.ID,
		UserID:      ing.UserID,
		ProductName: ing.ProductName,
		Quantity:    ing.Quantity,
		CreatedAt:   ing.CreatedAt,
		UpdatedAt:   ing.UpdatedAt,
	}
}
