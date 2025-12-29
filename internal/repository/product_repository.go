package repository

import (
	"rakamin/internal/entity"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ProductRepository defines database operations related to Produk entity.
type ProductRepository interface {
	Create(product *entity.Produk) error
	CreateFotoProduk(fotoProduk *entity.FotoProduk) error
	FindByID(id, tokoID uint) (*entity.Produk, error)
	FindByIDPublic(id uint) (*entity.Produk, error)
	FindByIDForUpdate(tx *gorm.DB, id uint) (*entity.Produk, error)
	FindAll(page, limit int, categoryID uint) ([]entity.Produk, int64, error)
	Update(product *entity.Produk) error
	UpdateStok(tx *gorm.DB, product *entity.Produk, newStok int) error
	Delete(id, tokoID uint) error
}

// productRepositoryImpl is the concrete implementation of ProductRepository.
type productRepositoryImpl struct {
	db *gorm.DB
}

// NewProductRepository creates a new instance of ProductRepository.
func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepositoryImpl{db: db}
}

// Create inserts a new product record.
func (r *productRepositoryImpl) Create(product *entity.Produk) error {
	return r.db.Create(product).Error
}

// CreateFotoProduk inserts a new product photo record.
func (r *productRepositoryImpl) CreateFotoProduk(fotoProduk *entity.FotoProduk) error {
	return r.db.Create(fotoProduk).Error
}

// FindByID retrieves a product by ID and TokoID with its related photos.
func (r *productRepositoryImpl) FindByID(id, tokoID uint) (*entity.Produk, error) {
	var product entity.Produk
	err := r.db.
		Preload("FotoProduk").
		Where("id = ? AND toko_id = ?", id, tokoID).
		First(&product).Error

	return &product, err
}

// FindByIDPublic retrieves a product by ID without ownership validation.
func (r *productRepositoryImpl) FindByIDPublic(id uint) (*entity.Produk, error) {
	var product entity.Produk
	err := r.db.Preload("FotoProduk").First(&product, id).Error
	return &product, err
}

// FindByIDForUpdate retrieves a product by ID with UPDATE lock.
func (r *productRepositoryImpl) FindByIDForUpdate(tx *gorm.DB, id uint) (*entity.Produk, error) {
	var product entity.Produk
	err := tx.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&product, id).Error

	return &product, err
}

// FindAll retrieves all products with optional category filter and pagination.
func (r *productRepositoryImpl) FindAll(page, limit int, categoryID uint) ([]entity.Produk, int64, error) {
	var products []entity.Produk
	var total int64

	query := r.db.Model(&entity.Produk{})

	if categoryID > 0 {
		query = query.Where("category_id = ?", categoryID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.
		Offset(offset).
		Limit(limit).
		Preload("FotoProduk").
		Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// Update updates an existing product record.
func (r *productRepositoryImpl) Update(product *entity.Produk) error {
	return r.db.Save(product).Error
}

// UpdateStok updates the stock value of a product.
func (r *productRepositoryImpl) UpdateStok(tx *gorm.DB, product *entity.Produk, newStok int) error {
	return tx.Model(product).Update("stok", newStok).Error
}

// Delete deletes a product by ID and TokoID.
// Related FotoProduk will be deleted automatically if cascade is configured.
func (r *productRepositoryImpl) Delete(id, tokoID uint) error {
	return r.db.
		Where("id = ? AND toko_id = ?", id, tokoID).
		Delete(&entity.Produk{}).Error
}
