package repository

import (
	models "tomad/internal/model"

	"gorm.io/gorm"
)

// ── Category ──────────────────────────────────────────────────────────────────

type CategoryRepository interface {
	Create(cat *models.Category) error
	FindByID(id string) (*models.Category, error)
	FindBySlug(slug string) (*models.Category, error)
	ListRoots() ([]models.Category, error) // top-level categories with children
	Update(cat *models.Category) error
	Delete(id string) error
}

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db}
}

func (r *categoryRepository) Create(cat *models.Category) error {
	return r.db.Create(cat).Error
}

func (r *categoryRepository) FindByID(id string) (*models.Category, error) {
	var cat models.Category
	err := r.db.Preload("Children").First(&cat, "id = ?", id).Error
	return &cat, err
}

func (r *categoryRepository) FindBySlug(slug string) (*models.Category, error) {
	var cat models.Category
	err := r.db.Preload("Children").First(&cat, "slug = ?", slug).Error
	return &cat, err
}

func (r *categoryRepository) ListRoots() ([]models.Category, error) {
	var cats []models.Category
	err := r.db.Preload("Children").Where("parent_id IS NULL").Find(&cats).Error
	return cats, err
}

func (r *categoryRepository) Update(cat *models.Category) error {
	return r.db.Save(cat).Error
}

func (r *categoryRepository) Delete(id string) error {
	return r.db.Delete(&models.Category{}, "id = ?", id).Error
}

// ── Product ───────────────────────────────────────────────────────────────────

type ProductFilter struct {
	ShopID     string
	CategoryID string
	Search     string
	MinPrice   int64
	MaxPrice   int64
	IsActive   *bool
}

type ProductRepository interface {
	Create(product *models.Product) error
	FindByID(id string) (*models.Product, error)
	FindBySlug(slug string) (*models.Product, error)
	List(filter ProductFilter, page, limit int) ([]models.Product, int64, error)
	Update(product *models.Product) error
	Delete(id string) error
	DecrementStock(id string, qty int) error
	// Images
	AddImage(img *models.ProductImage) error
	DeleteImage(id string) error
	SetPrimaryImage(productID, imageID string) error
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db}
}

func (r *productRepository) Create(product *models.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepository) FindByID(id string) (*models.Product, error) {
	var p models.Product
	err := r.db.Preload("Images").Preload("Shop").Preload("Category").
		First(&p, "id = ?", id).Error
	return &p, err
}

func (r *productRepository) FindBySlug(slug string) (*models.Product, error) {
	var p models.Product
	err := r.db.Preload("Images").Preload("Shop").Preload("Category").
		First(&p, "slug = ?", slug).Error
	return &p, err
}

func (r *productRepository) List(filter ProductFilter, page, limit int) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	q := r.db.Model(&models.Product{}).Preload("Images")
	if filter.ShopID != "" {
		q = q.Where("shop_id = ?", filter.ShopID)
	}
	if filter.CategoryID != "" {
		q = q.Where("category_id = ?", filter.CategoryID)
	}
	if filter.Search != "" {
		q = q.Where("name ILIKE ?", "%"+filter.Search+"%")
	}
	if filter.MinPrice > 0 {
		q = q.Where("price >= ?", filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		q = q.Where("price <= ?", filter.MaxPrice)
	}
	if filter.IsActive != nil {
		q = q.Where("is_active = ?", *filter.IsActive)
	}

	q.Count(&total)
	err := q.Offset((page - 1) * limit).Limit(limit).Find(&products).Error
	return products, total, err
}

func (r *productRepository) Update(product *models.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepository) Delete(id string) error {
	return r.db.Delete(&models.Product{}, "id = ?", id).Error
}

func (r *productRepository) DecrementStock(id string, qty int) error {
	return r.db.Model(&models.Product{}).Where("id = ?", id).
		UpdateColumn("stock", gorm.Expr("stock - ?", qty)).Error
}

func (r *productRepository) AddImage(img *models.ProductImage) error {
	return r.db.Create(img).Error
}

func (r *productRepository) DeleteImage(id string) error {
	return r.db.Delete(&models.ProductImage{}, "id = ?", id).Error
}

func (r *productRepository) SetPrimaryImage(productID, imageID string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.ProductImage{}).
			Where("product_id = ?", productID).
			Update("is_primary", false).Error; err != nil {
			return err
		}
		return tx.Model(&models.ProductImage{}).
			Where("id = ? AND product_id = ?", imageID, productID).
			Update("is_primary", true).Error
	})
}
