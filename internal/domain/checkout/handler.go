package checkout

import (
	"encoding/json"
	"net/http"
	"rakamin/internal/core/middleware"
	"rakamin/internal/core/utils"
	"strconv"
	"time"
)

// TrxHandler handles HTTP requests related to transactions.
type TrxHandler struct {
	trxService TrxService
}

// NewTrxHandler creates a new instance of TrxHandler.
func NewTrxHandler(trxService TrxService) *TrxHandler {
	return &TrxHandler{trxService: trxService}
}

// Create handles creation of a new transaction (checkout).
func (h *TrxHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.CtxUserID).(uint)
	if !ok {
		utils.ErrorResponseJSON(w, http.StatusInternalServerError, "Failed to get user ID from context")
		return
	}

	// [TRX-03] Enforce Idempotency Key
	idempotencyKey := r.Header.Get("X-Idempotency-Key")
	if idempotencyKey == "" {
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "X-Idempotency-Key header is required")
		return
	}

	idempotencyMgr := utils.GetIdempotencyManager()

	// Check if key is already processed or being processed
	if record, exists := idempotencyMgr.GetRecord(idempotencyKey); exists {
		if record.Status == utils.StatusProcessing {
			utils.ErrorResponseJSON(w, http.StatusConflict, "Transaction is being processed")
			return
		}
		if record.Status == utils.StatusCompleted {
			// If already completed, return the cached response (if any) or a generic success
			if record.Response != nil {
				utils.ResponseJSON(w, http.StatusOK, record.Response)
				return
			}
			utils.ErrorResponseJSON(w, http.StatusConflict, "Transaction already completed")
			return
		}
	}

	// Try to lock the key
	if !idempotencyMgr.TryLock(idempotencyKey, 10*time.Second) {
		utils.ErrorResponseJSON(w, http.StatusConflict, "Transaction is being processed")
		return
	}

	var req TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		idempotencyMgr.Unlock(idempotencyKey)
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.AlamatID == 0 || len(req.CartItems) == 0 {
		idempotencyMgr.Unlock(idempotencyKey)
		utils.ErrorResponseJSON(w, http.StatusBadRequest, "alamat_id and cart_items are required")
		return
	}

	trx, err := h.trxService.CreateTransaction(userID, req)
	if err != nil {
		idempotencyMgr.Unlock(idempotencyKey)
		utils.ErrorResponseJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	// Mark as completed for 24 hours
	idempotencyMgr.Complete(idempotencyKey, trx, 24*time.Hour)

	utils.ResponseJSON(w, http.StatusCreated, trx)
}

// GetMyTransactions retrieves transaction history of the authenticated user.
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
