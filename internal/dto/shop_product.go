package dto

import models "tomad/internal/model"

type CreateShopRequest struct {
	Name        string `json:"name"        validate:"required"`
	Slug        string `json:"slug"        validate:"required"`
	Description string `json:"description"`
	LogoURL     string `json:"logo_url"`
	City        string `json:"city"`
}

type UpdateShopRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	LogoURL     string `json:"logo_url"`
	City        string `json:"city"`
}

type UpdateBankRequest struct {
	BankName    string `json:"bank_name"    validate:"required"`
	BankAccount string `json:"bank_account" validate:"required"`
	BankHolder  string `json:"bank_holder"  validate:"required"`
}

type UpdateShopStatusRequest struct {
	Status models.ShopStatus `json:"status" validate:"required,oneof=approved rejected suspended"`
}

type CreateCategoryRequest struct {
	Name     string  `json:"name"      validate:"required"`
	Slug     string  `json:"slug"      validate:"required"`
	ParentID *string `json:"parent_id"`
}

type UpdateCategoryRequest struct {
	Name     string  `json:"name"`
	Slug     string  `json:"slug"`
	ParentID *string `json:"parent_id"`
}

type CreateProductRequest struct {
	CategoryID  string  `json:"category_id"  validate:"required"`
	Name        string  `json:"name"         validate:"required"`
	Slug        string  `json:"slug"         validate:"required"`
	Description string  `json:"description"`
	Price       int64   `json:"price"        validate:"required,min=1"`
	Stock       int     `json:"stock"        validate:"min=0"`
	Weight      float64 `json:"weight"`
}

type UpdateProductRequest struct {
	CategoryID  string  `json:"category_id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       int64   `json:"price"   validate:"omitempty,min=1"`
	Stock       int     `json:"stock"   validate:"omitempty,min=0"`
	Weight      float64 `json:"weight"`
	IsActive    *bool   `json:"is_active"`
}

type AddProductImageRequest struct {
	URL       string `json:"url"        validate:"required"`
	IsPrimary bool   `json:"is_primary"`
	SortOrder int    `json:"sort_order"`
}

type ProductListQuery struct {
	CategoryID string `query:"category_id"`
	ShopID     string `query:"shop_id"`
	Search     string `query:"search"`
	MinPrice   int64  `query:"min_price"`
	MaxPrice   int64  `query:"max_price"`
	Page       int    `query:"page"`
	Limit      int    `query:"limit"`
}
