package auth

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"rakamin/internal/core"
	"rakamin/internal/core/utils"

	"github.com/google/uuid"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UpdateProfileRequest represents a request payload for updating user profile data.
type UpdateProfileRequest struct {
	Nama      string `json:"nama"`
	Tentang   string `json:"tentang"`
	Pekerjaan string `json:"pekerjaan"`
	NoHp      string `json:"no_hp"`
}

// RegisterRequest represents a registration request payload.
type RegisterRequest struct{}

// LoginRequest represents a login request payload.


// AuthService defines business operations related to user authentication.
type AuthService interface {
	Register(user *core.User) error
	Login(email, password string) (string, error)
	UpdateProfile(userID uint, req UpdateProfileRequest) (*core.User, error)
	UpdateProfileByID(requesterID, targetID uint, req UpdateProfileRequest) (*core.User, error)
}

// authServiceImpl implements AuthService.
type authServiceImpl struct {
	userRepository UserRepository
}

// NewAuthService creates a new AuthService instance.
func NewAuthService(userRepository UserRepository) AuthService {
	return &authServiceImpl{userRepository: userRepository}
}

// Login authenticates a user and returns a JWT token.
func (s *authServiceImpl) Login(email, password string) (string, error) {
	user, err := s.userRepository.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("invalid email or password")
		}
		return "", fmt.Errorf("failed to find user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.KataSandi), []byte(password)); err != nil {
		return "", errors.New("invalid email or password")
	}

	token, err := utils.GenerateToken(user.ID, user.IsAdmin)
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return token, nil
}

// Register registers a new user and creates an associated store.
func (s *authServiceImpl) Register(user *core.User) error {
	_, err := s.userRepository.FindByEmail(user.Email)
	if err == nil {
		return errors.New("email already registered")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("failed to check email: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.KataSandi), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	user.KataSandi = string(hashedPassword)

	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now
	user.IsAdmin = false

	namaToko := "Toko " + user.Nama
	slugBase := strings.ToLower(strings.ReplaceAll(namaToko, " ", "-"))
	shortUUID := strings.Split(uuid.New().String(), "-")[0][:4]
	urlToko := fmt.Sprintf("%s-%s", slugBase, shortUUID)

	toko := &core.Toko{
		NamaToko:  namaToko,
		UrlToko:   urlToko,
		NoHp:      user.NoHp,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.userRepository.CreateUserAndToko(user, toko); err != nil {
		return fmt.Errorf("failed to create user and store: %w", err)
	}

	return nil
}

// UpdateProfile updates the authenticated user's profile data.
func (s *authServiceImpl) UpdateProfile(userID uint, req UpdateProfileRequest) (*core.User, error) {
	user, err := s.userRepository.FindByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if req.Nama != "" {
		user.Nama = req.Nama
	}
	if req.Tentang != "" {
		user.Tentang = req.Tentang
	}
	if req.Pekerjaan != "" {
		user.Pekerjaan = req.Pekerjaan
	}
	if req.NoHp != "" {
		user.NoHp = req.NoHp
	}

	user.UpdatedAt = time.Now()

	if err := s.userRepository.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

// UpdateProfileByID updates a user's profile with an ownership check.
func (s *authServiceImpl) UpdateProfileByID(
	requesterID, targetID uint,
	req UpdateProfileRequest,
) (*core.User, error) {
	if requesterID != targetID {
		return nil, errors.New("forbidden")
	}

	return s.UpdateProfile(targetID, req)
}
