package repository

import (
	models "tomad/internal/model"

	"gorm.io/gorm"
)

// ── Payment ───────────────────────────────────────────────────────────────────

type PaymentRepository interface {
	Create(payment *models.Payment) error
	FindByOrderID(orderID string) (*models.Payment, error)
	FindByMidtransOrderID(midtransOrderID string) (*models.Payment, error)
	UpdateStatus(id string, status models.PaymentStatus) error
	Update(payment *models.Payment) error
}

type paymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{db}
}

func (r *paymentRepository) Create(payment *models.Payment) error {
	return r.db.Create(payment).Error
}

func (r *paymentRepository) FindByOrderID(orderID string) (*models.Payment, error) {
	var p models.Payment
	err := r.db.First(&p, "order_id = ?", orderID).Error
	return &p, err
}

func (r *paymentRepository) FindByMidtransOrderID(midtransOrderID string) (*models.Payment, error) {
	var p models.Payment
	err := r.db.First(&p, "midtrans_order_id = ?", midtransOrderID).Error
	return &p, err
}

func (r *paymentRepository) UpdateStatus(id string, status models.PaymentStatus) error {
	return r.db.Model(&models.Payment{}).Where("id = ?", id).Update("status", status).Error
}

func (r *paymentRepository) Update(payment *models.Payment) error {
	return r.db.Save(payment).Error
}

// ── Payout ────────────────────────────────────────────────────────────────────

type PayoutRepository interface {
	Create(payout *models.Payout) error
	FindByID(id string) (*models.Payout, error)
	ListByShopID(shopID string, page, limit int) ([]models.Payout, int64, error)
	ListAll(status models.PayoutStatus, page, limit int) ([]models.Payout, int64, error)
	Update(payout *models.Payout) error
}

type payoutRepository struct {
	db *gorm.DB
}

func NewPayoutRepository(db *gorm.DB) PayoutRepository {
	return &payoutRepository{db}
}

func (r *payoutRepository) Create(payout *models.Payout) error {
	return r.db.Create(payout).Error
}

func (r *payoutRepository) FindByID(id string) (*models.Payout, error) {
	var p models.Payout
	err := r.db.Preload("Shop").Preload("SubOrder").First(&p, "id = ?", id).Error
	return &p, err
}

func (r *payoutRepository) ListByShopID(shopID string, page, limit int) ([]models.Payout, int64, error) {
	var payouts []models.Payout
	var total int64

	q := r.db.Model(&models.Payout{}).Where("shop_id = ?", shopID)
	q.Count(&total)
	err := q.Order("created_at DESC").
		Offset((page - 1) * limit).Limit(limit).
		Find(&payouts).Error
	return payouts, total, err
}

func (r *payoutRepository) ListAll(status models.PayoutStatus, page, limit int) ([]models.Payout, int64, error) {
	var payouts []models.Payout
	var total int64

	q := r.db.Model(&models.Payout{}).Preload("Shop")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Count(&total)
	err := q.Order("created_at DESC").
		Offset((page - 1) * limit).Limit(limit).
		Find(&payouts).Error
	return payouts, total, err
}

func (r *payoutRepository) Update(payout *models.Payout) error {
	return r.db.Save(payout).Error
}
