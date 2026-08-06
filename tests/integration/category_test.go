package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"rakamin/internal/core/middleware"
	"rakamin/internal/domain/catalog"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
)

func TestCategory_FullFlow(t *testing.T) {
	db := setupTestDB(t)
	
	repo := catalog.NewCategoryRepository(db)
	svc := catalog.NewCategoryService(repo)
	h := catalog.NewCategoryHandler(svc)

	r := mux.NewRouter()
	r.HandleFunc("/categories", h.GetAll).Methods("GET")
	
	admin := r.PathPrefix("/api/admin").Subrouter()
	admin.Use(middleware.JWTMiddleware, middleware.AdminMiddleware)
	admin.HandleFunc("/categories", h.Create).Methods("POST")

	// 1. List Public Categories (Empty)
	req, _ := http.NewRequest("GET", "/categories", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)

	// 2. Admin Create Category
	token := generateTestToken(1, true)
	payload := map[string]string{"nama_category": "Elektronik"}
	reqBody, _ := json.Marshal(payload)
	req, _ = http.NewRequest("POST", "/api/admin/categories", bytes.NewBuffer(reqBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusCreated, rr.Code)

	// 3. Verify in List
	req, _ = http.NewRequest("GET", "/categories", nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Contains(t, rr.Body.String(), "Elektronik")
}
