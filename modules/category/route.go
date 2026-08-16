package category

import (
	"github.com/gin-gonic/gin"

	"github.com/aslamabdika18/gocatering/middleware"
)

func RegisterRoutes(
	public *gin.RouterGroup,
	protected *gin.RouterGroup,
	handler *Handler,
) {
	publicCategories := public.Group("/categories")

	publicCategories.GET("", handler.FindAll)
	publicCategories.GET("/:id", handler.FindByID)

	adminCategories := protected.Group("/categories")
	adminCategories.Use(middleware.RequireRole("admin"))

	adminCategories.POST("", handler.Create)
	adminCategories.PATCH("/:id", handler.Update)
	adminCategories.DELETE("/:id", handler.Delete)
}
