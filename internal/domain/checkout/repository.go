package checkout

import (
	"rakamin/internal/core"

	"gorm.io/gorm"
)

// TrxRepository defines persistence operations for transactions.
type TrxRepository interface {
	Create(tx *gorm.DB, trx *core.Trx) error
	CreateDetail(tx *gorm.DB, detail *core.DetailTrx) error
	FindAllByUserID(db *gorm.DB, userID uint, page, limit int) ([]core.Trx, int64, error)
}

// trxRepositoryImpl is the GORM-based implementation of TrxRepository.
type trxRepositoryImpl struct{}

// NewTrxRepository creates a new TrxRepository instance.
func NewTrxRepository() TrxRepository {
	return &trxRepositoryImpl{}
}

// Create persists a transaction within a database transaction.
func (r *trxRepositoryImpl) Create(tx *gorm.DB, trx *core.Trx) error {
	return tx.Create(trx).Error
}

// CreateDetail persists a transaction detail within a database transaction.
func (r *trxRepositoryImpl) CreateDetail(tx *gorm.DB, detail *core.DetailTrx) error {
	return tx.Create(detail).Error
}

// FindAllByUserID returns paginated transactions for a specific user.
func (r *trxRepositoryImpl) FindAllByUserID(db *gorm.DB, userID uint, page, limit int) ([]core.Trx, int64, error) {
	var transactions []core.Trx
	var total int64

	query := db.Model(&core.Trx{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.
		Offset(offset).
		Limit(limit).
		Preload("DetailTrx.LogProduk").
		Order("created_at desc").
		Find(&transactions).Error

	return transactions, total, err
}
