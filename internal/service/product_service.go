package service

import (
	"errors"
	"tomad/internal/dto"
	models "tomad/internal/model"
	"tomad/internal/repository"
)

type ProductService interface {
	Create(userID string, req dto.CreateProductRequest) (*models.Product, error)
	GetByID(id string) (*models.Product, error)
	GetBySlug(slug string) (*models.Product, error)
	List(filter repository.ProductFilter, page, limit int) ([]models.Product, int64, error)
	Update(userID, productID string, req dto.UpdateProductRequest) (*models.Product, error)
	Delete(userID, productID string) error
	AddImage(userID, productID string, req dto.AddProductImageRequest) (*models.ProductImage, error)
	DeleteImage(userID, productID, imageID string) error
	SetPrimaryImage(userID, productID, imageID string) error
}

type productService struct {
	productRepo repository.ProductRepository
	shopRepo    repository.ShopRepository
}

func NewProductService(productRepo repository.ProductRepository, shopRepo repository.ShopRepository) ProductService {
	return &productService{productRepo, shopRepo}
}

func (s *productService) getSellerShop(userID string) (*models.Shop, error) {
	shop, err := s.shopRepo.FindByUserID(userID)
	if err != nil {
		return nil, errors.New("shop not found")
	}
	if shop.Status != models.ShopStatusApproved {
		return nil, errors.New("shop is not approved")
	}
	return shop, nil
}

func (s *productService) Create(userID string, req dto.CreateProductRequest) (*models.Product, error) {
	shop, err := s.getSellerShop(userID)
	if err != nil {
		return nil, err
	}

	if existing, err := s.productRepo.FindBySlug(req.Slug); err == nil && existing != nil {
		return nil, errors.New("slug already taken")
	}

	product := &models.Product{
		ShopID:      shop.ID,
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Weight:      req.Weight,
		IsActive:    true,
	}

	if err := s.productRepo.Create(product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *productService) GetByID(id string) (*models.Product, error) {
	return s.productRepo.FindByID(id)
}

func (s *productService) GetBySlug(slug string) (*models.Product, error) {
	return s.productRepo.FindBySlug(slug)
}

func (s *productService) List(filter repository.ProductFilter, page, limit int) ([]models.Product, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	return s.productRepo.List(filter, page, limit)
}

func (s *productService) Update(userID, productID string, req dto.UpdateProductRequest) (*models.Product, error) {
	shop, err := s.getSellerShop(userID)
	if err != nil {
		return nil, err
	}

	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		return nil, err
	}
	if product.ShopID != shop.ID {
		return nil, errors.New("product does not belong to your shop")
	}

	if req.CategoryID != "" {
		product.CategoryID = req.CategoryID
	}
	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.Price > 0 {
		product.Price = req.Price
	}
	if req.Stock >= 0 {
		product.Stock = req.Stock
	}
	if req.Weight > 0 {
		product.Weight = req.Weight
	}
	if req.IsActive != nil {
		product.IsActive = *req.IsActive
	}

	if err := s.productRepo.Update(product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *productService) Delete(userID, productID string) error {
	shop, err := s.getSellerShop(userID)
	if err != nil {
		return err
	}

	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		return err
	}
	if product.ShopID != shop.ID {
		return errors.New("product does not belong to your shop")
	}

	return s.productRepo.Delete(productID)
}

func (s *productService) AddImage(userID, productID string, req dto.AddProductImageRequest) (*models.ProductImage, error) {
	shop, err := s.getSellerShop(userID)
	if err != nil {
		return nil, err
	}

	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		return nil, err
	}
	if product.ShopID != shop.ID {
		return nil, errors.New("product does not belong to your shop")
	}

	img := &models.ProductImage{
		ProductID: productID,
		URL:       req.URL,
		IsPrimary: req.IsPrimary,
		SortOrder: req.SortOrder,
	}

	if err := s.productRepo.AddImage(img); err != nil {
		return nil, err
	}

	if req.IsPrimary {
		if err := s.productRepo.SetPrimaryImage(productID, img.ID); err != nil {
			return nil, errors.New("failed to set primary image")
		}
	}

	return img, nil
}

// DeleteImage verifies ownership before deleting.
func (s *productService) DeleteImage(userID, productID, imageID string) error {
	shop, err := s.getSellerShop(userID)
	if err != nil {
		return err
	}

	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		return err
	}
	if product.ShopID != shop.ID {
		return errors.New("product does not belong to your shop")
	}

	return s.productRepo.DeleteImage(imageID)
}

func (s *productService) SetPrimaryImage(userID, productID, imageID string) error {
	shop, err := s.getSellerShop(userID)
	if err != nil {
		return err
	}

	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		return err
	}
	if product.ShopID != shop.ID {
		return errors.New("product does not belong to your shop")
	}

	return s.productRepo.SetPrimaryImage(productID, imageID)
}
