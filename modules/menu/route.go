package menu

import (
	"github.com/gin-gonic/gin"

	"github.com/aslamabdika18/gocatering/middleware"
)

func RegisterRoutes(
	public *gin.RouterGroup,
	protected *gin.RouterGroup,
	handler *Handler,
) {
	publicMenus := public.Group("/menus")

	publicMenus.GET("", handler.FindAll)
	publicMenus.GET("/:id", handler.FindByID)

	adminMenus := protected.Group("/menus")
	adminMenus.Use(middleware.RequireRole("admin"))

	adminMenus.POST("", handler.Create)
	adminMenus.PATCH("/:id", handler.Update)
	adminMenus.DELETE("/:id", handler.Delete)
}
