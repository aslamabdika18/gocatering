package order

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
// @Summary Create order
// @Description Create a new order. The authenticated customer's user ID is taken from the JWT.
// @Tags Orders
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body CreateRequest true "Order data"
// @Success 201 {object} Order
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /orders [post]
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

	userID, _, ok := getAuthUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "invalid user identity",
		})
		return
	}

	order, err := h.usecase.Create(userID, req)

	if errors.Is(err, ErrMenuNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "menu not found",
		})
		return
	}

	if errors.Is(err, ErrInsufficientStock) {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "insufficient stock",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to create order",
		})
		return
	}

	c.JSON(http.StatusCreated, order)
}

// FindAll godoc
// @Summary Get orders
// @Description Customers receive their own orders. Admins receive all orders.
// @Tags Orders
// @Security BearerAuth
// @Produce json
// @Success 200 {array} Order
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /orders [get]
func (h *Handler) FindAll(c *gin.Context) {
	userID, role, ok := getAuthUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "invalid user identity",
		})
		return
	}

	orders, err := h.usecase.FindAll(userID, role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to get orders",
		})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// FindByID godoc
// @Summary Get order
// @Description Get an order by ID. Customers can only access their own orders.
// @Tags Orders
// @Security BearerAuth
// @Produce json
// @Param id path int true "Order ID"
// @Success 200 {object} Order
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /orders/{id} [get]
func (h *Handler) FindByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid order id",
		})
		return
	}

	userID, role, ok := getAuthUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "invalid user identity",
		})
		return
	}

	order, err := h.usecase.FindByID(
		id,
		userID,
		role,
	)

	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "order not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to get order",
		})
		return
	}

	c.JSON(http.StatusOK, order)
}

// UpdateStatus godoc
// @Summary Update order status
// @Description Update an order status. Admin only.
// @Tags Orders
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "Order ID"
// @Param request body UpdateStatusRequest true "Order status"
// @Success 200 {object} Order
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /orders/{id}/status [patch]
func (h *Handler) UpdateStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid order id",
		})
		return
	}

	var req UpdateStatusRequest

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

	order, err := h.usecase.UpdateStatus(
		id,
		req.Status,
	)

	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "order not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to update order status",
		})
		return
	}

	c.JSON(http.StatusOK, order)
}

func getAuthUser(c *gin.Context) (int, string, bool) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		return 0, "", false
	}

	userID, ok := userIDValue.(int)
	if !ok {
		return 0, "", false
	}

	roleValue, exists := c.Get("role")
	if !exists {
		return 0, "", false
	}

	role, ok := roleValue.(string)
	if !ok {
		return 0, "", false
	}

	return userID, role, true
}
