package menu

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.RouterGroup, handler *Handler) {
	menus := router.Group("/menus")

	menus.POST("", handler.Create)
	menus.GET("", handler.FindAll)
	menus.GET("/:id", handler.FindByID)
	menus.PATCH("/:id", handler.Update)
	menus.DELETE("/:id", handler.Delete)
}
