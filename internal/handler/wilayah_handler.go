// Package handler provides HTTP handlers for the application.
package handler

import (
	"net/http"
	"rakamin/internal/utils"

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

// GetProvinces returns all provinces.
// @Summary Get All Provinces
// @Description Fetches a list of all Indonesian provinces.
// @Tags Wilayah
// @Produce json
// @Success 200 {object} utils.SuccessResponse{data=[]utils.Province}
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/provinsi [get]
func (h *WilayahHandler) GetProvinces(w http.ResponseWriter, r *http.Request) {
	provinces, err := h.wilayahClient.GetProvinces()
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to fetch provinces: "+err.Error())
		return
	}
	utils.ResponseJSON(w, http.StatusOK, provinces)
}

// GetCities returns cities by province ID.
// @Summary Get Cities by Province ID
// @Description Fetches a list of cities/regencies for a given province ID.
// @Tags Wilayah
// @Produce json
// @Param prov_id path string true "Province ID"
// @Success 200 {object} utils.SuccessResponse{data=[]utils.City}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/kota/{prov_id} [get]
func (h *WilayahHandler) GetCities(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	provinceID, ok := vars["prov_id"]
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Province ID is required")
		return
	}

	cities, err := h.wilayahClient.GetCities(provinceID)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to fetch cities: "+err.Error())
		return
	}
	utils.ResponseJSON(w, http.StatusOK, cities)
}

// GetDistricts returns districts by city ID.
// @Summary Get Districts by City ID
// @Description Fetches a list of districts for a given city/regency ID.
// @Tags Wilayah
// @Produce json
// @Param kota_id path string true "City ID"
// @Success 200 {object} utils.SuccessResponse{data=[]utils.District}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/kecamatan/{kota_id} [get]
func (h *WilayahHandler) GetDistricts(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	cityID, ok := vars["kota_id"]
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "City ID is required")
		return
	}

	districts, err := h.wilayahClient.GetDistricts(cityID)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to fetch districts: "+err.Error())
		return
	}
	utils.ResponseJSON(w, http.StatusOK, districts)
}

// GetVillages returns villages by district ID.
// @Summary Get Villages by District ID
// @Description Fetches a list of villages for a given district ID.
// @Tags Wilayah
// @Produce json
// @Param kec_id path string true "District ID"
// @Success 200 {object} utils.SuccessResponse{data=[]utils.Village}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/kelurahan/{kec_id} [get]
func (h *WilayahHandler) GetVillages(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	districtID, ok := vars["kec_id"]
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "District ID is required")
		return
	}

	villages, err := h.wilayahClient.GetVillages(districtID)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to fetch villages: "+err.Error())
		return
	}
	utils.ResponseJSON(w, http.StatusOK, villages)
}