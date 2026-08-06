// Package handler provides HTTP handlers for the application.
package location

import (
	"net/http"
	"rakamin/internal/core/utils"
	"strings"

	"github.com/gorilla/mux"
)

// WilayahHandler handles HTTP requests for Indonesian regional data.
type WilayahHandler struct {
	wilayahClient *utils.WilayahClient
}

// NewWilayahHandler creates a new WilayahHandler instance.
func NewWilayahHandler(client *utils.WilayahClient) *WilayahHandler {
	return &WilayahHandler{
		wilayahClient: client,
	}
}

// wilayahErrorResponse returns the appropriate HTTP status based on the upstream error.
func wilayahErrorResponse(w http.ResponseWriter, err error, entityName string) {
	msg := err.Error()
	if strings.Contains(msg, "non-200 status code 404") {
		utils.ErrorResponseJSON(w, http.StatusNotFound, entityName+" not found for the given ID")
	} else if strings.Contains(msg, "service unavailable") || strings.Contains(msg, "timeout") {
		utils.ErrorResponseJSON(w, http.StatusServiceUnavailable, "Wilayah API is temporarily unavailable, please try again later")
	} else {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to fetch "+entityName+": "+msg)
	}
}

// GetProvinces returns all provinces.
func (h *WilayahHandler) GetProvinces(w http.ResponseWriter, r *http.Request) {
	provinces, err := h.wilayahClient.GetProvinces()
	if err != nil {
		wilayahErrorResponse(w, err, "provinces")
		return
	}
	utils.ResponseJSON(w, http.StatusOK, provinces)
}

// GetCities returns cities by province ID.
func (h *WilayahHandler) GetCities(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	provinceID, ok := vars["prov_id"]
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Province ID is required")
		return
	}

	cities, err := h.wilayahClient.GetCities(provinceID)
	if err != nil {
		wilayahErrorResponse(w, err, "cities")
		return
	}
	utils.ResponseJSON(w, http.StatusOK, cities)
}

// GetDistricts returns districts by city ID.
func (h *WilayahHandler) GetDistricts(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	cityID, ok := vars["kota_id"]
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "City ID is required")
		return
	}

	districts, err := h.wilayahClient.GetDistricts(cityID)
	if err != nil {
		wilayahErrorResponse(w, err, "districts")
		return
	}
	utils.ResponseJSON(w, http.StatusOK, districts)
}

// GetVillages returns villages by district ID.
func (h *WilayahHandler) GetVillages(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	districtID, ok := vars["kec_id"]
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "District ID is required")
		return
	}

	villages, err := h.wilayahClient.GetVillages(districtID)
	if err != nil {
		wilayahErrorResponse(w, err, "villages")
		return
	}
	utils.ResponseJSON(w, http.StatusOK, villages)
}

