package menu

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	usecase  *Usecase
	validate *validator.Validate
}

func NewHandler(usecase *Usecase) *Handler {
	return &Handler{
		usecase:  usecase,
		validate: validator.New(),
	}
}

// Create godoc
// @Summary Create menu
// @Description Create a new menu.
// @Tags Menus
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body CreateRequest true "Menu data"
// @Success 201 {object} Menu
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /menus [post]
func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request body",
		})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "validation failed",
			"error":   err.Error(),
		})
		return
	}

	menu, err := h.usecase.Create(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to create menu",
		})
		return
	}

	c.JSON(http.StatusCreated, menu)
}

// FindAll godoc
// @Summary Get menus
// @Description Get all menus.
// @Tags Menus
// @Produce json
// @Success 200 {array} Menu
// @Failure 500 {object} map[string]string
// @Router /menus [get]
func (h *Handler) FindAll(c *gin.Context) {
	menus, err := h.usecase.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to get menus",
		})
		return
	}

	c.JSON(http.StatusOK, menus)
}

// FindByID godoc
// @Summary Get menu
// @Description Get menu by ID.
// @Tags Menus
// @Produce json
// @Param id path int true "Menu ID"
// @Success 200 {object} Menu
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /menus/{id} [get]
func (h *Handler) FindByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid menu id",
		})
		return
	}

	menu, err := h.usecase.FindByID(id)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "menu not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to get menu",
		})
		return
	}

	c.JSON(http.StatusOK, menu)
}

// Update godoc
// @Summary Update menu
// @Description Partially update a menu.
// @Tags Menus
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "Menu ID"
// @Param request body UpdateRequest true "Menu update data"
// @Success 200 {object} Menu
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /menus/{id} [patch]
func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid menu id",
		})
		return
	}

	var req UpdateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request body",
		})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "validation failed",
			"error":   err.Error(),
		})
		return
	}

	if req.CategoryID == nil &&
		req.Name == nil &&
		req.Description == nil &&
		req.Price == nil &&
		req.Stock == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "at least one field is required",
		})
		return
	}

	menu, err := h.usecase.Update(id, req)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "menu not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to update menu",
		})
		return
	}

	c.JSON(http.StatusOK, menu)
}

// Delete godoc
// @Summary Delete menu
// @Description Delete a menu.
// @Tags Menus
// @Security BearerAuth
// @Produce json
// @Param id path int true "Menu ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /menus/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid menu id",
		})
		return
	}

	err = h.usecase.Delete(id)

	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "menu not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to delete menu",
		})
		return
	}

	c.Status(http.StatusNoContent)
}
