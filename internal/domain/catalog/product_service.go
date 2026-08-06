package catalog

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"rakamin/internal/core"
	"rakamin/internal/domain/shop"
	"strings"
	"time"

	"gorm.io/gorm"
)

// ProductDataRequest represents request data for creating or updating a product.
type ProductDataRequest struct {
	NamaProduk    string `json:"nama_produk"`
	Slug          string `json:"slug"`
	HargaReseller int    `json:"harga_reseller"`
	HargaKonsumen int    `json:"harga_konsumen"`
	Stok          int    `json:"stok"`
	Deskripsi     string `json:"deskripsi"`
	CategoryID    uint   `json:"category_id"`
}

// ProductService defines business logic operations for products.
type ProductService interface {
	CreateProduct(userID uint, product *core.Produk, photos []*multipart.FileHeader) (*core.Produk, error)
	FindByID(productID, userID uint) (*core.Produk, error)
	FindByIDPublic(productID uint) (*core.Produk, error)
	FindAll(page, limit int, categoryID uint) ([]core.Produk, int64, error)
	UpdateProduct(userID uint, productID uint, req *ProductDataRequest, photos []*multipart.FileHeader) (*core.Produk, error)
	DeleteProduct(userID, productID uint) error
}

// productServiceImpl is the concrete implementation of ProductService.
type productServiceImpl struct {
	productRepository ProductRepository
	tokoRepository    shop.TokoRepository
}

// NewProductService creates a new ProductService instance.
func NewProductService(productRepository ProductRepository, tokoRepository shop.TokoRepository) ProductService {
	return &productServiceImpl{
		productRepository: productRepository,
		tokoRepository:    tokoRepository,
	}
}

// saveFile stores an uploaded file and returns its public path.
func (s *productServiceImpl) saveFile(file *multipart.FileHeader) (string, error) {
	if file.Size > 2*1024*1024 {
		return "", errors.New("file size exceeds 2MB limit")
	}

	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// Magic Bytes Check
	buffer := make([]byte, 512)
	_, err = src.Read(buffer)
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	// Reset pointer to the beginning
	src.Seek(0, 0)

	mimeType := http.DetectContentType(buffer)
	if mimeType != "image/jpeg" && mimeType != "image/png" && mimeType != "image/webp" {
		return "", errors.New("invalid file type, only JPEG, PNG, and WebP are allowed")
	}

	uploadDir := "uploads"
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		os.MkdirAll(uploadDir, 0755)
	}

	fileName := fmt.Sprintf("%d-%s", time.Now().UnixNano(), strings.ReplaceAll(file.Filename, " ", "_"))
	filePath := filepath.Join(uploadDir, fileName)

	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file on disk: %w", err)
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("failed to copy file content: %w", err)
	}

	return "/" + filepath.ToSlash(filePath), nil
}

// CreateProduct creates a new product for the user's store.
func (s *productServiceImpl) CreateProduct(userID uint, product *core.Produk, photos []*multipart.FileHeader) (*core.Produk, error) {
	toko, err := s.tokoRepository.FindTokoByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("store not found for this user")
		}
		return nil, fmt.Errorf("failed to find store: %w", err)
	}
	product.TokoID = toko.ID

	if err := s.productRepository.Create(product); err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	for _, photoHeader := range photos {
		filePath, err := s.saveFile(photoHeader)
		if err != nil {
			return nil, fmt.Errorf("failed to save product photo: %w", err)
		}
		if err := s.productRepository.CreateFotoProduk(&core.FotoProduk{
			ProdukID: product.ID,
			Url:      filePath,
		}); err != nil {
			return nil, fmt.Errorf("failed to create product photo entry: %w", err)
		}
	}

	return s.productRepository.FindByID(product.ID, toko.ID)
}

