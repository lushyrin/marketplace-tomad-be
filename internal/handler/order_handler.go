package handler

import (
	"net/http"
	"tomad/internal/dto"
	"tomad/internal/service"

	"github.com/labstack/echo/v4"
)

type OrderHandler struct {
	orderSvc service.OrderService
}

func NewOrderHandler(orderSvc service.OrderService) *OrderHandler {
	return &OrderHandler{orderSvc}
}

func (h *OrderHandler) Checkout(c echo.Context) error {
	userID := c.Get("user_id").(string)

	var req dto.CheckoutRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	order, err := h.orderSvc.Checkout(userID, req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusCreated, order)
}

func (h *OrderHandler) ListOrders(c echo.Context) error {
	userID := c.Get("user_id").(string)
	page, limit := parsePage(c)

	orders, total, err := h.orderSvc.ListOrders(userID, page, limit)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":  orders,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *OrderHandler) GetOrder(c echo.Context) error {
	userID := c.Get("user_id").(string)
	orderID := c.Param("id")

	order, err := h.orderSvc.GetOrder(userID, orderID)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "order not found")
	}
	return c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) ListSellerSubOrders(c echo.Context) error {
	userID := c.Get("user_id").(string)
	page, limit := parsePage(c)

	subs, total, err := h.orderSvc.ListSellerSubOrders(userID, page, limit)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":  subs,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *OrderHandler) UpdateSubOrderStatus(c echo.Context) error {
	userID := c.Get("user_id").(string)
	subOrderID := c.Param("id")

	var req dto.UpdateSubOrderStatusRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	sub, err := h.orderSvc.UpdateSubOrderStatus(userID, subOrderID, req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, sub)
}
