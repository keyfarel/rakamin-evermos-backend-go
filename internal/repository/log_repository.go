package repository

import (
	"rakamin/internal/entity"

	"gorm.io/gorm"
)

// LogProdukRepository defines data access operations for product snapshot logs.
type LogProdukRepository interface {
	Create(tx *gorm.DB, log *entity.LogProduk) error
}

// logProdukRepositoryImpl is the GORM-based implementation of LogProdukRepository.
type logProdukRepositoryImpl struct{}

// NewLogProdukRepository creates a new LogProdukRepository instance.
func NewLogProdukRepository() LogProdukRepository {
	return &logProdukRepositoryImpl{}
}

// Create stores a product snapshot log within an active transaction.
func (r *logProdukRepositoryImpl) Create(tx *gorm.DB, log *entity.LogProduk) error {
	return tx.Create(log).Error
}
