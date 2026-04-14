package handler

import (
	"net/http"
	"strconv"
	"tomad/internal/dto"
	models "tomad/internal/model"
	"tomad/internal/service"

	"github.com/labstack/echo/v4"
)

type ShopHandler struct {
	shopSvc service.ShopService
}

func NewShopHandler(shopSvc service.ShopService) *ShopHandler {
	return &ShopHandler{shopSvc}
}

func (h *ShopHandler) CreateShop(c echo.Context) error {
	userID := c.Get("user_id").(string)

	var req dto.CreateShopRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	shop, err := h.shopSvc.CreateShop(userID, req)
	if err != nil {
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	}
	return c.JSON(http.StatusCreated, shop)
}

func (h *ShopHandler) GetShopBySlug(c echo.Context) error {
	slug := c.Param("slug")
	shop, err := h.shopSvc.GetShopBySlug(slug)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "shop not found")
	}
	return c.JSON(http.StatusOK, shop)
}

func (h *ShopHandler) GetMyShop(c echo.Context) error {
	userID := c.Get("user_id").(string)
	shop, err := h.shopSvc.GetMyShop(userID)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "shop not found")
	}
	return c.JSON(http.StatusOK, shop)
}

func (h *ShopHandler) UpdateShop(c echo.Context) error {
	userID := c.Get("user_id").(string)

	var req dto.UpdateShopRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	shop, err := h.shopSvc.UpdateShop(userID, req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, shop)
}

func (h *ShopHandler) UpdateBankInfo(c echo.Context) error {
	userID := c.Get("user_id").(string)

	var req dto.UpdateBankRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	shop, err := h.shopSvc.UpdateBankInfo(userID, req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, shop)
}

// Admin

func (h *ShopHandler) ListShops(c echo.Context) error {
	status := models.ShopStatus(c.QueryParam("status"))
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}

	shops, total, err := h.shopSvc.ListShops(status, page, limit)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":  shops,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *ShopHandler) UpdateShopStatus(c echo.Context) error {
	shopID := c.Param("id")

	var req dto.UpdateShopStatusRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	shop, err := h.shopSvc.UpdateShopStatus(shopID, req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, shop)
}
