package catalog

import (
	"rakamin/internal/core"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ProductRepository defines database operations related to Produk core.
type ProductRepository interface {
	Create(product *core.Produk) error
	CreateFotoProduk(fotoProduk *core.FotoProduk) error
	FindByID(id, tokoID uint) (*core.Produk, error)
	FindByIDPublic(id uint) (*core.Produk, error)
	FindByIDForUpdate(tx *gorm.DB, id uint) (*core.Produk, error)
	FindAll(page, limit int, categoryID uint) ([]core.Produk, int64, error)
	Update(product *core.Produk) error
	UpdateStok(tx *gorm.DB, product *core.Produk, newStok int) error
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
func (r *productRepositoryImpl) Create(product *core.Produk) error {
	return r.db.Create(product).Error
}

// CreateFotoProduk inserts a new product photo record.
func (r *productRepositoryImpl) CreateFotoProduk(fotoProduk *core.FotoProduk) error {
	return r.db.Create(fotoProduk).Error
}

// FindByID retrieves a product by ID and TokoID with its related photos.
func (r *productRepositoryImpl) FindByID(id, tokoID uint) (*core.Produk, error) {
	var product core.Produk
	err := r.db.
		Preload("FotoProduk").
		Where("id = ? AND toko_id = ?", id, tokoID).
		First(&product).Error

	return &product, err
}

// FindByIDPublic retrieves a product by ID without ownership validation.
func (r *productRepositoryImpl) FindByIDPublic(id uint) (*core.Produk, error) {
	var product core.Produk
	err := r.db.Preload("FotoProduk").First(&product, id).Error
	return &product, err
}

// FindByIDForUpdate retrieves a product by ID with UPDATE lock.
func (r *productRepositoryImpl) FindByIDForUpdate(tx *gorm.DB, id uint) (*core.Produk, error) {
	var product core.Produk
	err := tx.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&product, id).Error

	return &product, err
}

// FindAll retrieves all products with optional category filter and pagination.
func (r *productRepositoryImpl) FindAll(page, limit int, categoryID uint) ([]core.Produk, int64, error) {
	var products []core.Produk
	var total int64

	query := r.db.Model(&core.Produk{})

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
func (r *productRepositoryImpl) Update(product *core.Produk) error {
	return r.db.Save(product).Error
}

// UpdateStok updates the stock value of a product.
func (r *productRepositoryImpl) UpdateStok(tx *gorm.DB, product *core.Produk, newStok int) error {
	return tx.Model(product).Update("stok", newStok).Error
}

// Delete deletes a product by ID and TokoID.
// Related FotoProduk will be deleted automatically if cascade is configured.
func (r *productRepositoryImpl) Delete(id, tokoID uint) error {
	return r.db.
		Where("id = ? AND toko_id = ?", id, tokoID).
		Delete(&core.Produk{}).Error
}
