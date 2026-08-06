package mocks

import (
	"rakamin/internal/core"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

type MockProductRepository struct {
	mock.Mock
}

func (m *MockProductRepository) Create(product *core.Produk) error {
	args := m.Called(product)
	return args.Error(0)
}

func (m *MockProductRepository) CreateFotoProduk(fotoProduk *core.FotoProduk) error {
	args := m.Called(fotoProduk)
	return args.Error(0)
}

func (m *MockProductRepository) FindByID(id, tokoID uint) (*core.Produk, error) {
	args := m.Called(id, tokoID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*core.Produk), args.Error(1)
}

func (m *MockProductRepository) FindByIDPublic(id uint) (*core.Produk, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*core.Produk), args.Error(1)
}

func (m *MockProductRepository) FindByIDForUpdate(tx *gorm.DB, id uint) (*core.Produk, error) {
	args := m.Called(tx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*core.Produk), args.Error(1)
}

func (m *MockProductRepository) FindAll(page, limit int, categoryID uint) ([]core.Produk, int64, error) {
	args := m.Called(page, limit, categoryID)
	return args.Get(0).([]core.Produk), args.Get(1).(int64), args.Error(2)
}

func (m *MockProductRepository) Update(product *core.Produk) error {
	args := m.Called(product)
	return args.Error(0)
}

func (m *MockProductRepository) UpdateStok(tx *gorm.DB, product *core.Produk, newStok int) error {
	args := m.Called(tx, product, newStok)
	return args.Error(0)
}

func (m *MockProductRepository) Delete(id, tokoID uint) error {
	args := m.Called(id, tokoID)
	return args.Error(0)
}
