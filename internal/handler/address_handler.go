package handler

import (
	"encoding/json"
	"net/http"
	"rakamin/internal/entity"
	"rakamin/internal/middleware"
	"rakamin/internal/service"
	"rakamin/internal/utils"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

// AddressHandler handles address-related HTTP endpoints.
type AddressHandler struct {
	addressService service.AddressService
}

// NewAddressHandler initializes AddressHandler with its service.
func NewAddressHandler(addressService service.AddressService) *AddressHandler {
	return &AddressHandler{addressService: addressService}
}

// Create handles the creation of a new address for the logged-in user.
// @Summary Create New Address
// @Description Adds a new shipping address for the logged-in user. Validates region IDs.
// @Tags Addresses
// @Accept json
// @Produce json
// @Param address body entity.Alamat true "New address data. 'user_id' is filled automatically. 'province_id', 'city_id', 'district_id', 'village_id' are required."
// @Security BearerAuth
// @Success 201 {object} utils.SuccessResponse{data=entity.Alamat}
// @Failure 400 {object} utils.ErrorResponse "Error message if input is invalid or region validation fails"
// @Failure 401 {object} utils.ErrorResponse "Error message if token is invalid"
// @Failure 500 {object} utils.ErrorResponse "Error message if an internal failure occurs"
// @Router /api/my-addresses [post]
func (h *AddressHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID from context")
		return
	}

	var address entity.Alamat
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
// @Summary Get All User Addresses
// @Description Retrieves a list of all shipping addresses for the logged-in user.
// @Tags Addresses
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=[]entity.Alamat}
// @Failure 401 {object} utils.ErrorResponse "Error message if token is invalid"
// @Failure 500 {object} utils.ErrorResponse "Error message if an internal failure occurs"
// @Router /api/my-addresses [get]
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
// @Summary Update User Address
// @Description Updates a shipping address belonging to the logged-in user. Validates region IDs.
// @Tags Addresses
// @Accept json
// @Produce json
// @Param id path int true "Address ID"
// @Param address body entity.Alamat true "Updated address data."
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=entity.Alamat}
// @Failure 400 {object} utils.ErrorResponse "Error message if input is invalid or region validation fails"
// @Failure 401 {object} utils.ErrorResponse "Error message if token is invalid"
// @Failure 404 {object} utils.ErrorResponse "Error message if address is not found or not owned by the user"
// @Failure 500 {object} utils.ErrorResponse "Error message if an internal failure occurs"
// @Router /api/my-addresses/{id} [put]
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

	var address entity.Alamat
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
// @Summary Delete User Address
// @Description Removes a shipping address belonging to the logged-in user.
// @Tags Addresses
// @Produce json
// @Param id path int true "Address ID"
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=map[string]string}
// @Failure 400 {object} utils.ErrorResponse "Error message if ID is invalid"
// @Failure 401 {object} utils.ErrorResponse "Error message if token is invalid"
// @Failure 404 {object} utils.ErrorResponse "Error message if address is not found or not owned by the user"
// @Failure 500 {object} utils.ErrorResponse "Error message if an internal failure occurs"
// @Router /api/my-addresses/{id} [delete]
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
// @Summary Get Address Region Detail
// @Description Retrieves a formatted string of the full region (village, district, city, province) for a specific address.
// @Tags Addresses
// @Produce json
// @Param id path int true "Address ID"
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse{data=map[string]string}
// @Failure 400 {object} utils.ErrorResponse "Error message if ID is invalid"
// @Failure 401 {object} utils.ErrorResponse "Error message if token is invalid"
// @Failure 404 {object} utils.ErrorResponse "Error message if address is not found or not owned by the user"
// @Failure 500 {object} utils.ErrorResponse "Error message if an internal failure occurs"
// @Router /api/my-addresses/{id}/wilayah [get]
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
