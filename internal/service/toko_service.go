package service

import (
	"errors"
	"rakamin/internal/entity"
	"rakamin/internal/repository"
)

// TokoService defines business logic operations for store management.
type TokoService interface {
	GetMyToko(userID uint) (*entity.Toko, error)
	UpdateMyToko(userID uint, req UpdateTokoRequest) (*entity.Toko, error)
	UpdateTokoByID(requesterID, tokoID uint, req UpdateTokoRequest) (*entity.Toko, error)
}

// UpdateTokoRequest represents request data for updating a store.
type UpdateTokoRequest struct {
	NamaToko string `json:"nama_toko"`
	UrlToko  string `json:"url_toko"`
}

// tokoServiceImpl is the concrete implementation of TokoService.
type tokoServiceImpl struct {
	tokoRepository repository.TokoRepository
}

// NewTokoService creates a new TokoService instance.
func NewTokoService(tokoRepo repository.TokoRepository) TokoService {
	return &tokoServiceImpl{tokoRepository: tokoRepo}
}

// GetMyToko returns the store owned by the given user.
func (s *tokoServiceImpl) GetMyToko(userID uint) (*entity.Toko, error) {
	return s.tokoRepository.FindTokoByUserID(userID)
}

// UpdateMyToko updates the authenticated user's store.
func (s *tokoServiceImpl) UpdateMyToko(userID uint, req UpdateTokoRequest) (*entity.Toko, error) {
	toko, err := s.tokoRepository.FindTokoByUserID(userID)
	if err != nil {
		return nil, errors.New("toko not found")
	}

	if req.NamaToko != "" {
		toko.NamaToko = req.NamaToko
	}
	if req.UrlToko != "" {
		toko.UrlToko = req.UrlToko
	}

	if err := s.tokoRepository.Update(toko); err != nil {
		return nil, err
	}
	return toko, nil
}

// UpdateTokoByID updates a store after verifying ownership.
func (s *tokoServiceImpl) UpdateTokoByID(requesterID, tokoID uint, req UpdateTokoRequest) (*entity.Toko, error) {
	toko, err := s.tokoRepository.FindByID(tokoID)
	if err != nil {
		return nil, errors.New("toko not found")
	}

	if toko.UserID != requesterID {
		return nil, errors.New("forbidden: you do not own this shop")
	}

	if req.NamaToko != "" {
		toko.NamaToko = req.NamaToko
	}
	if req.UrlToko != "" {
		toko.UrlToko = req.UrlToko
	}

	if err := s.tokoRepository.Update(toko); err != nil {
		return nil, err
	}
	return toko, nil
}
