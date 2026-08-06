package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"rakamin/internal/core"
	"rakamin/internal/domain/catalog"
	"rakamin/internal/domain/shop"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
)

func TestProduct_PublicList(t *testing.T) {
	db := setupTestDB(t)
	db.AutoMigrate(&core.Produk{}, &core.Toko{}, &core.Category{}, &core.FotoProduk{})
	
	productRepo := catalog.NewProductRepository(db)
	tokoRepo := shop.NewTokoRepository(db)
	productService := catalog.NewProductService(productRepo, tokoRepo)
	productHandler := catalog.NewProductHandler(productService)

	r := mux.NewRouter()
	r.HandleFunc("/products", productHandler.GetAll).Methods("GET")

	// Pre-insert products
	db.Create(&core.Produk{NamaProduk: "Produk A", HargaKonsumen: 10000, CategoryID: 1})
	db.Create(&core.Produk{NamaProduk: "Produk B", HargaKonsumen: 20000, CategoryID: 1})

	req, _ := http.NewRequest("GET", "/products", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	
	var resp map[string]interface{}
	json.Unmarshal(rr.Body.Bytes(), &resp)
	
	// The handler returns {"status": "success", "data": {"data": [...], "total": 2}}
	dataObj := resp["data"].(map[string]interface{})
	products := dataObj["data"].([]interface{})
	assert.Len(t, products, 2)
}