// FindByID returns a product owned by the user's store.
func (s *productServiceImpl) FindByID(productID, userID uint) (*core.Produk, error) {
	toko, err := s.tokoRepository.FindTokoByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("store not found for this user")
		}
		return nil, fmt.Errorf("failed to find store: %w", err)
	}
	return s.productRepository.FindByID(productID, toko.ID)
}

// FindByIDPublic returns a publicly accessible product.
func (s *productServiceImpl) FindByIDPublic(productID uint) (*core.Produk, error) {
	return s.productRepository.FindByIDPublic(productID)
}

// FindAll returns paginated products filtered by category.
func (s *productServiceImpl) FindAll(page, limit int, categoryID uint) ([]core.Produk, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	return s.productRepository.FindAll(page, limit, categoryID)
}

// UpdateProduct updates a product owned by the user's store.
func (s *productServiceImpl) UpdateProduct(userID, productID uint, req *ProductDataRequest, photos []*multipart.FileHeader) (*core.Produk, error) {
	toko, err := s.tokoRepository.FindTokoByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("store not found for this user")
		}
		return nil, fmt.Errorf("failed to find store: %w", err)
	}

	existingProduct, err := s.productRepository.FindByID(productID, toko.ID)
	if err != nil {
		return nil, errors.New("product not found or you don't have permission")
	}

	if req.NamaProduk != "" {
		existingProduct.NamaProduk = req.NamaProduk
	}
	if req.Slug != "" {
		existingProduct.Slug = req.Slug
	}
	if req.HargaReseller != 0 {
		existingProduct.HargaReseller = req.HargaReseller
	}
	if req.HargaKonsumen != 0 {
		existingProduct.HargaKonsumen = req.HargaKonsumen
	}
	if req.Stok != 0 {
		existingProduct.Stok = req.Stok
	}
	if req.Deskripsi != "" {
		existingProduct.Deskripsi = req.Deskripsi
	}
	if req.CategoryID != 0 {
		existingProduct.CategoryID = req.CategoryID
	}
	existingProduct.UpdatedAt = time.Now()

	if err := s.productRepository.Update(existingProduct); err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	if len(photos) > 0 {
		for _, photoHeader := range photos {
			filePath, err := s.saveFile(photoHeader)
			if err != nil {
				return nil, fmt.Errorf("failed to save product photo: %w", err)
			}
			if err := s.productRepository.CreateFotoProduk(&core.FotoProduk{
				ProdukID: existingProduct.ID,
				Url:      filePath,
			}); err != nil {
				return nil, fmt.Errorf("failed to create product photo entry: %w", err)
			}
		}
	}

	return s.productRepository.FindByID(existingProduct.ID, toko.ID)
}

// DeleteProduct deletes a product owned by the user's store and removes its physical photo files.
func (s *productServiceImpl) DeleteProduct(userID, productID uint) error {
	toko, err := s.tokoRepository.FindTokoByUserID(userID)
	if err != nil {
		return errors.New("store not found for this user")
	}

	product, err := s.productRepository.FindByID(productID, toko.ID)
	if err != nil {
		return errors.New("product not found or you don't have permission")
	}

	// [PROD-04] Store photo paths for physical deletion before DB deletion
	var photosToDelete []string
	for _, photo := range product.FotoProduk {
		photosToDelete = append(photosToDelete, photo.Url)
	}

	// Perform database soft delete
	if err := s.productRepository.Delete(productID, toko.ID); err != nil {
		return fmt.Errorf("failed to delete product from database: %w", err)
	}

	// [PROD-04] Physically remove files from disk
	for _, photoUrl := range photosToDelete {
		// photoUrl is like "/uploads/filename.png", we need "uploads/filename.png"
		filePath := strings.TrimPrefix(photoUrl, "/")
		if err := os.Remove(filePath); err != nil {
			// Log error but don't fail the operation since DB delete succeeded
			fmt.Printf("Warning: failed to remove physical file %s: %v\n", filePath, err)
		}
	}

	return nil
}
