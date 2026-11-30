package products

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
)

type ProductHandler struct {
	service *ProductService
}

func NewProductHandler(service *ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

type productIDParam struct {
	ID string `validate:"required,uuid"`
}

func (h *ProductHandler) Create(c *echo.Context) error {
	var req CreateProductRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	res, err := h.service.Create(req)
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusCreated, res)
}

func (h *ProductHandler) List(c *echo.Context) error {
	res, err := h.service.List()
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, res)
}

func (h *ProductHandler) Get(c *echo.Context) error {
	id, err := productID(c)
	if err != nil {
		return err
	}

	res, err := h.service.Get(id)
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, res)
}

func (h *ProductHandler) Update(c *echo.Context) error {
	id, err := productID(c)
	if err != nil {
		return err
	}

	var req UpdateProductRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	res, err := h.service.Update(id, req)
	if err != nil {
		return h.handleError(c, err)
	}
	return c.JSON(http.StatusOK, res)
}

func (h *ProductHandler) Delete(c *echo.Context) error {
	id, err := productID(c)
	if err != nil {
		return err
	}

	if err := h.service.Delete(id); err != nil {
		return h.handleError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func productID(c *echo.Context) (string, error) {
	param := productIDParam{ID: c.Param("id")}
	if err := c.Validate(&param); err != nil {
		return "", echo.NewHTTPError(http.StatusBadRequest, "invalid product id")
	}
	return param.ID, nil
}

func (h *ProductHandler) handleError(c *echo.Context, err error) error {
	switch {
	case errors.Is(err, ErrProductNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, ErrProductHasOrders), errors.Is(err, ErrProductWorkflowsInUse):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, ErrDuplicateMaterialKey),
		errors.Is(err, ErrDuplicateWorkflowMaterialKey),
		errors.Is(err, ErrUnknownMaterialKey),
		errors.Is(err, ErrIncompleteNestedPayload),
		errors.Is(err, ErrEmptyUpdate),
		errors.Is(err, ErrInvalidWorkflowOutput):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	default:
		c.Logger().Error("product request failed", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}
}
