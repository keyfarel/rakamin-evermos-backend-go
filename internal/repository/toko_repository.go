package repository

import (
	"rakamin/internal/entity"

	"gorm.io/gorm"
)

// TokoRepository defines persistence operations for Toko.
type TokoRepository interface {
	FindTokoByUserID(userID uint) (*entity.Toko, error)
	FindByID(id uint) (*entity.Toko, error)
	Update(toko *entity.Toko) error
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
func (r *tokoRepositoryImpl) FindTokoByUserID(userID uint) (*entity.Toko, error) {
	var toko entity.Toko
	err := r.db.Where("user_id = ?", userID).First(&toko).Error
	return &toko, err
}

// FindByID returns a Toko by its ID.
func (r *tokoRepositoryImpl) FindByID(id uint) (*entity.Toko, error) {
	var toko entity.Toko
	err := r.db.Where("id = ?", id).First(&toko).Error
	return &toko, err
}

// Update persists changes to a Toko.
func (r *tokoRepositoryImpl) Update(toko *entity.Toko) error {
	return r.db.Save(toko).Error
}
