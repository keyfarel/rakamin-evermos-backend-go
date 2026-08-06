package mocks

import (
	"rakamin/internal/core"
	"github.com/stretchr/testify/mock"
)

type MockAlamatRepository struct {
	mock.Mock
}

func (m *MockAlamatRepository) Create(address *core.Alamat) error {
	args := m.Called(address)
	return args.Error(0)
}

func (m *MockAlamatRepository) FindAllByUserID(userID uint) ([]core.Alamat, error) {
	args := m.Called(userID)
	return args.Get(0).([]core.Alamat), args.Error(1)
}

func (m *MockAlamatRepository) FindByID(id, userID uint) (*core.Alamat, error) {
	args := m.Called(id, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*core.Alamat), args.Error(1)
}

func (m *MockAlamatRepository) Update(address *core.Alamat) error {
	args := m.Called(address)
	return args.Error(0)
}

func (m *MockAlamatRepository) Delete(id, userID uint) error {
	args := m.Called(id, userID)
	return args.Error(0)
}
