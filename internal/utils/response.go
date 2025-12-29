package utils

import (
	"encoding/json"
	"net/http"
)

// SuccessResponse represents a standardized successful JSON response.
type SuccessResponse struct {
	Status string      `json:"status" example:"success"`
	Data   interface{} `json:"data"`
}

// ErrorResponse represents a standardized error JSON response.
type ErrorResponse struct {
	Status  string `json:"status" example:"error"`
	Message string `json:"message"`
}

// ResponseJSON writes a standardized successful JSON response.
func ResponseJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	response := SuccessResponse{
		Status: "success",
		Data:   payload,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if payload != nil {
		json.NewEncoder(w).Encode(response)
	}
}

// ErrorResponseJSON writes a standardized error JSON response.
func ErrorResponseJSON(w http.ResponseWriter, statusCode int, message string) {
	response := ErrorResponse{
		Status:  "error",
		Message: message,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}
