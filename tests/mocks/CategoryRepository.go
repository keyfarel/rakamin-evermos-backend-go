package mocks

import (
	"rakamin/internal/core"
	"github.com/stretchr/testify/mock"
)

type MockCategoryRepository struct {
	mock.Mock
}

func (m *MockCategoryRepository) Create(category *core.Category) error {
	args := m.Called(category)
	return args.Error(0)
}

func (m *MockCategoryRepository) FindAll() ([]core.Category, error) {
	args := m.Called()
	return args.Get(0).([]core.Category), args.Error(1)
}

func (m *MockCategoryRepository) FindByID(id uint) (*core.Category, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*core.Category), args.Error(1)
}

func (m *MockCategoryRepository) Update(category *core.Category) error {
	args := m.Called(category)
	return args.Error(0)
}

func (m *MockCategoryRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}
