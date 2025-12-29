package service

import (
	"errors"
	"rakamin/internal/entity"
	"rakamin/internal/repository"

	"gorm.io/gorm"
)

// TransactionRequest represents payload for creating a transaction.
type TransactionRequest struct {
	AlamatID  uint              `json:"alamat_id"`
	CartItems []entity.CartItem `json:"cart_items"`
}

// TrxService defines business operations for transactions.
type TrxService interface {
	CreateTransaction(userID uint, req TransactionRequest) (*entity.Trx, error)
	GetTransactionHistory(userID uint, page, limit int) ([]entity.Trx, int64, error)
}

// trxServiceImpl is the concrete implementation of TrxService.
type trxServiceImpl struct {
	db                *gorm.DB
	trxRepository     repository.TrxRepository
	logRepository     repository.LogProdukRepository
	productRepository repository.ProductRepository
	alamatRepository  repository.AlamatRepository
}

// NewTrxService creates a new TrxService instance.
func NewTrxService(
	db *gorm.DB,
	trxRepo repository.TrxRepository,
	logRepo repository.LogProdukRepository,
	productRepo repository.ProductRepository,
	alamatRepo repository.AlamatRepository,
) TrxService {
	return &trxServiceImpl{
		db:                db,
		trxRepository:     trxRepo,
		logRepository:     logRepo,
		productRepository: productRepo,
		alamatRepository:  alamatRepo,
	}
}

// GetTransactionHistory returns paginated transaction history for a user.
func (s *trxServiceImpl) GetTransactionHistory(userID uint, page, limit int) ([]entity.Trx, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	return s.trxRepository.FindAllByUserID(s.db, userID, page, limit)
}

// CreateTransaction creates a new transaction with stock validation and snapshot logging.
func (s *trxServiceImpl) CreateTransaction(userID uint, req TransactionRequest) (*entity.Trx, error) {
	if _, err := s.alamatRepository.FindByID(req.AlamatID, userID); err != nil {
		return nil, errors.New("address not found")
	}

	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	newTrx := entity.Trx{
		UserID:     userID,
		AlamatID:   req.AlamatID,
		Status:     "PENDING",
		HargaTotal: 0,
	}

	if err := tx.Create(&newTrx).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	var totalPrice int

	for _, item := range req.CartItems {
		var product entity.Produk

		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			First(&product, item.ProdukID).Error; err != nil {
			tx.Rollback()
			return nil, errors.New("product not found")
		}

		if product.Stok < item.Kuantitas {
			tx.Rollback()
			return nil, errors.New("insufficient stock for product: " + product.NamaProduk)
		}

		product.Stok -= item.Kuantitas
		if err := tx.Save(&product).Error; err != nil {
			tx.Rollback()
			return nil, err
		}

		logProduct := entity.LogProduk{
			ProdukID:      product.ID,
			NamaProduk:    product.NamaProduk,
			HargaKonsumen: product.HargaKonsumen,
			Deskripsi:     product.Deskripsi,
			Slug:          product.Slug,
			HargaReseller: product.HargaReseller,
			Stok:          product.Stok,
			CategoryID:    product.CategoryID,
			TokoID:        product.TokoID,
			FotoProduk:    "",
		}

		if err := tx.Create(&logProduct).Error; err != nil {
			tx.Rollback()
			return nil, err
		}

		detail := entity.DetailTrx{
			TrxID:       newTrx.ID,
			LogProdukID: logProduct.ID,
			Kuantitas:   item.Kuantitas,
			HargaTotal:  product.HargaKonsumen * item.Kuantitas,
			LogProduk:   logProduct,
		}

		if err := tx.Create(&detail).Error; err != nil {
			tx.Rollback()
			return nil, err
		}

		newTrx.DetailTrx = append(newTrx.DetailTrx, detail)
		totalPrice += detail.HargaTotal
	}

	newTrx.HargaTotal = totalPrice
	if err := tx.Save(&newTrx).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return &newTrx, nil
}
