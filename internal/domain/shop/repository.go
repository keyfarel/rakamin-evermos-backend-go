package shop

import (
	"rakamin/internal/core"

	"gorm.io/gorm"
)

// TokoRepository defines persistence operations for Toko.
type TokoRepository interface {
	FindTokoByUserID(userID uint) (*core.Toko, error)
	FindByID(id uint) (*core.Toko, error)
	Update(toko *core.Toko) error
}

// tokoRepositoryImpl is the GORM-based implementation of TokoRepository.
type tokoRepositoryImpl struct {
	db *gorm.DB
}

// NewTokoRepository creates a new TokoRepository instance.
func NewTokoRepository(db *gorm.DB) TokoRepository {
	return &tokoRepositoryImpl{db: db}
}

// FindTokoByUserID returns a Toko owned by the given user.
func (r *tokoRepositoryImpl) FindTokoByUserID(userID uint) (*core.Toko, error) {
	var toko core.Toko
	err := r.db.Where("user_id = ?", userID).First(&toko).Error
	return &toko, err
}

// FindByID returns a Toko by its ID.
func (r *tokoRepositoryImpl) FindByID(id uint) (*core.Toko, error) {
	var toko core.Toko
	err := r.db.Where("id = ?", id).First(&toko).Error
	return &toko, err
}

// Update persists changes to a Toko.
func (r *tokoRepositoryImpl) Update(toko *core.Toko) error {
	return r.db.Save(toko).Error
}
