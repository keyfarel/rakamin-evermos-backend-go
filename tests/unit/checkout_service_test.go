package unit

import (
	"rakamin/internal/core"
	"rakamin/internal/domain/checkout"
	"rakamin/tests/mocks"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestTrxService_GetTransactionHistory(t *testing.T) {
	mockTrxRepo := new(mocks.MockTrxRepository)
	mockLogRepo := new(mocks.MockLogProdukRepository)
	mockProductRepo := new(mocks.MockProductRepository)
	mockAlamatRepo := new(mocks.MockAlamatRepository)
	
	// CreateTransaction requires a real *gorm.DB for transactions, 
	// but GetTransactionHistory might not. Let's check the implementation.
	trxService := checkout.NewTrxService(nil, mockTrxRepo, mockLogRepo, mockProductRepo, mockAlamatRepo)

	userID := uint(1)
	transactions := []core.Trx{
		{ID: 1, UserID: userID, HargaTotal: 50000},
	}

	mockTrxRepo.On("FindAllByUserID", mock.Anything, userID, 1, 10).Return(transactions, int64(1), nil)

	result, total, err := trxService.GetTransactionHistory(userID, 1, 10)

	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, result, 1)
	mockTrxRepo.AssertExpectations(t)
}
