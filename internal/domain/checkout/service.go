package checkout

import (
	"crypto/md5"
	"errors"
	"fmt"
	"rakamin/internal/core"
	"rakamin/internal/domain/catalog"
	"rakamin/internal/domain/location"

	"gorm.io/gorm"
)

// TransactionRequest represents payload for creating a transaction.
type TransactionRequest struct {
	AlamatID  uint            `json:"alamat_id"`
	CartItems []core.CartItem `json:"cart_items"`
}

// TrxService defines business operations for transactions.
type TrxService interface {
	CreateTransaction(userID uint, req TransactionRequest) (*core.Trx, error)
	GetTransactionHistory(userID uint, page, limit int) ([]core.Trx, int64, error)
}

// trxServiceImpl is the concrete implementation of TrxService.
type trxServiceImpl struct {
	db                *gorm.DB
	trxRepository     TrxRepository
	logRepository     LogProdukRepository
	productRepository catalog.ProductRepository
	alamatRepository  location.AlamatRepository
}

// NewTrxService creates a new TrxService instance.
func NewTrxService(
	db *gorm.DB,
	trxRepo TrxRepository,
	logRepo LogProdukRepository,
	productRepo catalog.ProductRepository,
	alamatRepo location.AlamatRepository,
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
func (s *trxServiceImpl) GetTransactionHistory(userID uint, page, limit int) ([]core.Trx, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	return s.trxRepository.FindAllByUserID(s.db, userID, page, limit)
}

// CreateTransaction creates a new transaction with stock validation and snapshot logging.
func (s *trxServiceImpl) CreateTransaction(userID uint, req TransactionRequest) (*core.Trx, error) {
	if _, err := s.alamatRepository.FindByID(req.AlamatID, userID); err != nil {
		return nil, errors.New("address not found")
	}

	var newTrx core.Trx
	err := s.db.Transaction(func(tx *gorm.DB) error {
		newTrx = core.Trx{
			UserID:     userID,
			AlamatID:   req.AlamatID,
			Status:     "PENDING",
			HargaTotal: 0,
		}

		if err := tx.Create(&newTrx).Error; err != nil {
			return err
		}

		var totalPrice int

		for _, item := range req.CartItems {
			var product core.Produk

			if err := tx.Set("gorm:query_option", "FOR UPDATE").
				First(&product, item.ProdukID).Error; err != nil {
				return errors.New("product not found")
			}

			if product.Stok < item.Kuantitas {
				return errors.New("insufficient stock for product: " + product.NamaProduk)
			}

			product.Stok -= item.Kuantitas
			if err := tx.Save(&product).Error; err != nil {
				return err
			}

			// Calculate Idempotent Snapshot Hash
			hashInput := fmt.Sprintf("%d-%s-%d-%s", product.ID, product.NamaProduk, product.HargaKonsumen, product.Deskripsi)
			dataHash := fmt.Sprintf("%x", md5.Sum([]byte(hashInput)))

			var logProduct core.LogProduk
			// Check if this exact product snapshot already exists (Hash Hit)
			errLog := tx.Where("data_hash = ?", dataHash).First(&logProduct).Error
			
			// Cache Miss: Create new snapshot
			if errLog != nil {
				logProduct = core.LogProduk{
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
					DataHash:      dataHash,
				}

				if err := tx.Create(&logProduct).Error; err != nil {
					return err
				}
			}

			detail := core.DetailTrx{
				TrxID:       newTrx.ID,
				LogProdukID: logProduct.ID,
				Kuantitas:   item.Kuantitas,
				HargaTotal:  product.HargaKonsumen * item.Kuantitas,
				LogProduk:   logProduct,
			}

			if err := tx.Create(&detail).Error; err != nil {
				return err
			}

			newTrx.DetailTrx = append(newTrx.DetailTrx, detail)
			totalPrice += detail.HargaTotal
		}

		newTrx.HargaTotal = totalPrice
		if err := tx.Save(&newTrx).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &newTrx, nil
}
