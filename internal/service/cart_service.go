package service

import (
	"errors"
	"tomad/internal/dto"
	models "tomad/internal/model"
	"tomad/internal/repository"

	"gorm.io/gorm"
)

type CartService interface {
	GetCart(userID string) (*models.Cart, error)
	AddItem(userID string, req dto.AddToCartRequest) (*models.Cart, error)
	UpdateItem(userID, itemID string, req dto.UpdateCartItemRequest) (*models.Cart, error)
	RemoveItem(userID, itemID string) (*models.Cart, error)
	ClearCart(userID string) error
}

type cartService struct {
	cartRepo    repository.CartRepository
	productRepo repository.ProductRepository
}

func NewCartService(cartRepo repository.CartRepository, productRepo repository.ProductRepository) CartService {
	return &cartService{cartRepo, productRepo}
}

func (s *cartService) GetCart(userID string) (*models.Cart, error) {
	return s.cartRepo.FindOrCreateByUserID(userID)
}

func (s *cartService) AddItem(userID string, req dto.AddToCartRequest) (*models.Cart, error) {
	// Validate product exists and is active
	product, err := s.productRepo.FindByID(req.ProductID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}
	if !product.IsActive {
		return nil, errors.New("product is not available")
	}
	if product.Stock < req.Quantity {
		return nil, errors.New("insufficient stock")
	}

	cart, err := s.cartRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return nil, err
	}

	// If item already in cart, increment quantity
	existing, err := s.cartRepo.FindItemByCartAndProduct(cart.ID, req.ProductID)
	if err == nil && existing != nil {
		newQty := existing.Quantity + req.Quantity
		if product.Stock < newQty {
			return nil, errors.New("insufficient stock")
		}
		existing.Quantity = newQty
		if err := s.cartRepo.UpdateItem(existing); err != nil {
			return nil, err
		}
		return s.cartRepo.FindByUserID(userID)
	}

	// New cart item
	item := &models.CartItem{
		CartID:    cart.ID,
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
	}
	if err := s.cartRepo.AddItem(item); err != nil {
		return nil, err
	}

	return s.cartRepo.FindByUserID(userID)
}

func (s *cartService) UpdateItem(userID, itemID string, req dto.UpdateCartItemRequest) (*models.Cart, error) {
	cart, err := s.cartRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return nil, err
	}

	item, err := s.cartRepo.FindItemByID(itemID)
	if err != nil {
		return nil, errors.New("cart item not found")
	}
	if item.CartID != cart.ID {
		return nil, errors.New("item does not belong to your cart")
	}

	// Validate stock
	product, err := s.productRepo.FindByID(item.ProductID)
	if err != nil {
		return nil, err
	}
	if product.Stock < req.Quantity {
		return nil, errors.New("insufficient stock")
	}

	item.Quantity = req.Quantity
	if err := s.cartRepo.UpdateItem(item); err != nil {
		return nil, err
	}

	return s.cartRepo.FindByUserID(userID)
}

func (s *cartService) RemoveItem(userID, itemID string) (*models.Cart, error) {
	cart, err := s.cartRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return nil, err
	}

	item, err := s.cartRepo.FindItemByID(itemID)
	if err != nil {
		return nil, errors.New("cart item not found")
	}
	if item.CartID != cart.ID {
		return nil, errors.New("item does not belong to your cart")
	}

	if err := s.cartRepo.DeleteItem(itemID); err != nil {
		return nil, err
	}

	return s.cartRepo.FindByUserID(userID)
}

func (s *cartService) ClearCart(userID string) error {
	cart, err := s.cartRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return err
	}
	return s.cartRepo.ClearItems(cart.ID)
}
