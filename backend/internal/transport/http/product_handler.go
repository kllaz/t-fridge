package http

import (
	"net/http"
	"strconv"
	"time"
	"untitled5-solution/internal/domain"
	"untitled5-solution/trie"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productService domain.ProductService
}

func NewProductHandler(productService domain.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

type CreateProductRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=255"`
	Measurement string `json:"measurement" binding:"required"`
}

type UpdateProductRequest struct {
	Measurement string `json:"measurement" binding:"required"`
}

type ProductResponse struct {
	Name        string    `json:"name"`
	Measurement string    `json:"measurement"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req CreateProductRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request format",
			Details: err.Error(),
		})
		return
	}

	product, err := h.productService.CreateProduct(req.Name, req.Measurement)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "product already exists" {
			status = http.StatusConflict
		}
		c.JSON(status, ErrorResponse{
			Error:   "Failed to create product",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, ProductResponse{
		Name:        product.Name,
		Measurement: product.Measurement,
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	})
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	productName := c.Param("name")

	product, err := h.productService.GetProduct(productName)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error: "Product not found",
		})
		return
	}

	c.JSON(http.StatusOK, ProductResponse{
		Name:        product.Name,
		Measurement: product.Measurement,
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	})
}

func (h *ProductHandler) GetAllProducts(c *gin.Context) {
	products, err := h.productService.GetAllProducts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get products",
			Details: err.Error(),
		})
		return
	}

	var response []ProductResponse
	for _, product := range products {
		response = append(response, ProductResponse{
			Name:        product.Name,
			Measurement: product.Measurement,
			CreatedAt:   product.CreatedAt,
			UpdatedAt:   product.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, response)
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	productName := c.Param("name")

	var req UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request format",
			Details: err.Error(),
		})
		return
	}

	product, err := h.productService.UpdateProduct(productName, req.Measurement)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to update product",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, ProductResponse{
		Name:        product.Name,
		Measurement: product.Measurement,
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	})
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	productName := c.Param("name")

	err := h.productService.DeleteProduct(productName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to delete product",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Product deleted successfully",
	})
}

func (h *ProductHandler) SearchProducts(c *gin.Context) {
	prefix := c.Query("prefix")
	if prefix == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Prefix query parameter is required",
		})
		return
	}

	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	results := trie.DBSearch.CommonPrefixList(prefix, limit)

	c.JSON(http.StatusOK, gin.H{
		"results": results,
	})
}
