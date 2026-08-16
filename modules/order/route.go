package order

import (
	"github.com/gin-gonic/gin"

	"github.com/aslamabdika18/gocatering/middleware"
)

func RegisterRoutes(
	protected *gin.RouterGroup,
	handler *Handler,
) {
	orders := protected.Group("/orders")

	orders.POST("", middleware.RequireRole("customer"), handler.Create)

	orders.GET("", handler.FindAll)
	orders.GET("/:id", handler.FindByID)

	orders.PATCH(
		"/:id/status",
		middleware.RequireRole("admin"),
		handler.UpdateStatus,
	)
}
