package repository

import (
	"rakamin/internal/entity"

	"gorm.io/gorm"
)

// CategoryRepository defines data access operations for categories.
type CategoryRepository interface {
	Create(category *entity.Category) error
	FindAll() ([]entity.Category, error)
	FindByID(id uint) (*entity.Category, error)
	Update(category *entity.Category) error
	Delete(id uint) error
}

// categoryRepositoryImpl is the GORM-based implementation of CategoryRepository.
type categoryRepositoryImpl struct {
	db *gorm.DB
}

// NewCategoryRepository creates a new CategoryRepository instance.
func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepositoryImpl{db: db}
}

// Create inserts a new category record.
func (r *categoryRepositoryImpl) Create(category *entity.Category) error {
	return r.db.Create(category).Error
}

// FindAll returns all categories.
func (r *categoryRepositoryImpl) FindAll() ([]entity.Category, error) {
	var categories []entity.Category
	err := r.db.Find(&categories).Error
	return categories, err
}

// FindByID returns a category by its ID.
func (r *categoryRepositoryImpl) FindByID(id uint) (*entity.Category, error) {
	var category entity.Category
	err := r.db.First(&category, id).Error
	return &category, err
}

// Update updates an existing category record.
func (r *categoryRepositoryImpl) Update(category *entity.Category) error {
	return r.db.Save(category).Error
}

// Delete removes a category by its ID.
func (r *categoryRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&entity.Category{}, id).Error
}
