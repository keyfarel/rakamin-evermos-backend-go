package mocks

import (
	"rakamin/internal/core"

	"github.com/stretchr/testify/mock"
)

// MockUserRepository is a manual mock implementation of auth.UserRepository
type MockUserRepository struct {
	mock.Mock
}

// CreateUserAndToko mocks the CreateUserAndToko method
func (m *MockUserRepository) CreateUserAndToko(user *core.User, toko *core.Toko) error {
	args := m.Called(user, toko)
	return args.Error(0)
}

// FindByEmail mocks the FindByEmail method
func (m *MockUserRepository) FindByEmail(email string) (*core.User, error) {
	args := m.Called(email)
	if args.Get(0) != nil {
		return args.Get(0).(*core.User), args.Error(1)
	}
	return nil, args.Error(1)
}

// FindByID mocks the FindByID method
func (m *MockUserRepository) FindByID(id uint) (*core.User, error) {
	args := m.Called(id)
	if args.Get(0) != nil {
		return args.Get(0).(*core.User), args.Error(1)
	}
	return nil, args.Error(1)
}

// Update mocks the Update method
func (m *MockUserRepository) Update(user *core.User) error {
	args := m.Called(user)
	return args.Error(0)
}
