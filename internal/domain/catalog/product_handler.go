package catalog

import (
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"rakamin/internal/core"
	"rakamin/internal/core/middleware"
	"rakamin/internal/core/utils"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

// ProductHandler handles HTTP requests related to product resources.
type ProductHandler struct {
	productService ProductService
}

// NewProductHandler creates a new ProductHandler instance.
func NewProductHandler(productService ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

// validatePhotos checks the MIME type of uploaded files using Magic Bytes.
func validatePhotos(files []*multipart.FileHeader) error {
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/webp": true,
	}

	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			return err
		}
		defer file.Close()

		// Read first 512 bytes to detect content type
		buffer := make([]byte, 512)
		_, err = file.Read(buffer)
		if err != nil && err != io.EOF {
			return err
		}

		// Reset read pointer
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return err
		}

		contentType := http.DetectContentType(buffer)
		if !allowedTypes[contentType] {
			return errors.New("invalid file type: " + contentType + ". Only JPEG, PNG, and WEBP are allowed")
		}
	}
	return nil
}

// Create handles the creation of a new product using multipart/form-data.
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID from context")
		return
	}

	// [PROD-03] Limit total request body size to 10MB to prevent RAM exhaustion
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		utils.ErrorResponseJSON(w, http.StatusRequestEntityTooLarge, "Request too large or failed to parse multipart form")
		return
	}

	productJSON := r.FormValue("product_data")
	if productJSON == "" {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Missing 'product_data' form field")
		return
	}

	var req ProductDataRequest
	if err := json.Unmarshal([]byte(productJSON), &req); err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid JSON in 'product_data' field: "+err.Error())
		return
	}

	if req.NamaProduk == "" || req.HargaKonsumen <= 0 || req.CategoryID == 0 {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Nama produk, harga konsumen, and category ID are required")
		return
	}

	product := &core.Produk{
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

	// [PROD-03] Individual file size check (Max 2MB per file)
	for _, f := range files {
		if f.Size > 2<<20 {
			utils.ErrorResponseJSON(w, http.StatusRequestEntityTooLarge, "File "+f.Filename+" exceeds 2MB limit")
			return
		}
	}

	// [PROD-03] Magic Bytes validation
	if err := validatePhotos(files); err != nil {
		utils.ErrorResponseJSON(w, http.StatusUnsupportedMediaType, err.Error())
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

	var req ProductDataRequest
	var files []*multipart.FileHeader

	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "application/json") {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid JSON body: "+err.Error())
			return
		}
	} else if strings.HasPrefix(contentType, "multipart/form-data") {
		// [PROD-03] Limit total request body size to 10MB to prevent RAM exhaustion
		r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

		if err := r.ParseMultipartForm(10 << 20); err != nil {
			utils.ErrorResponseJSON(w, http.StatusRequestEntityTooLarge, "Request too large or failed to parse multipart form")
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

		// [PROD-03] Individual file size check (Max 2MB per file) and Magic Bytes validation
		if len(files) > 0 {
			for _, f := range files {
				if f.Size > 2<<20 {
					utils.ErrorResponseJSON(w, http.StatusRequestEntityTooLarge, "File "+f.Filename+" exceeds 2MB limit")
					return
				}
			}

			if err := validatePhotos(files); err != nil {
				utils.ErrorResponseJSON(w, http.StatusUnsupportedMediaType, err.Error())
				return
			}
		}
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
