package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"rakamin/internal/core"
	"rakamin/internal/core/middleware"
	"rakamin/internal/domain/shop"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
)

func TestShop_Update(t *testing.T) {
	db := setupTestDB(t)
	
	tokoRepo := shop.NewTokoRepository(db)
	tokoService := shop.NewTokoService(tokoRepo)
	tokoHandler := shop.NewTokoHandler(tokoService)

	r := mux.NewRouter()
	api := r.PathPrefix("/api").Subrouter()
	api.Use(middleware.JWTMiddleware)
	api.HandleFunc("/my-shop", tokoHandler.UpdateMyToko).Methods("PUT")

	user := &core.User{
		Nama:  "Seller",
		Email: "seller@example.com",
	}
	db.Create(user)
	
	toko := &core.Toko{
		UserID:   user.ID,
		NamaToko: "Toko Awal",
	}
	db.Create(toko)

	token := generateTestToken(user.ID, false)

	payload := map[string]string{
		"nama_toko": "Toko Sukses",
	}
	reqBody, _ := json.Marshal(payload)
	req, _ := http.NewRequest("PUT", "/api/my-shop", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var updatedToko core.Toko
	db.First(&updatedToko, toko.ID)
	assert.Equal(t, "Toko Sukses", updatedToko.NamaToko)
}
