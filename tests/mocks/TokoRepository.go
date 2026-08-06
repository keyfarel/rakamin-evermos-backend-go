package mocks

import (
	"rakamin/internal/core"
	"github.com/stretchr/testify/mock"
)

type MockTokoRepository struct {
	mock.Mock
}

func (m *MockTokoRepository) FindTokoByUserID(userID uint) (*core.Toko, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*core.Toko), args.Error(1)
}

func (m *MockTokoRepository) FindByID(id uint) (*core.Toko, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*core.Toko), args.Error(1)
}

func (m *MockTokoRepository) Update(toko *core.Toko) error {
	args := m.Called(toko)
	return args.Error(0)
}
