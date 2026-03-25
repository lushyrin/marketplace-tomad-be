package repository

import (
	models "tomad/internal/model"

	"gorm.io/gorm"
)

type ShopRepository interface {
	Create(shop *models.Shop) error
	FindByID(id string) (*models.Shop, error)
	FindByUserID(userID string) (*models.Shop, error)
	FindBySlug(slug string) (*models.Shop, error)
	List(status models.ShopStatus, page, limit int) ([]models.Shop, int64, error)
	Update(shop *models.Shop) error
	UpdateStatus(id string, status models.ShopStatus) error
	IncrementTotalSales(id string, delta int) error
}

type shopRepository struct {
	db *gorm.DB
}

func NewShopRepository(db *gorm.DB) ShopRepository {
	return &shopRepository{db}
}

func (r *shopRepository) Create(shop *models.Shop) error {
	return r.db.Create(shop).Error
}

func (r *shopRepository) FindByID(id string) (*models.Shop, error) {
	var shop models.Shop
	err := r.db.Preload("User").First(&shop, "id = ?", id).Error
	return &shop, err
}

func (r *shopRepository) FindByUserID(userID string) (*models.Shop, error) {
	var shop models.Shop
	err := r.db.First(&shop, "user_id = ?", userID).Error
	return &shop, err
}

func (r *shopRepository) FindBySlug(slug string) (*models.Shop, error) {
	var shop models.Shop
	err := r.db.First(&shop, "slug = ?", slug).Error
	return &shop, err
}

func (r *shopRepository) List(status models.ShopStatus, page, limit int) ([]models.Shop, int64, error) {
	var shops []models.Shop
	var total int64
	q := r.db.Model(&models.Shop{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Count(&total)
	err := q.Offset((page - 1) * limit).Limit(limit).Find(&shops).Error
	return shops, total, err
}

func (r *shopRepository) Update(shop *models.Shop) error {
	return r.db.Save(shop).Error
}

func (r *shopRepository) UpdateStatus(id string, status models.ShopStatus) error {
	return r.db.Model(&models.Shop{}).Where("id = ?", id).Update("status", status).Error
}

func (r *shopRepository) IncrementTotalSales(id string, delta int) error {
	return r.db.Model(&models.Shop{}).Where("id = ?", id).
		UpdateColumn("total_sales", gorm.Expr("total_sales + ?", delta)).Error
}
