package payment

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

	paymentMethod, err := h.usecase.Create(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to create payment method",
		})
		return
	}

	c.JSON(http.StatusCreated, paymentMethod)
}

func (h *Handler) FindAll(c *gin.Context) {
	paymentMethods, err := h.usecase.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to get payment methods",
		})
		return
	}

	c.JSON(http.StatusOK, paymentMethods)
}

func (h *Handler) FindByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid payment method id",
		})
		return
	}

	paymentMethod, err := h.usecase.FindByID(id)

	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "payment method not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to get payment method",
		})
		return
	}

	c.JSON(http.StatusOK, paymentMethod)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid payment method id",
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

	if req.Name == nil && req.IsActive == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "at least one field is required",
		})
		return
	}

	paymentMethod, err := h.usecase.Update(id, req)

	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "payment method not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to update payment method",
		})
		return
	}

	c.JSON(http.StatusOK, paymentMethod)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid payment method id",
		})
		return
	}

	err = h.usecase.Delete(id)

	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "payment method not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to delete payment method",
		})
		return
	}

	c.Status(http.StatusNoContent)
}
