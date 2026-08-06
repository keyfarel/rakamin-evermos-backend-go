package unit

import (
	"testing"

	"rakamin/internal/core"
	"rakamin/internal/domain/auth"
	"rakamin/tests/mocks"

	"github.com/stretchr/testify/assert"
	mockTestify "github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func TestAuthService_Register_Success(t *testing.T) {
	// 1. Inisialisasi Mock
	mockRepo := new(mocks.MockUserRepository)
	authService := auth.NewAuthService(mockRepo)

	user := &core.User{
		Nama:      "Andi",
		Email:     "andi@example.com",
		KataSandi: "rahasia123",
		NoHp:      "081234567890",
	}

	// 2. Tentukan Ekspektasi Perilaku Mock
	// Saat FindByEmail dipanggil, kembalikan ErrRecordNotFound (artinya email belum dipakai)
	mockRepo.On("FindByEmail", user.Email).Return(nil, gorm.ErrRecordNotFound)

	// Saat CreateUserAndToko dipanggil, pura-pura sukses (return nil)
	mockRepo.On("CreateUserAndToko", mockTestify.AnythingOfType("*core.User"), mockTestify.AnythingOfType("*core.Toko")).Return(nil)

	// 3. Eksekusi Service
	err := authService.Register(user)

	// 4. Validasi Hasil (Assert)
	assert.NoError(t, err)
	assert.NotEqual(t, "rahasia123", user.KataSandi, "Password harus di-hash")
	assert.False(t, user.IsAdmin, "IsAdmin default harus false")

	// Pastikan semua ekspektasi mock terpenuhi (fungsi benar-benar dipanggil)
	mockRepo.AssertExpectations(t)
}

func TestAuthService_Register_DuplicateEmail(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	authService := auth.NewAuthService(mockRepo)

	user := &core.User{
		Nama:      "Andi",
		Email:     "andi@example.com",
		KataSandi: "rahasia123",
		NoHp:      "081234567890",
	}

	// Pura-puranya email sudah ada di database
	existingUser := &core.User{Email: "andi@example.com"}
	mockRepo.On("FindByEmail", user.Email).Return(existingUser, nil)

	err := authService.Register(user)

	// Validasi Error
	assert.Error(t, err)
	assert.Equal(t, "email already registered", err.Error())

	// CreateUserAndToko TIDAK BOLEH dipanggil karena email sudah ada
	mockRepo.AssertNotCalled(t, "CreateUserAndToko")
	mockRepo.AssertExpectations(t)
}

func TestAuthService_Login_Valid(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	authService := auth.NewAuthService(mockRepo)

	password := "rahasia123"
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	user := &core.User{
		ID:        1,
		Email:     "andi@example.com",
		KataSandi: string(hashedPassword),
		IsAdmin:   false,
	}

	mockRepo.On("FindByEmail", user.Email).Return(user, nil)

	token, err := authService.Login(user.Email, password)

	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	mockRepo.AssertExpectations(t)
}

func TestAuthService_UpdateProfile(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	authService := auth.NewAuthService(mockRepo)

	userID := uint(1)
	existingUser := &core.User{
		ID:   userID,
		Nama: "Andi Lama",
		NoHp: "081234567890",
	}

	updatedData := auth.UpdateProfileRequest{
		Nama: "Andi Baru",
		NoHp: "08999999999",
	}

	mockRepo.On("FindByID", userID).Return(existingUser, nil)
	mockRepo.On("Update", mockTestify.AnythingOfType("*core.User")).Return(nil)

	result, err := authService.UpdateProfile(userID, updatedData)

	assert.NoError(t, err)
	assert.Equal(t, "Andi Baru", result.Nama)
	assert.Equal(t, "08999999999", result.NoHp)
	mockRepo.AssertExpectations(t)
	}
