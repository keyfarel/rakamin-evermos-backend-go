package mocks

import (
	"rakamin/internal/core"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

type MockLogProdukRepository struct {
	mock.Mock
}

func (m *MockLogProdukRepository) Create(tx *gorm.DB, log *core.LogProduk) error {
	args := m.Called(tx, log)
	return args.Error(0)
}
