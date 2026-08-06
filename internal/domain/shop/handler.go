package shop

import (
	"encoding/json"
	"net/http"
	"rakamin/internal/core/middleware"
	"rakamin/internal/core/utils"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

// TokoHandler handles HTTP requests related to shop (toko) management.
type TokoHandler struct {
	tokoService TokoService
}

// NewTokoHandler creates a new instance of TokoHandler.
func NewTokoHandler(tokoService TokoService) *TokoHandler {
	return &TokoHandler{tokoService: tokoService}
}

// UpdateMyToko updates the authenticated user's own shop.
func (h *TokoHandler) UpdateMyToko(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.CtxUserID).(uint)

	var req UpdateTokoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid body")
		return
	}

	toko, err := h.tokoService.UpdateMyToko(userID, req)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseJSON(w, http.StatusOK, toko)
}

// UpdateTokoByID updates a shop by ID with authorization checks.
func (h *TokoHandler) UpdateTokoByID(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.CtxUserID).(uint)
	vars := mux.Vars(r)
	tokoID, _ := strconv.Atoi(vars["id"])

	var req UpdateTokoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid body")
		return
	}

	toko, err := h.tokoService.UpdateTokoByID(userID, uint(tokoID), req)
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
	utils.ResponseJSON(w, http.StatusOK, toko)
}
