package unit

import (
	"rakamin/internal/core"
	"rakamin/internal/domain/shop"
	"rakamin/tests/mocks"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestShopService_UpdateMyShop(t *testing.T) {
	mockRepo := new(mocks.MockTokoRepository)
	shopService := shop.NewTokoService(mockRepo)

	userID := uint(1)
	existingToko := &core.Toko{
		ID:       1,
		UserID:   userID,
		NamaToko: "Toko Lama",
	}

	updatedData := shop.UpdateTokoRequest{
		NamaToko: "Toko Baru",
		UrlToko:  "toko-baru.com",
	}

	mockRepo.On("FindTokoByUserID", userID).Return(existingToko, nil)
	mockRepo.On("Update", mock.AnythingOfType("*core.Toko")).Return(nil)

	result, err := shopService.UpdateMyToko(userID, updatedData)

	assert.NoError(t, err)
	assert.Equal(t, "Toko Baru", result.NamaToko)
	assert.Equal(t, "toko-baru.com", result.UrlToko)
	mockRepo.AssertExpectations(t)
}
