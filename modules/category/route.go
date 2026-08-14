package category

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.RouterGroup, handler *Handler) {
	categories := router.Group("/categories")

	categories.POST("", handler.Create)
	categories.GET("", handler.FindAll)
	categories.GET("/:id", handler.FindByID)
	categories.PATCH("/:id", handler.Update)
	categories.DELETE("/:id", handler.Delete)
}
