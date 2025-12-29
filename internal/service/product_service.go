package service

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"rakamin/internal/entity"
	"rakamin/internal/repository"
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
	CreateProduct(userID uint, product *entity.Produk, photos []*multipart.FileHeader) (*entity.Produk, error)
	FindByID(productID, userID uint) (*entity.Produk, error)
	FindByIDPublic(productID uint) (*entity.Produk, error)
	FindAll(page, limit int, categoryID uint) ([]entity.Produk, int64, error)
	UpdateProduct(userID uint, productID uint, req *ProductDataRequest, photos []*multipart.FileHeader) (*entity.Produk, error)
	DeleteProduct(userID, productID uint) error
}

// productServiceImpl is the concrete implementation of ProductService.
type productServiceImpl struct {
	productRepository repository.ProductRepository
	tokoRepository    repository.TokoRepository
}

// NewProductService creates a new ProductService instance.
func NewProductService(productRepository repository.ProductRepository, tokoRepository repository.TokoRepository) ProductService {
	return &productServiceImpl{
		productRepository: productRepository,
		tokoRepository:    tokoRepository,
	}
}

// saveFile stores an uploaded file and returns its public path.
func (s *productServiceImpl) saveFile(file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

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
func (s *productServiceImpl) CreateProduct(userID uint, product *entity.Produk, photos []*multipart.FileHeader) (*entity.Produk, error) {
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
		if err := s.productRepository.CreateFotoProduk(&entity.FotoProduk{
			ProdukID: product.ID,
			Url:      filePath,
		}); err != nil {
			return nil, fmt.Errorf("failed to create product photo entry: %w", err)
		}
	}

	return s.productRepository.FindByID(product.ID, toko.ID)
}

// FindByID returns a product owned by the user's store.
func (s *productServiceImpl) FindByID(productID, userID uint) (*entity.Produk, error) {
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
func (s *productServiceImpl) FindByIDPublic(productID uint) (*entity.Produk, error) {
	return s.productRepository.FindByIDPublic(productID)
}

// FindAll returns paginated products filtered by category.
func (s *productServiceImpl) FindAll(page, limit int, categoryID uint) ([]entity.Produk, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	return s.productRepository.FindAll(page, limit, categoryID)
}

// UpdateProduct updates a product owned by the user's store.
func (s *productServiceImpl) UpdateProduct(userID, productID uint, req *ProductDataRequest, photos []*multipart.FileHeader) (*entity.Produk, error) {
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
			if err := s.productRepository.CreateFotoProduk(&entity.FotoProduk{
				ProdukID: existingProduct.ID,
				Url:      filePath,
			}); err != nil {
				return nil, fmt.Errorf("failed to create product photo entry: %w", err)
			}
		}
	}

	return s.productRepository.FindByID(existingProduct.ID, toko.ID)
}

// DeleteProduct deletes a product owned by the user's store.
func (s *productServiceImpl) DeleteProduct(userID, productID uint) error {
	toko, err := s.tokoRepository.FindTokoByUserID(userID)
	if err != nil {
		return errors.New("store not found for this user")
	}

	if _, err := s.productRepository.FindByID(productID, toko.ID); err != nil {
		return errors.New("product not found or you don't have permission")
	}

	return s.productRepository.Delete(productID, toko.ID)
}
