package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"rakamin/internal/entity"
	"rakamin/internal/service"
	"rakamin/internal/utils"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

// CategoryHandler handles category-related HTTP endpoints.
type CategoryHandler struct {
	categoryService service.CategoryService
}

// CategoryCreateRequest represents the payload for creating a category.
type CategoryCreateRequest struct {
	Nama string `json:"nama_category" example:"Elektronik"`
}

// CategoryUpdateRequest represents the payload for updating a category.
type CategoryUpdateRequest struct {
	Nama string `json:"nama_category" example:"Gadget & Elektronik"`
}

// NewCategoryHandler creates a new CategoryHandler instance.
func NewCategoryHandler(categoryService service.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

// Create creates a new product category (admin only).
// @Summary Buat Category Baru (Admin)
// @Description Membuat category produk baru. Hanya bisa diakses oleh admin.
// @Tags Categories
// @Accept json
// @Produce json
// @Param category body CategoryCreateRequest true "Data Category untuk dibuat"
// @Security BearerAuth
// @Success 201 {object} utils.SuccessResponse{data=entity.Category} "Kategori berhasil dibuat"
// @Failure 400 {object} utils.ErrorResponse "Input tidak valid"
// @Failure 401 {object} utils.ErrorResponse "Token tidak valid"
// @Failure 403 {object} utils.ErrorResponse "Akses ditolak (bukan admin)"
// @Failure 500 {object} utils.ErrorResponse "Kesalahan server internal"
// @Router /api/admin/categories [post]
func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CategoryCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ERROR: Failed to decode request body: %v", err)
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Nama == "" {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Nama category tidak boleh kosong")
		return
	}

	category := &entity.Category{
		Nama: req.Nama,
	}

	if err := h.categoryService.Create(category); err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to create category")
		return
	}

	utils.ResponseJSON(w, http.StatusCreated, category)
}

// GetAll returns all available categories (public).
// @Summary Dapatkan Semua Kategori (Publik)
// @Description Mengambil daftar semua kategori produk yang tersedia untuk umum.
// @Tags Categories
// @Produce json
// @Success 200 {object} utils.SuccessResponse{data=[]entity.Category} "Daftar semua kategori"
// @Failure 500 {object} utils.ErrorResponse "Kesalahan server internal"
// @Router /categories [get]
func (h *CategoryHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	categories, err := h.categoryService.FindAll()
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to fetch categories")
		return
	}
	utils.ResponseJSON(w, http.StatusOK, categories)
}

// GetByID returns a category by its ID (admin only).
// @Summary Dapatkan Kategori by ID (Admin)
// @Description Mengambil detail kategori produk berdasarkan ID. Hanya bisa diakses oleh admin.
// @Tags Categories
// @Produce json
// @Param id path int true "ID Kategori"
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=entity.Category} "Detail kategori"
// @Failure 400 {object} utils.ErrorResponse "ID Kategori tidak valid"
// @Failure 401 {object} utils.ErrorResponse "Token tidak valid"
// @Failure 403 {object} utils.ErrorResponse "Akses ditolak (bukan admin)"
// @Failure 404 {object} utils.ErrorResponse "Kategori tidak ditemukan"
// @Failure 500 {object} utils.ErrorResponse "Kesalahan server internal"
// @Router /api/admin/categories/{id} [get]
func (h *CategoryHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	category, err := h.categoryService.FindByID(uint(id))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponseJSON(w, http.StatusNotFound, "Category not found")
			return
		}
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to fetch category")
		return
	}

	utils.ResponseJSON(w, http.StatusOK, category)
}

// Update updates an existing category by ID (admin only).
// @Summary Perbarui Kategori (Admin)
// @Description Memperbarui detail kategori produk berdasarkan ID. Hanya bisa diakses oleh admin.
// @Tags Categories
// @Accept json
// @Produce json
// @Param id path int true "ID Kategori"
// @Param category body CategoryUpdateRequest true "Data kategori yang diperbarui"
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=map[string]string} "Pesan sukses"
// @Failure 400 {object} utils.ErrorResponse "Input tidak valid"
// @Failure 401 {object} utils.ErrorResponse "Token tidak valid"
// @Failure 403 {object} utils.ErrorResponse "Akses ditolak (bukan admin)"
// @Failure 404 {object} utils.ErrorResponse "Kategori tidak ditemukan"
// @Failure 500 {object} utils.ErrorResponse "Kesalahan server internal"
// @Router /api/admin/categories/{id} [put]
func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	var req CategoryUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ERROR: Failed to decode request body: %v", err)
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Nama == "" {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Nama category tidak boleh kosong")
		return
	}

	category := &entity.Category{
		ID:   uint(id),
		Nama: req.Nama,
	}

	if err := h.categoryService.Update(category); err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponseJSON(w, http.StatusNotFound, "Category not found")
			return
		}
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to update category")
		return
	}

	utils.ResponseJSON(w, http.StatusOK, map[string]string{"message": "Category updated successfully"})
}

// Delete removes a category by ID (admin only).
// @Summary Hapus Kategori (Admin)
// @Description Menghapus kategori produk berdasarkan ID. Hanya bisa diakses oleh admin.
// @Tags Categories
// @Produce json
// @Param id path int true "ID Kategori"
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=map[string]string} "Pesan sukses"
// @Failure 400 {object} utils.ErrorResponse "ID Kategori tidak valid"
// @Failure 401 {object} utils.ErrorResponse "Token tidak valid"
// @Failure 403 {object} utils.ErrorResponse "Akses ditolak (bukan admin)"
// @Failure 404 {object} utils.ErrorResponse "Kategori tidak ditemukan"
// @Failure 500 {object} utils.ErrorResponse "Kesalahan server internal"
// @Router /api/admin/categories/{id} [delete]
func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	if err := h.categoryService.Delete(uint(id)); err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponseJSON(w, http.StatusNotFound, "Category not found")
			return
		}
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to delete category")
		return
	}

	utils.ResponseJSON(w, http.StatusOK, map[string]string{"message": "Category deleted successfully"})
}
