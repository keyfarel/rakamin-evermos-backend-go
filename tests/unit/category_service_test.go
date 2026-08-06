package unit

import (
	"rakamin/internal/core"
	"rakamin/internal/domain/catalog"
	"rakamin/tests/mocks"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCategoryService_AdminCreate(t *testing.T) {
	mockRepo := new(mocks.MockCategoryRepository)
	categoryService := catalog.NewCategoryService(mockRepo)

	cat := &core.Category{Nama: "Elektronik"}

	mockRepo.On("Create", cat).Return(nil)

	err := categoryService.Create(cat)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestCategoryService_GetAll(t *testing.T) {
	mockRepo := new(mocks.MockCategoryRepository)
	categoryService := catalog.NewCategoryService(mockRepo)

	categories := []core.Category{
		{ID: 1, Nama: "Elektronik"},
		{ID: 2, Nama: "Fashion"},
	}

	mockRepo.On("FindAll").Return(categories, nil)

	result, err := categoryService.FindAll()

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Elektronik", result[0].Nama)
	mockRepo.AssertExpectations(t)
}
