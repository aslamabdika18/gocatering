package order

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.RouterGroup, handler *Handler) {
	orders := router.Group("/orders")

	orders.POST("", handler.Create)
	orders.GET("", handler.FindAll)
	orders.GET("/:id", handler.FindByID)
	orders.PATCH("/:id/status", handler.UpdateStatus)
}
