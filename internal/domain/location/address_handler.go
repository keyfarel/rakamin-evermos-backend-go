package location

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

// AddressHandler handles address-related HTTP endpoints.
type AddressHandler struct {
	addressService AddressService
}

// NewAddressHandler initializes AddressHandler with its
func NewAddressHandler(addressService AddressService) *AddressHandler {
	return &AddressHandler{addressService: addressService}
}

// Create handles the creation of a new address for the logged-in user.
func (h *AddressHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID from context")
		return
	}

	var address core.Alamat
	if err := json.NewDecoder(r.Body).Decode(&address); err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	createdAddress, err := h.addressService.Create(userID, &address)
	if err != nil {
		if strings.Contains(err.Error(), "validation failed") {
			utils.ErrorResponseJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to create address: "+err.Error())
		return
	}

	utils.ResponseJSON(w, http.StatusCreated, createdAddress)
}

// GetMyAddresses retrieves all addresses of the logged-in user.
func (h *AddressHandler) GetMyAddresses(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID from context")
		return
	}

	addresses, err := h.addressService.FindAllByUserID(userID)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to fetch addresses")
		return
	}

	utils.ResponseJSON(w, http.StatusOK, addresses)
}

// Update updates an existing address owned by the logged-in user.
func (h *AddressHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID from context")
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid address ID")
		return
	}

	var address core.Alamat
	if err := json.NewDecoder(r.Body).Decode(&address); err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	address.ID = uint(id)

	updatedAddress, err := h.addressService.Update(userID, &address)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			utils.ErrorResponseJSON(w, http.StatusNotFound, err.Error())
			return
		}
		if strings.Contains(err.Error(), "validation failed") {
			utils.ErrorResponseJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to update address: "+err.Error())
		return
	}

	utils.ResponseJSON(w, http.StatusOK, updatedAddress)
}

// Delete removes an address owned by the logged-in user.
func (h *AddressHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID from context")
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid address ID")
		return
	}

	if err := h.addressService.Delete(userID, uint(id)); err != nil {
		if strings.Contains(err.Error(), "not found") {
			utils.ErrorResponseJSON(w, http.StatusNotFound, err.Error())
			return
		}
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to delete address")
		return
	}

	utils.ResponseJSON(w, http.StatusOK, map[string]string{"message": "Address deleted successfully"})
}

// GetWilayahDetail returns a formatted full region string for an address.
func (h *AddressHandler) GetWilayahDetail(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID from context")
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid address ID")
		return
	}

	wilayahDetail, err := h.addressService.GetWilayahDetail(userID, uint(id))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			utils.ErrorResponseJSON(w, http.StatusNotFound, err.Error())
			return
		}
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get wilayah detail: "+err.Error())
		return
	}

	utils.ResponseJSON(w, http.StatusOK, map[string]string{"wilayah_detail": wilayahDetail})
}
