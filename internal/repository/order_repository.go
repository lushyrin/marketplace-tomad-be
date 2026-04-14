package repository

import (
	models "tomad/internal/model"

	"gorm.io/gorm"
)

type OrderRepository interface {
	// Order
	Create(order *models.Order) error
	FindByID(id string) (*models.Order, error)
	ListByUserID(userID string, page, limit int) ([]models.Order, int64, error)
	UpdateStatus(id string, status models.OrderStatus) error

	// SubOrder
	FindSubOrderByID(id string) (*models.SubOrder, error)
	ListSubOrdersByShopID(shopID string, page, limit int) ([]models.SubOrder, int64, error)
	UpdateSubOrderStatus(id string, status models.OrderStatus) error
}

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db}
}

func (r *orderRepository) Create(order *models.Order) error {
	return r.db.Create(order).Error
}

func (r *orderRepository) FindByID(id string) (*models.Order, error) {
	var order models.Order
	err := r.db.
		Preload("SubOrders.Items.Product.Images").
		Preload("SubOrders.Shop").
		Preload("Payment").
		First(&order, "id = ?", id).Error
	return &order, err
}

func (r *orderRepository) ListByUserID(userID string, page, limit int) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	q := r.db.Model(&models.Order{}).Where("user_id = ?", userID)
	q.Count(&total)
	err := q.
		Preload("SubOrders.Shop").
		Preload("Payment").
		Order("created_at DESC").
		Offset((page - 1) * limit).Limit(limit).
		Find(&orders).Error
	return orders, total, err
}

func (r *orderRepository) UpdateStatus(id string, status models.OrderStatus) error {
	return r.db.Model(&models.Order{}).Where("id = ?", id).Update("status", status).Error
}

func (r *orderRepository) FindSubOrderByID(id string) (*models.SubOrder, error) {
	var sub models.SubOrder
	err := r.db.
		Preload("Items.Product").
		Preload("Shop").
		Preload("Order").
		First(&sub, "id = ?", id).Error
	return &sub, err
}

func (r *orderRepository) ListSubOrdersByShopID(shopID string, page, limit int) ([]models.SubOrder, int64, error) {
	var subs []models.SubOrder
	var total int64

	q := r.db.Model(&models.SubOrder{}).Where("shop_id = ?", shopID)
	q.Count(&total)
	err := q.
		Preload("Items.Product").
		Preload("Order").
		Order("created_at DESC").
		Offset((page - 1) * limit).Limit(limit).
		Find(&subs).Error
	return subs, total, err
}

func (r *orderRepository) UpdateSubOrderStatus(id string, status models.OrderStatus) error {
	return r.db.Model(&models.SubOrder{}).Where("id = ?", id).Update("status", status).Error
}
