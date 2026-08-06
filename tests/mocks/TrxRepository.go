package mocks

import (
	"rakamin/internal/core"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

type MockTrxRepository struct {
	mock.Mock
}

func (m *MockTrxRepository) Create(tx *gorm.DB, trx *core.Trx) error {
	args := m.Called(tx, trx)
	return args.Error(0)
}

func (m *MockTrxRepository) CreateDetail(tx *gorm.DB, detail *core.DetailTrx) error {
	args := m.Called(tx, detail)
	return args.Error(0)
}

func (m *MockTrxRepository) FindAllByUserID(db *gorm.DB, userID uint, page, limit int) ([]core.Trx, int64, error) {
	args := m.Called(db, userID, page, limit)
	return args.Get(0).([]core.Trx), args.Get(1).(int64), args.Error(2)
}
