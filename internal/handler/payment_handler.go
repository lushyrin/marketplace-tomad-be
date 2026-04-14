package handler

import (
	"net/http"
	"tomad/internal/dto"
	models "tomad/internal/model"
	"tomad/internal/service"

	"github.com/labstack/echo/v4"
)

type PaymentHandler struct {
	paymentSvc service.PaymentService
}

func NewPaymentHandler(paymentSvc service.PaymentService) *PaymentHandler {
	return &PaymentHandler{paymentSvc}
}

func (h *PaymentHandler) CreateSnapToken(c echo.Context) error {
	userID := c.Get("user_id").(string)

	var req dto.CreateSnapRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	snap, err := h.paymentSvc.CreateSnapToken(userID, req.OrderID)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, snap)
}

// HandleWebhook receives Midtrans payment notifications.
// No JWT auth — authenticity is verified via SHA512 signature inside the service.
func (h *PaymentHandler) HandleWebhook(c echo.Context) error {
	var payload dto.MidtransWebhookPayload
	if err := c.Bind(&payload); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid payload")
	}

	if err := h.paymentSvc.HandleWebhook(payload); err != nil {
		// Return 200 even on signature failure to avoid Midtrans retrying indefinitely,
		// but log the error. In production, add proper logging here.
		return c.JSON(http.StatusOK, map[string]string{"message": "ignored"})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "ok"})
}

// Admin payout handlers

func (h *PaymentHandler) ListPayouts(c echo.Context) error {
	status := models.PayoutStatus(c.QueryParam("status"))
	page, limit := parsePage(c)

	payouts, total, err := h.paymentSvc.ListPayouts(status, page, limit)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":  payouts,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *PaymentHandler) UpdatePayout(c echo.Context) error {
	payoutID := c.Param("id")

	var req dto.UpdatePayoutRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	payout, err := h.paymentSvc.UpdatePayout(payoutID, req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, payout)
}
