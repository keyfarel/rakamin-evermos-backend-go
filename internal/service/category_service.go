package service

import (
	"rakamin/internal/entity"
	"rakamin/internal/repository"
	"time"
)

// CategoryService defines business logic operations for Category.
type CategoryService interface {
	Create(category *entity.Category) error
	FindAll() ([]entity.Category, error)
	FindByID(id uint) (*entity.Category, error)
	Update(category *entity.Category) error
	Delete(id uint) error
}

// categoryServiceImpl is the concrete implementation of CategoryService.
type categoryServiceImpl struct {
	categoryRepository repository.CategoryRepository
}

// NewCategoryService creates a new instance of CategoryService.
func NewCategoryService(categoryRepository repository.CategoryRepository) CategoryService {
	return &categoryServiceImpl{categoryRepository: categoryRepository}
}

// Create creates a new category with initialized timestamps.
func (s *categoryServiceImpl) Create(category *entity.Category) error {
	now := time.Now()
	category.CreatedAt = now
	category.UpdatedAt = now
	return s.categoryRepository.Create(category)
}

// FindAll returns all categories.
func (s *categoryServiceImpl) FindAll() ([]entity.Category, error) {
	return s.categoryRepository.FindAll()
}

// FindByID returns a category by its ID.
func (s *categoryServiceImpl) FindByID(id uint) (*entity.Category, error) {
	return s.categoryRepository.FindByID(id)
}

// Update updates an existing category.
func (s *categoryServiceImpl) Update(category *entity.Category) error {
	existingCategory, err := s.categoryRepository.FindByID(category.ID)
	if err != nil {
		return err
	}

	existingCategory.Nama = category.Nama
	existingCategory.UpdatedAt = time.Now()

	return s.categoryRepository.Update(existingCategory)
}

// Delete deletes a category by its ID.
func (s *categoryServiceImpl) Delete(id uint) error {
	return s.categoryRepository.Delete(id)
}
