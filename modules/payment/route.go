package payment

import (
	"github.com/gin-gonic/gin"

	"github.com/aslamabdika18/gocatering/middleware"
)

func RegisterRoutes(
	public *gin.RouterGroup,
	protected *gin.RouterGroup,
	handler *Handler,
) {
	publicPaymentMethods := public.Group("/payment-methods")

	publicPaymentMethods.GET("", handler.FindAll)
	publicPaymentMethods.GET("/:id", handler.FindByID)

	adminPaymentMethods := protected.Group("/payment-methods")
	adminPaymentMethods.Use(middleware.RequireRole("admin"))

	adminPaymentMethods.POST("", handler.Create)
	adminPaymentMethods.PATCH("/:id", handler.Update)
	adminPaymentMethods.DELETE("/:id", handler.Delete)
}
