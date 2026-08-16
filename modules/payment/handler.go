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

// Create godoc
// @Summary Create payment method
// @Description Create a payment method. Admin only.
// @Tags Payment Methods
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body CreateRequest true "Payment method data"
// @Success 201 {object} PaymentMethod
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /payment-methods [post]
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

// FindAll godoc
// @Summary Get payment methods
// @Description Get all payment methods.
// @Tags Payment Methods
// @Produce json
// @Success 200 {array} PaymentMethod
// @Failure 500 {object} map[string]string
// @Router /payment-methods [get]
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

// FindByID godoc
// @Summary Get payment method
// @Description Get payment method by ID.
// @Tags Payment Methods
// @Produce json
// @Param id path int true "Payment method ID"
// @Success 200 {object} PaymentMethod
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /payment-methods/{id} [get]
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

// Update godoc
// @Summary Update payment method
// @Description Partially update a payment method. Admin only.
// @Tags Payment Methods
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "Payment method ID"
// @Param request body UpdateRequest true "Payment method update data"
// @Success 200 {object} PaymentMethod
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /payment-methods/{id} [patch]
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

// Delete godoc
// @Summary Delete payment method
// @Description Delete a payment method. Admin only.
// @Tags Payment Methods
// @Security BearerAuth
// @Produce json
// @Param id path int true "Payment method ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /payment-methods/{id} [delete]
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
