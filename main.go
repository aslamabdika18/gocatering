package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/aslamabdika18/gocatering/docs"

	"github.com/aslamabdika18/gocatering/config"
	"github.com/aslamabdika18/gocatering/database"
	"github.com/aslamabdika18/gocatering/database/seed"
	"github.com/aslamabdika18/gocatering/middleware"
	"github.com/aslamabdika18/gocatering/modules/category"
	"github.com/aslamabdika18/gocatering/modules/menu"
	"github.com/aslamabdika18/gocatering/modules/order"
	"github.com/aslamabdika18/gocatering/modules/payment"
	"github.com/aslamabdika18/gocatering/modules/user"
)

// @title GoCatering API
// @version 1.0
// @description REST API untuk manajemen bisnis catering.
// @description Menyediakan authentication, authorization, category, menu, order, dan payment method management.
//
// @host localhost:8080
// @BasePath /api
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Masukkan token JWT dengan format: Bearer {token}
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("warning: .env file not found, using environment variables")
	}

	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}

	if err := seed.Admin(db, cfg); err != nil {
		log.Fatal(err)
	}

	router := gin.Default()
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health godoc
	// @Summary Health check
	// @Description Check whether the API is running.
	// @Tags System
	// @Produce json
	// @Success 200 {object} map[string]string
	// @Router /health [get]
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "GoCatering API is running",
		})
	})

	api := router.Group("/api")

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.JWTAuth(cfg.JWTSecret))

	// Register category routes
	categoryRepository := category.NewRepository(db)
	categoryUsecase := category.NewUsecase(categoryRepository)
	categoryHandler := category.NewHandler(categoryUsecase)
	category.RegisterRoutes(api, protected, categoryHandler)

	// Register menu routes
	menuRepository := menu.NewRepository(db)
	menuUsecase := menu.NewUsecase(menuRepository)
	menuHandler := menu.NewHandler(menuUsecase)
	menu.RegisterRoutes(api, protected, menuHandler)

	// Register order routes
	orderRepository := order.NewRepository(db)
	orderUsecase := order.NewUsecase(orderRepository)
	orderHandler := order.NewHandler(orderUsecase)
	order.RegisterRoutes(protected, orderHandler)

	// Register payment method routes
	paymentRepository := payment.NewRepository(db)
	paymentUsecase := payment.NewUsecase(paymentRepository)
	paymentHandler := payment.NewHandler(paymentUsecase)
	payment.RegisterRoutes(api, protected, paymentHandler)

	// Register user routes
	userRepository := user.NewRepository(db)
	userUsecase := user.NewUsecase(userRepository, cfg.JWTSecret)
	userHandler := user.NewHandler(userUsecase)
	user.RegisterRoutes(api, userHandler)

	log.Printf("GoCatering running on :%s", cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
