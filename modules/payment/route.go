package payment

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.RouterGroup, handler *Handler) {
	paymentMethods := router.Group("/payment-methods")

	paymentMethods.POST("", handler.Create)
	paymentMethods.GET("", handler.FindAll)
	paymentMethods.GET("/:id", handler.FindByID)
	paymentMethods.PATCH("/:id", handler.Update)
	paymentMethods.DELETE("/:id", handler.Delete)
}
