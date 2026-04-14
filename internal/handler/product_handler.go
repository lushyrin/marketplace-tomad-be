package handler

import (
	"net/http"
	"strconv"
	"tomad/internal/dto"
	"tomad/internal/repository"
	"tomad/internal/service"

	"github.com/labstack/echo/v4"
)

type ProductHandler struct {
	productSvc service.ProductService
}

func NewProductHandler(productSvc service.ProductService) *ProductHandler {
	return &ProductHandler{productSvc}
}

func (h *ProductHandler) ListProducts(c echo.Context) error {
	var q dto.ProductListQuery
	if err := c.Bind(&q); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid query params")
	}

	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Limit <= 0 {
		q.Limit = 20
	}

	filter := repository.ProductFilter{
		ShopID:     q.ShopID,
		CategoryID: q.CategoryID,
		Search:     q.Search,
		MinPrice:   q.MinPrice,
		MaxPrice:   q.MaxPrice,
	}

	products, total, err := h.productSvc.List(filter, q.Page, q.Limit)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":  products,
		"total": total,
		"page":  q.Page,
		"limit": q.Limit,
	})
}

func (h *ProductHandler) GetProduct(c echo.Context) error {
	id := c.Param("id")
	product, err := h.productSvc.GetByID(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "product not found")
	}
	return c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) CreateProduct(c echo.Context) error {
	userID := c.Get("user_id").(string)

	var req dto.CreateProductRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	product, err := h.productSvc.Create(userID, req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusCreated, product)
}

func (h *ProductHandler) UpdateProduct(c echo.Context) error {
	userID := c.Get("user_id").(string)
	productID := c.Param("id")

	var req dto.UpdateProductRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	product, err := h.productSvc.Update(userID, productID, req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) DeleteProduct(c echo.Context) error {
	userID := c.Get("user_id").(string)
	productID := c.Param("id")

	if err := h.productSvc.Delete(userID, productID); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "product deleted"})
}

func (h *ProductHandler) AddProductImage(c echo.Context) error {
	userID := c.Get("user_id").(string)
	productID := c.Param("id")

	var req dto.AddProductImageRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	img, err := h.productSvc.AddImage(userID, productID, req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusCreated, img)
}

func (h *ProductHandler) DeleteProductImage(c echo.Context) error {
	userID := c.Get("user_id").(string)
	productID := c.Param("id")
	imageID := c.Param("imageId")

	if err := h.productSvc.DeleteImage(userID, productID, imageID); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "image deleted"})
}

func (h *ProductHandler) SetPrimaryImage(c echo.Context) error {
	userID := c.Get("user_id").(string)
	productID := c.Param("id")
	imageID := c.Param("imageId")

	if err := h.productSvc.SetPrimaryImage(userID, productID, imageID); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "primary image updated"})
}

// pagination helper used across handlers
func parsePage(c echo.Context) (page, limit int) {
	page, _ = strconv.Atoi(c.QueryParam("page"))
	limit, _ = strconv.Atoi(c.QueryParam("limit"))
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	return
}
