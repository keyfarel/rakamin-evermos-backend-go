package auth

import (
	"rakamin/internal/core"

	"gorm.io/gorm"
)

// UserRepository defines persistence operations for User core.
type UserRepository interface {
	CreateUserAndToko(user *core.User, toko *core.Toko) error
	FindByEmail(email string) (*core.User, error)
	FindByID(id uint) (*core.User, error)
	Update(user *core.User) error
}

// userRepositoryImpl is the GORM-based implementation of UserRepository.
type userRepositoryImpl struct {
	db *gorm.DB
}

// NewUserRepository creates a new UserRepository instance.
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepositoryImpl{db: db}
}

// CreateUserAndToko creates a user and its associated toko in a single transaction.
func (r *userRepositoryImpl) CreateUserAndToko(user *core.User, toko *core.Toko) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		toko.UserID = user.ID
		if err := tx.Create(toko).Error; err != nil {
			return err
		}
		return nil
	})
}

// FindByEmail retrieves a user by email.
func (r *userRepositoryImpl) FindByEmail(email string) (*core.User, error) {
	var user core.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByID retrieves a user by its ID.
func (r *userRepositoryImpl) FindByID(id uint) (*core.User, error) {
	var user core.User
	if err := r.db.Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// Update updates an existing user record.
func (r *userRepositoryImpl) Update(user *core.User) error {
	return r.db.Save(user).Error
}
