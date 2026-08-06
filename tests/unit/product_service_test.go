package unit

import (
	"rakamin/internal/core"
	"rakamin/internal/domain/catalog"
	"rakamin/tests/mocks"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProductService_FindAll(t *testing.T) {
	mockProductRepo := new(mocks.MockProductRepository)
	mockTokoRepo := new(mocks.MockTokoRepository)
	productService := catalog.NewProductService(mockProductRepo, mockTokoRepo)

	products := []core.Produk{
		{ID: 1, NamaProduk: "Produk A"},
		{ID: 2, NamaProduk: "Produk B"},
	}

	mockProductRepo.On("FindAll", 1, 10, uint(0)).Return(products, int64(2), nil)

	result, total, err := productService.FindAll(1, 10, 0)

	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, result, 2)
	mockProductRepo.AssertExpectations(t)
}
