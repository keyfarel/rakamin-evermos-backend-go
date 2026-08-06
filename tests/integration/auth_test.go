package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"rakamin/internal/core"
	"rakamin/internal/core/middleware"
	"rakamin/internal/domain/auth"
	"rakamin/internal/domain/catalog"

	"github.com/glebarez/sqlite"
	"github.com/golang-jwt/jwt/v4"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// setupTestDB initializes an in-memory SQLite database for testing
func setupTestDB(t *testing.T) *gorm.DB {
	// Connect to in-memory SQLite
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(t, err)

	// Auto-migrate required tables
	err = db.AutoMigrate(&core.User{}, &core.Toko{}, &core.Category{})
	assert.NoError(t, err)

	return db
}

// setupRouter initializes the router with the auth handler and admin route
func setupRouter(db *gorm.DB) *mux.Router {
	userRepo := auth.NewUserRepository(db)
	authService := auth.NewAuthService(userRepo)
	authHandler := auth.NewAuthHandler(authService)

	categoryRepo := catalog.NewCategoryRepository(db)
	categoryService := catalog.NewCategoryService(categoryRepo)
	categoryHandler := catalog.NewCategoryHandler(categoryService)

	r := mux.NewRouter()

	// Public routes
	r.HandleFunc("/register", authHandler.Register).Methods("POST")

	// Admin routes
	admin := r.PathPrefix("/api/admin").Subrouter()
	admin.Use(middleware.JWTMiddleware, middleware.AdminMiddleware)
	admin.HandleFunc("/categories", categoryHandler.Create).Methods("POST")

	// Protected Profile Routes
	api := r.PathPrefix("/api").Subrouter()
	api.Use(middleware.JWTMiddleware)
	api.HandleFunc("/profile", authHandler.UpdateProfile).Methods("PUT")

	r.HandleFunc("/login", authHandler.Login).Methods("POST")

	return r
}

// Helper to generate a dummy JWT token
func generateTestToken(userID uint, isAdmin bool) string {
	os.Setenv("JWT_SECRET", "testsecret")
	claims := jwt.MapClaims{
		"user_id":  userID,
		"is_admin": isAdmin,
		"exp":      time.Now().Add(time.Hour * 1).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, _ := token.SignedString([]byte("testsecret"))
	return t
}

func TestRegister_Valid_AutoCreateToko(t *testing.T) {
	// Setup DB & Router
	db := setupTestDB(t)
	r := setupRouter(db)

	// TC-0101: Valid Registration Payload
	payload := map[string]string{
		"nama":       "Budi Santoso",
		"email":      "budi@example.com",
		"kata_sandi": "Rahasia123!",
		"no_hp":      "081234567890",
	}
	reqBody, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	// Assertions
	assert.Equal(t, http.StatusCreated, rr.Code, "Expected 201 Created for valid registration")

	// Verify Database (User & Toko created)
	var user core.User
	db.Where("email = ?", "budi@example.com").First(&user)
	assert.NotZero(t, user.ID, "User should be created in DB")
	assert.Equal(t, "Budi Santoso", user.Nama)

	var toko core.Toko
	db.Where("user_id = ?", user.ID).First(&toko)
	assert.NotZero(t, toko.ID, "Toko should be auto-created for the user")
	assert.Equal(t, "Toko Budi Santoso", toko.NamaToko)
	assert.NotEmpty(t, toko.UrlToko, "Toko slug should be generated")
}

func TestRegister_Duplicate(t *testing.T) {
	// Setup DB & Router
	db := setupTestDB(t)
	r := setupRouter(db)

	// Pre-insert an existing user
	db.Create(&core.User{
		Nama:     "Existing User",
		Email:    "existing@example.com",
		KataSandi:"hashedpassword",
		NoHp:     "08999999999",
	})

	// TC-0102: Duplicate Email Registration
	payload := map[string]string{
		"nama":       "New Budi",
		"email":      "existing@example.com", // Duplicate Email
		"kata_sandi": "Rahasia123!",
		"no_hp":      "0811111111",
	}
	reqBody, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	// Assertions
	assert.Equal(t, http.StatusBadRequest, rr.Code, "Expected 400 Bad Request for duplicate email")
}

func TestAdminRoute_Forbidden(t *testing.T) {
	// Setup DB & Router
	db := setupTestDB(t)
	r := setupRouter(db)

	// TC-0103: Access Admin Route with Non-Admin Token (IsAdmin: false)
	token := generateTestToken(1, false)

	payload := map[string]string{
		"nama_category": "New Category",
	}
	reqBody, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "/api/admin/categories", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	// Assertions
	assert.Equal(t, http.StatusForbidden, rr.Code, "Expected 403 Forbidden for non-admin user")
}

func TestAuth_Login_Success(t *testing.T) {
	db := setupTestDB(t)
	r := setupRouter(db)
	os.Setenv("JWT_SECRET", "testsecret")

	// Pre-insert user
	password := "Rahasia123!"
	hashedPasswordBytes, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	hashedPassword := string(hashedPasswordBytes)
	user := &core.User{
		Nama:      "Budi Santoso",
		Email:     "budi@example.com",
		KataSandi: hashedPassword,
		NoHp:      "081234567890",
	}
	db.Create(user)

	payload := map[string]string{
		"email":    "budi@example.com",
		"password": password,
	}
	reqBody, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	
	var resp map[string]interface{}
	json.Unmarshal(rr.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	assert.NotEmpty(t, data["token"])
}

func TestAuth_UpdateProfile(t *testing.T) {
	db := setupTestDB(t)
	r := setupRouter(db)

	user := &core.User{
		Nama:  "Andi",
		Email: "andi@example.com",
	}
	db.Create(user)

	token := generateTestToken(user.ID, false)

	payload := map[string]string{
		"nama": "Andi Updated",
	}
	reqBody, _ := json.Marshal(payload)
	req, _ := http.NewRequest("PUT", "/api/profile", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var updatedUser core.User
	db.First(&updatedUser, user.ID)
	assert.Equal(t, "Andi Updated", updatedUser.Nama)
}
