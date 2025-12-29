package handler

import (
	"encoding/json"
	"net/http"
	"rakamin/internal/middleware"
	"rakamin/internal/service"
	"rakamin/internal/utils"
	"strconv"
)

// TrxHandler handles HTTP requests related to transactions.
type TrxHandler struct {
	trxService service.TrxService
}

// NewTrxHandler creates a new instance of TrxHandler.
func NewTrxHandler(trxService service.TrxService) *TrxHandler {
	return &TrxHandler{trxService: trxService}
}

// Create handles creation of a new transaction (checkout).
// @Summary Buat Transaksi Baru (Checkout)
// @Description Membuat transaksi baru dari item di keranjang.
// @Tags Transactions
// @Accept json
// @Produce json
// @Param transaction body service.TransactionRequest true "Detail transaksi"
// @Security BearerAuth
// @Success 201 {object} entity.Trx
// @Failure 400 {object} map[string]string "Pesan error jika stok kurang atau input salah"
// @Failure 401 {object} map[string]string "Pesan error jika token tidak valid"
// @Failure 500 {object} map[string]string "Pesan error jika terjadi kegagalan internal"
// @Router /api/transactions [post]
func (h *TrxHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID from context")
		return
	}

	var req service.TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.AlamatID == 0 || len(req.CartItems) == 0 {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "alamat_id and cart_items are required")
		return
	}

	trx, err := h.trxService.CreateTransaction(userID, req)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.ResponseJSON(w, http.StatusCreated, trx)
}

// GetMyTransactions retrieves transaction history of the authenticated user.
// @Summary Dapatkan Riwayat Transaksi User
// @Description Mengambil daftar semua transaksi milik user yang sedang login dengan paginasi.
// @Tags Transactions
// @Produce json
// @Param page query int false "Nomor halaman (default: 1)"
// @Param limit query int false "Jumlah item per halaman (default: 10)"
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Daftar transaksi dan total data"
// @Failure 401 {object} map[string]string "Pesan error jika token tidak valid"
// @Failure 500 {object} map[string]string "Pesan error jika terjadi kegagalan internal"
// @Router /api/my-transactions [get]
func (h *TrxHandler) GetMyTransactions(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID from context")
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	transactions, total, err := h.trxService.GetTransactionHistory(userID, page, limit)
	if err != nil {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to fetch transaction history")
		return
	}

	utils.ResponseJSON(w, http.StatusOK, map[string]interface{}{
		"data":  transactions,
		"total": total,
	})
}
