package order

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
)

type OrderHandler struct {
	service *OrderService
}

func NewOrderHandler(service *OrderService) *OrderHandler {
	return &OrderHandler{service: service}
}

type orderIDParam struct {
	ID string `validate:"required,uuid"`
}

func (h *OrderHandler) Create(c *echo.Context) error {
	var req CreateOrderRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	response, err := h.service.Create(req)
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusCreated, response)
}

func (h *OrderHandler) Get(c *echo.Context) error {
	param := orderIDParam{ID: c.Param("id")}
	if err := c.Validate(&param); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid order id")
	}
	response, err := h.service.Get(param.ID)
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, response)
}

func (h *OrderHandler) List(c *echo.Context) error {
	response, err := h.service.List()
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, response)
}

func (h *OrderHandler) handleError(c *echo.Context, err error) error {
	switch {
	case errors.Is(err, ErrProductNotFound), errors.Is(err, ErrOrderNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, ErrInvalidOrderNumber), errors.Is(err, ErrProductHasNoWorkflows),
		errors.Is(err, ErrWorkflowOutputNotConfigured):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	default:
		c.Logger().Error("order request failed", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}
}
