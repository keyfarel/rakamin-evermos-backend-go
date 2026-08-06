package catalog

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"rakamin/internal/core"
	"rakamin/internal/core/utils"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

// CategoryHandler handles category-related HTTP endpoints.
type CategoryHandler struct {
	categoryService CategoryService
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
func NewCategoryHandler(categoryService CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

// Create creates a new product category (admin only).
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

	category := &core.Category{
		Nama: req.Nama,
	}

	if err := h.categoryService.Create(category); err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to create category")
		return
	}

	utils.ResponseJSON(w, http.StatusCreated, category)
}

// GetAll returns all available categories (public).
func (h *CategoryHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	categories, err := h.categoryService.FindAll()
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to fetch categories")
		return
	}
	utils.ResponseJSON(w, http.StatusOK, categories)
}

// GetByID returns a category by its ID (admin only).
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

	category := &core.Category{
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
