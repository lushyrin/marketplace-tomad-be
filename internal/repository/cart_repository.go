package repository

import (
	models "tomad/internal/model"

	"gorm.io/gorm"
)

type CartRepository interface {
	// Cart
	FindByUserID(userID string) (*models.Cart, error)
	FindOrCreateByUserID(userID string) (*models.Cart, error)
	ClearItems(cartID string) error

	// Cart items
	FindItemByID(itemID string) (*models.CartItem, error)
	FindItemByCartAndProduct(cartID, productID string) (*models.CartItem, error)
	AddItem(item *models.CartItem) error
	UpdateItem(item *models.CartItem) error
	DeleteItem(itemID string) error
}

type cartRepository struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) CartRepository {
	return &cartRepository{db}
}

func (r *cartRepository) FindByUserID(userID string) (*models.Cart, error) {
	var cart models.Cart
	err := r.db.
		Preload("Items.Product.Images").
		Preload("Items.Product.Shop").
		First(&cart, "user_id = ?", userID).Error
	return &cart, err
}

func (r *cartRepository) FindOrCreateByUserID(userID string) (*models.Cart, error) {
	var cart models.Cart
	err := r.db.
		Preload("Items.Product.Images").
		Preload("Items.Product.Shop").
		FirstOrCreate(&cart, models.Cart{UserID: userID}).Error
	return &cart, err
}

func (r *cartRepository) ClearItems(cartID string) error {
	return r.db.Where("cart_id = ?", cartID).Delete(&models.CartItem{}).Error
}

func (r *cartRepository) FindItemByID(itemID string) (*models.CartItem, error) {
	var item models.CartItem
	err := r.db.Preload("Product").First(&item, "id = ?", itemID).Error
	return &item, err
}

func (r *cartRepository) FindItemByCartAndProduct(cartID, productID string) (*models.CartItem, error) {
	var item models.CartItem
	err := r.db.First(&item, "cart_id = ? AND product_id = ?", cartID, productID).Error
	return &item, err
}

func (r *cartRepository) AddItem(item *models.CartItem) error {
	return r.db.Create(item).Error
}

func (r *cartRepository) UpdateItem(item *models.CartItem) error {
	return r.db.Save(item).Error
}

func (r *cartRepository) DeleteItem(itemID string) error {
	return r.db.Delete(&models.CartItem{}, "id = ?", itemID).Error
}
