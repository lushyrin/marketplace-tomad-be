package service

import (
	"errors"
	"tomad/internal/dto"
	models "tomad/internal/model"
	"tomad/internal/repository"
)

type ShopService interface {
	CreateShop(userID string, req dto.CreateShopRequest) (*models.Shop, error)
	GetShopByID(id string) (*models.Shop, error)
	GetShopBySlug(slug string) (*models.Shop, error)
	GetMyShop(userID string) (*models.Shop, error)
	UpdateShop(userID string, req dto.UpdateShopRequest) (*models.Shop, error)
	UpdateBankInfo(userID string, req dto.UpdateBankRequest) (*models.Shop, error)
	ListShops(status models.ShopStatus, page, limit int) ([]models.Shop, int64, error)
	UpdateShopStatus(shopID string, req dto.UpdateShopStatusRequest) (*models.Shop, error)
}

type shopService struct {
	shopRepo repository.ShopRepository
	userRepo repository.UserRepository
}

func NewShopService(shopRepo repository.ShopRepository, userRepo repository.UserRepository) ShopService {
	return &shopService{shopRepo, userRepo}
}

func (s *shopService) CreateShop(userID string, req dto.CreateShopRequest) (*models.Shop, error) {
	if existing, err := s.shopRepo.FindByUserID(userID); err == nil && existing != nil {
		return nil, errors.New("user already has a shop")
	}
	if existing, err := s.shopRepo.FindBySlug(req.Slug); err == nil && existing != nil {
		return nil, errors.New("slug already taken")
	}

	shop := &models.Shop{
		UserID:      userID,
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		LogoURL:     req.LogoURL,
		City:        req.City,
		Status:      models.ShopStatusPending,
	}
	if err := s.shopRepo.Create(shop); err != nil {
		return nil, err
	}

	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	user.IsSeller = true
	if err := s.userRepo.Update(user); err != nil {
		return nil, errors.New("failed to update user seller status")
	}

	return shop, nil
}

func (s *shopService) GetShopByID(id string) (*models.Shop, error) {
	return s.shopRepo.FindByID(id)
}

func (s *shopService) GetShopBySlug(slug string) (*models.Shop, error) {
	return s.shopRepo.FindBySlug(slug)
}

func (s *shopService) GetMyShop(userID string) (*models.Shop, error) {
	return s.shopRepo.FindByUserID(userID)
}

func (s *shopService) UpdateShop(userID string, req dto.UpdateShopRequest) (*models.Shop, error) {
	shop, err := s.shopRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		shop.Name = req.Name
	}
	if req.Description != "" {
		shop.Description = req.Description
	}
	if req.LogoURL != "" {
		shop.LogoURL = req.LogoURL
	}
	if req.City != "" {
		shop.City = req.City
	}

	if err := s.shopRepo.Update(shop); err != nil {
		return nil, err
	}
	return shop, nil
}

func (s *shopService) UpdateBankInfo(userID string, req dto.UpdateBankRequest) (*models.Shop, error) {
	shop, err := s.shopRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	shop.BankName = req.BankName
	shop.BankAccount = req.BankAccount
	shop.BankHolder = req.BankHolder

	if err := s.shopRepo.Update(shop); err != nil {
		return nil, err
	}
	return shop, nil
}

func (s *shopService) ListShops(status models.ShopStatus, page, limit int) ([]models.Shop, int64, error) {
	return s.shopRepo.List(status, page, limit)
}

func (s *shopService) UpdateShopStatus(shopID string, req dto.UpdateShopStatusRequest) (*models.Shop, error) {
	if err := s.shopRepo.UpdateStatus(shopID, req.Status); err != nil {
		return nil, err
	}
	return s.shopRepo.FindByID(shopID)
}
