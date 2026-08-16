package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/aslamabdika18/gocatering/config"
	"github.com/aslamabdika18/gocatering/database"
	"github.com/aslamabdika18/gocatering/modules/category"
	"github.com/aslamabdika18/gocatering/modules/menu"
	"github.com/aslamabdika18/gocatering/modules/order"
	"github.com/aslamabdika18/gocatering/modules/payment"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("warning: .env file not found, using environment variables")
	}

	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "GoCatering API is running",
		})
	})

	api := router.Group("/api")

	// Register category routes
	categoryRepository := category.NewRepository(db)
	categoryUsecase := category.NewUsecase(categoryRepository)
	categoryHandler := category.NewHandler(categoryUsecase)
	category.RegisterRoutes(api, categoryHandler)

	// Register menu routes
	menuRepository := menu.NewRepository(db)
	menuUsecase := menu.NewUsecase(menuRepository)
	menuHandler := menu.NewHandler(menuUsecase)
	menu.RegisterRoutes(api, menuHandler)

	// Register order routes
	orderRepository := order.NewRepository(db)
	orderUsecase := order.NewUsecase(orderRepository)
	orderHandler := order.NewHandler(orderUsecase)
	order.RegisterRoutes(api, orderHandler)

	// Register payment method routes
	paymentRepository := payment.NewRepository(db)
	paymentUsecase := payment.NewUsecase(paymentRepository)
	paymentHandler := payment.NewHandler(paymentUsecase)
	payment.RegisterRoutes(api, paymentHandler)

	log.Printf("GoCatering running on :%s", cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
