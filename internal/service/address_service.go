package service

import (
	"errors"
	"fmt"
	"rakamin/internal/entity"
	"rakamin/internal/repository"
	"rakamin/internal/utils"
	"strings"
	"time"

	"gorm.io/gorm"
)

// AddressService defines business operations related to user addresses.
type AddressService interface {
	Create(userID uint, address *entity.Alamat) (*entity.Alamat, error)
	FindAllByUserID(userID uint) ([]entity.Alamat, error)
	Update(userID uint, address *entity.Alamat) (*entity.Alamat, error)
	Delete(userID, addressID uint) error
	GetWilayahDetail(userID, addressID uint) (string, error)
}

// addressServiceImpl implements AddressService.
type addressServiceImpl struct {
	addressRepository repository.AlamatRepository
	wilayahClient     *utils.WilayahClient
}

// NewAddressService creates a new AddressService instance.
func NewAddressService(
	addressRepository repository.AlamatRepository,
	wilayahClient *utils.WilayahClient,
) AddressService {
	return &addressServiceImpl{
		addressRepository: addressRepository,
		wilayahClient:     wilayahClient,
	}
}

// validateWilayah validates province, city, district, and village IDs using the external API.
func (s *addressServiceImpl) validateWilayah(
	provinceID, cityID, districtID, villageID string,
) error {
	provinces, err := s.wilayahClient.GetProvinces()
	if err != nil {
		return fmt.Errorf("failed to get provinces: %w", err)
	}

	found := false
	for _, p := range provinces {
		if p.ID == provinceID {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("validation failed: invalid province ID: %s", provinceID)
	}

	cities, err := s.wilayahClient.GetCities(provinceID)
	if err != nil {
		return fmt.Errorf("failed to get cities: %w", err)
	}

	found = false
	for _, c := range cities {
		if c.ID == cityID {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("invalid city ID: %s", cityID)
	}

	districts, err := s.wilayahClient.GetDistricts(cityID)
	if err != nil {
		return fmt.Errorf("failed to get districts: %w", err)
	}

	found = false
	for _, d := range districts {
		if d.ID == districtID {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("invalid district ID: %s", districtID)
	}

	villages, err := s.wilayahClient.GetVillages(districtID)
	if err != nil {
		return fmt.Errorf("failed to get villages: %w", err)
	}

	found = false
	for _, v := range villages {
		if v.ID == villageID {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("invalid village ID: %s", villageID)
	}

	return nil
}

// Create creates a new address for a specific user.
func (s *addressServiceImpl) Create(
	userID uint,
	address *entity.Alamat,
) (*entity.Alamat, error) {
	if err := s.validateWilayah(
		address.ProvinceID,
		address.CityID,
		address.DistrictID,
		address.VillageID,
	); err != nil {
		return nil, err
	}

	address.UserID = userID
	address.CreatedAt = time.Now()
	address.UpdatedAt = time.Now()

	if err := s.addressRepository.Create(address); err != nil {
		return nil, err
	}

	return address, nil
}

// FindAllByUserID retrieves all addresses belonging to a user.
func (s *addressServiceImpl) FindAllByUserID(userID uint) ([]entity.Alamat, error) {
	return s.addressRepository.FindAllByUserID(userID)
}

// Update updates an existing address owned by a user.
func (s *addressServiceImpl) Update(
	userID uint,
	address *entity.Alamat,
) (*entity.Alamat, error) {
	if err := s.validateWilayah(
		address.ProvinceID,
		address.CityID,
		address.DistrictID,
		address.VillageID,
	); err != nil {
		return nil, err
	}

	existing, err := s.addressRepository.FindByID(address.ID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("address not found or access denied")
		}
		return nil, err
	}

	existing.JudulAlamat = address.JudulAlamat
	existing.Penerima = address.Penerima
	existing.NoHp = address.NoHp
	existing.DetailAlamat = address.DetailAlamat
	existing.ProvinceID = address.ProvinceID
	existing.CityID = address.CityID
	existing.DistrictID = address.DistrictID
	existing.VillageID = address.VillageID
	existing.UpdatedAt = time.Now()

	if err := s.addressRepository.Update(existing); err != nil {
		return nil, err
	}

	return existing, nil
}

// Delete removes an address owned by a user.
func (s *addressServiceImpl) Delete(userID, addressID uint) error {
	if _, err := s.addressRepository.FindByID(addressID, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("address not found or access denied")
		}
		return err
	}

	return s.addressRepository.Delete(addressID, userID)
}

// GetWilayahDetail returns a formatted region string for a user address.
func (s *addressServiceImpl) GetWilayahDetail(
	userID, addressID uint,
) (string, error) {
	address, err := s.addressRepository.FindByID(addressID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("address not found or access denied")
		}
		return "", err
	}

	var parts []string

	if villages, err := s.wilayahClient.GetVillages(address.DistrictID); err == nil {
		for _, v := range villages {
			if v.ID == address.VillageID {
				parts = append(parts, "Kel. "+v.Name)
				break
			}
		}
	}

	if districts, err := s.wilayahClient.GetDistricts(address.CityID); err == nil {
		for _, d := range districts {
			if d.ID == address.DistrictID {
				parts = append(parts, "Kec. "+d.Name)
				break
			}
		}
	}

	if cities, err := s.wilayahClient.GetCities(address.ProvinceID); err == nil {
		for _, c := range cities {
			if c.ID == address.CityID {
				parts = append(parts, c.Name)
				break
			}
		}
	}

	if provinces, err := s.wilayahClient.GetProvinces(); err == nil {
		for _, p := range provinces {
			if p.ID == address.ProvinceID {
				parts = append(parts, p.Name)
				break
			}
		}
	}

	if len(parts) == 0 {
		return "", errors.New("failed to construct wilayah detail")
	}

	return strings.Join(parts, ", "), nil
}
