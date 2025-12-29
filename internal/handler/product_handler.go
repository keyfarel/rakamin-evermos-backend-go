package handler

import (
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"rakamin/internal/entity"
	"rakamin/internal/middleware"
	"rakamin/internal/service"
	"rakamin/internal/utils"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

// ProductHandler handles HTTP requests related to product resources.
type ProductHandler struct {
	productService service.ProductService
}

// NewProductHandler creates a new ProductHandler instance.
func NewProductHandler(productService service.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

// Create handles the creation of a new product using multipart/form-data.
// @Summary      Create New Product
// @Description  Creates a new product in the logged-in user's store. This endpoint uses `multipart/form-data`.
// @Tags         Products
// @Accept       multipart/form-data
// @Produce      json
// @Param        product_data formData string true "JSON string with product details ('nama_produk', 'harga_konsumen', 'stok', 'deskripsi', 'category_id', etc.)"
// @Param        photos formData file true "Product photos (can be multiple)."
// @Security     BearerAuth
// @Success      201  {object}  utils.SuccessResponse{data=entity.Produk}
// @Failure      400  {object}  utils.ErrorResponse "Invalid input, JSON parsing error, or validation failure"
// @Failure      401  {object}  utils.ErrorResponse "Invalid token"
// @Failure      500  {object}  utils.ErrorResponse "Internal server failure"
// @Router       /api/my-products [post]
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID from context")
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Failed to parse multipart form")
		return
	}

	productJSON := r.FormValue("product_data")
	if productJSON == "" {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Missing 'product_data' form field")
		return
	}

	var req service.ProductDataRequest
	if err := json.Unmarshal([]byte(productJSON), &req); err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid JSON in 'product_data' field: "+err.Error())
		return
	}

	if req.NamaProduk == "" || req.HargaKonsumen <= 0 || req.CategoryID == 0 {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Nama produk, harga konsumen, and category ID are required")
		return
	}

	product := &entity.Produk{
		NamaProduk:    req.NamaProduk,
		Slug:          req.Slug,
		HargaReseller: req.HargaReseller,
		HargaKonsumen: req.HargaKonsumen,
		Stok:          req.Stok,
		Deskripsi:     req.Deskripsi,
		CategoryID:    req.CategoryID,
	}

	files := r.MultipartForm.File["photos"]
	if len(files) == 0 {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "At least one product photo is required")
		return
	}

	createdProduct, err := h.productService.CreateProduct(userID, product, files)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to create product: "+err.Error())
		return
	}

	utils.ResponseJSON(w, http.StatusCreated, createdProduct)
}

// Update handles updating an existing product with JSON or multipart/form-data.
// @Summary      Update Product
// @Description  Updates a product in the logged-in user's store. Supports `application/json` and `multipart/form-data`.
// @Tags         Products
// @Accept       json, multipart/form-data
// @Produce      json
// @Param        id   path      int    true  "Product ID"
// @Param        product_data body service.ProductDataRequest true "Product data to update."
// @Param        photos formData file false "New product photos (optional)."
// @Security     BearerAuth
// @Success      200  {object}  utils.SuccessResponse{data=entity.Produk}
// @Failure      400  {object}  utils.ErrorResponse "Invalid input or validation failure"
// @Failure      404  {object}  utils.ErrorResponse "Product not found"
// @Failure      403  {object}  utils.ErrorResponse "Forbidden"
// @Failure      500  {object}  utils.ErrorResponse "Internal server failure"
// @Router       /api/my-products/{id} [put]
func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID from context")
		return
	}

	vars := mux.Vars(r)
	productID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	// Verify product ownership before processing request body.
	_, err = h.productService.FindByID(uint(productID), userID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") || errors.Is(err, gorm.ErrRecordNotFound) {
			utils.ErrorResponseJSON(w, http.StatusForbidden, "Product not found or you don't have permission")
		} else {
			utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Error checking product ownership: "+err.Error())
		}
		return
	}

	var req service.ProductDataRequest
	var files []*multipart.FileHeader

	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "application/json") {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid JSON body: "+err.Error())
			return
		}
	} else if strings.HasPrefix(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			utils.ErrorResponseJSON(w, http.StatusBadRequest, "Failed to parse multipart form")
			return
		}
		productJSON := r.FormValue("product_data")
		if productJSON == "" {
			utils.ErrorResponseJSON(w, http.StatusBadRequest, "Missing 'product_data' form field in multipart request")
			return
		}
		if err := json.Unmarshal([]byte(productJSON), &req); err != nil {
			utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid JSON in 'product_data' field: "+err.Error())
			return
		}
		files = r.MultipartForm.File["photos"]
	} else {
		utils.ErrorResponseJSON(w, http.StatusUnsupportedMediaType, "Unsupported Content-Type. Use application/json or multipart/form-data.")
		return
	}

	// Validate required fields before updating product.
	if req.NamaProduk == "" || req.HargaKonsumen <= 0 || req.CategoryID == 0 {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Nama produk, harga konsumen, and category ID are required")
		return
	}

	updatedProduct, err := h.productService.UpdateProduct(userID, uint(productID), &req, files)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to update product: "+err.Error())
		return
	}

	utils.ResponseJSON(w, http.StatusOK, updatedProduct)
}

// Delete removes a product owned by the authenticated user.
func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID from context")
		return
	}
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	if err := h.productService.DeleteProduct(userID, uint(id)); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || strings.Contains(err.Error(), "not found") {
			utils.ErrorResponseJSON(w, http.StatusNotFound, "Product not found or you don't have permission")
			return
		}
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to delete product")
		return
	}
	utils.ResponseJSON(w, http.StatusOK, map[string]string{"message": "Product deleted successfully"})
}

// GetAll returns a paginated list of public products.
func (h *ProductHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	categoryID, _ := strconv.Atoi(r.URL.Query().Get("category_id"))

	products, total, err := h.productService.FindAll(page, limit, uint(categoryID))
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to fetch products")
		return
	}

	utils.ResponseJSON(w, http.StatusOK, map[string]interface{}{"data": products, "total": total})
}

// GetByIDPublic returns a public product by its ID.
func (h *ProductHandler) GetByIDPublic(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	product, err := h.productService.FindByIDPublic(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.ErrorResponseJSON(w, http.StatusNotFound, "Product not found")
			return
		}
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to fetch product")
		return
	}
	utils.ResponseJSON(w, http.StatusOK, product)
}

// GetMyProductByID returns a product owned by the authenticated user.
func (h *ProductHandler) GetMyProductByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID from context")
		return
	}
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	product, err := h.productService.FindByID(uint(id), userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || strings.Contains(err.Error(), "not found") {
			utils.ErrorResponseJSON(w, http.StatusNotFound, "Product not found or you don't have permission")
			return
		}
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to fetch product")
		return
	}
	utils.ResponseJSON(w, http.StatusOK, product)
}
