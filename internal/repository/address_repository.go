package repository

import (
	"rakamin/internal/entity"

	"gorm.io/gorm"
)

// AlamatRepository defines data access operations for addresses.
type AlamatRepository interface {
	Create(address *entity.Alamat) error
	FindAllByUserID(userID uint) ([]entity.Alamat, error)
	FindByID(id, userID uint) (*entity.Alamat, error)
	Update(address *entity.Alamat) error
	Delete(id, userID uint) error
}

// alamatRepositoryImpl is the GORM-based implementation of AlamatRepository.
type alamatRepositoryImpl struct {
	db *gorm.DB
}

// NewAlamatRepository creates a new AlamatRepository instance.
func NewAlamatRepository(db *gorm.DB) AlamatRepository {
	return &alamatRepositoryImpl{db: db}
}

// Create inserts a new address record.
func (r *alamatRepositoryImpl) Create(address *entity.Alamat) error {
	return r.db.Create(address).Error
}

// FindAllByUserID returns all addresses owned by a user.
func (r *alamatRepositoryImpl) FindAllByUserID(userID uint) ([]entity.Alamat, error) {
	var addresses []entity.Alamat
	err := r.db.Where("user_id = ?", userID).Find(&addresses).Error
	return addresses, err
}

// FindByID returns an address by ID with ownership validation.
func (r *alamatRepositoryImpl) FindByID(id, userID uint) (*entity.Alamat, error) {
	var address entity.Alamat
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&address).Error
	return &address, err
}

// Update updates an existing address record.
func (r *alamatRepositoryImpl) Update(address *entity.Alamat) error {
	return r.db.Save(address).Error
}

// Delete removes an address by ID with ownership validation.
func (r *alamatRepositoryImpl) Delete(id, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).
		Delete(&entity.Alamat{}).Error
}
