package main

import (
	"database/sql"
	"log"
	"os"
	"time"
	"untitled5-solution/internal/middleware"
	"untitled5-solution/internal/repository"
	"untitled5-solution/internal/service"
	nhttp "untitled5-solution/internal/transport/http"
	"untitled5-solution/trie"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func main() {
	// Получение переменных окружения
	dbHost := getEnv("DB_HOST", "postgres")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "myuser")
	dbPassword := getEnv("DB_PASSWORD", "mypassword")
	dbName := getEnv("DB_NAME", "planner")
	dbSSLMode := getEnv("DB_SSLMODE", "disable")

	connStr := "postgres://" + dbUser + ":" + dbPassword + "@" + dbHost + ":" + dbPort + "/" + dbName + "?sslmode=" + dbSSLMode

	var db *sql.DB
	var err error

	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		db, err = sql.Open("postgres", connStr)
		if err != nil {
			log.Printf("Unable to connect to database: %v. Retrying...", err)
			time.Sleep(3 * time.Second)
			continue
		}

		err = db.Ping()
		if err == nil {
			break
		}

		log.Printf("Database ping failed: %v. Retry %d/%d", err, i+1, maxRetries)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		log.Fatal("Failed to connect to database after retries:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	trie.DBSearch = trie.NewTrie(db)

	// ==================== Репозитории ====================
	userRepo := repository.NewUserRepository(db)
	recipeRepo := repository.NewRecipeRepository(db)
	productRepo := repository.NewProductRepository(db)
	recipeIngredientRepo := repository.NewRecipeIngredientRepository(db)
	userIngredientRepo := repository.NewUserIngredientRepository(db)
	refreshRepo := repository.NewRefreshTokenRepository(db) // Новый для refresh tokens

	// ==================== Сервисы ====================
	userService := service.NewUserService(userRepo)
	productService := service.NewProductService(productRepo)
	recipeService := service.NewRecipeService(recipeRepo, productRepo, recipeIngredientRepo)
	userIngredientService := service.NewUserIngredientService(userIngredientRepo, productRepo)

	// JWT
	jwtSecret := getEnv("JWT_SECRET", "your-secret-key-change-in-production")
	tokenService := service.NewTokenService(jwtSecret)

	// ==================== Хэндлеры ====================
	authHandler := nhttp.NewAuthHandler(userService, tokenService, refreshRepo) // Обновлено
	productHandler := nhttp.NewProductHandler(productService)
	recipeHandler := nhttp.NewRecipeHandler(recipeService)
	userIngredientHandler := nhttp.NewUserIngredientHandler(userIngredientService)

	// ==================== Роутер ====================
	router := gin.Default()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Публичные маршруты
	router.POST("/register", authHandler.Register)
	router.POST("/login", authHandler.Login)
	router.POST("/refresh", authHandler.Refresh) // Новый публичный для refresh

	// Защищённые маршруты
	protected := router.Group("/api/v1")
	protected.Use(middleware.JWTAuthMiddleware(tokenService))
	{
		// Продукты (общие для всех)
		protected.POST("/products", productHandler.CreateProduct)
		protected.GET("/products", productHandler.GetAllProducts)
		protected.GET("/products/:id", productHandler.GetProduct)
		protected.PUT("/products/:id", productHandler.UpdateProduct)
		protected.DELETE("/products/:id", productHandler.DeleteProduct)
		protected.GET("/products/search", productHandler.SearchProducts)

		// Рецепты
		protected.POST("/recipes", recipeHandler.CreateRecipe)
		protected.GET("/recipes", recipeHandler.GetAllRecipes)
		protected.GET("/recipes/:id", recipeHandler.GetRecipe)
		protected.GET("/recipes/user/my", recipeHandler.GetUserRecipes)
		protected.PUT("/recipes/:id", recipeHandler.UpdateRecipe)
		protected.DELETE("/recipes/:id", recipeHandler.DeleteRecipe)

		// Пользователи
		protected.GET("/users/:id", authHandler.GetUser)

		// СКЛАД (ИНВЕНТАРЬ) ПОЛЬЗОВАТЕЛЯ
		protected.POST("/inventory", userIngredientHandler.AddToInventory)
		protected.GET("/inventory", userIngredientHandler.GetInventory)
		protected.PUT("/inventory/:id", userIngredientHandler.UpdateInventoryItem)
		protected.DELETE("/inventory/:id", userIngredientHandler.RemoveFromInventory)

		// Новый: logout
		protected.POST("/logout", authHandler.Logout)
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		if err := db.Ping(); err != nil {
			c.JSON(503, gin.H{"status": "database unavailable"})
			return
		}
		c.JSON(200, gin.H{"status": "ok"})
	})

	log.Println("Server starting on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
