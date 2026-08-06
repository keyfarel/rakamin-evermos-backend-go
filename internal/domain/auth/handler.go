package auth

import (
	"encoding/json"
	"net/http"
	"rakamin/internal/core"
	"rakamin/internal/core/middleware"
	"rakamin/internal/core/utils"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

// AuthHandler handles authentication and user profile HTTP requests.
type AuthHandler struct {
	authService AuthService
}

// LoginRequest represents the login request payload.
type LoginRequest struct {
	Email    string `json:"email" example:"user@example.com"`
	Password string `json:"password" example:"password123"`
}

// NewAuthHandler creates a new AuthHandler instance.
func NewAuthHandler(authService AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Login authenticates a user and returns a JWT token.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Email and password are required")
		return
	}

	token, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		if err.Error() == "invalid email or password" {
			utils.ErrorResponseJSON(w, http.StatusUnauthorized, err.Error())
			return
		}
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Login failed")
		return
	}

	utils.ResponseJSON(w, http.StatusOK, map[string]string{"token": token})
}

// Register creates a new user account.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var user core.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	user.Nama = strings.TrimSpace(user.Nama)
	user.Email = strings.TrimSpace(user.Email)
	if user.Nama == "" || user.Email == "" || user.KataSandi == "" || user.NoHp == "" {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Nama, Email, KataSandi, dan NoHp tidak boleh kosong")
		return
	}

	if err := h.authService.Register(&user); err != nil {
		if strings.Contains(err.Error(), "email already registered") {
			utils.ErrorResponseJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		if strings.Contains(err.Error(), "Duplicate entry") {
			utils.ErrorResponseJSON(w, http.StatusBadRequest, "Email atau No. HP sudah terdaftar")
			return
		}
		// Log the actual error to the server console for debugging
		println("Register Error:", err.Error())
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to register user")
		return
	}

	utils.ResponseJSON(w, http.StatusCreated, map[string]string{"message": "User registered successfully"})
}

// UpdateProfile updates the profile of the logged-in user.
func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID")
		return
	}

	var req UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	user, err := h.authService.UpdateProfile(userID, req)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseJSON(w, http.StatusOK, user)
}

// UpdateProfileByID updates another user's profile with ownership validation.
func (h *AuthHandler) UpdateProfileByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID")
		return
	}

	vars := mux.Vars(r)
	targetID, err := strconv.Atoi(vars["id"])
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid User ID")
		return
	}

	var req UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	user, err := h.authService.UpdateProfileByID(userID, uint(targetID), req)
	if err != nil {
		if strings.Contains(err.Error(), "forbidden") {
			utils.ErrorResponseJSON(w, http.StatusForbidden, err.Error())
		} else if strings.Contains(err.Error(), "not found") {
			utils.ErrorResponseJSON(w, http.StatusNotFound, err.Error())
		} else {
			utils.ErrorResponseJSON(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	utils.ResponseJSON(w, http.StatusOK, user)
}
