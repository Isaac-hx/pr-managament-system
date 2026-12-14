package response

import (
	"encoding/json"
	"net/http"
)

// Response adalah format standar envelope respons JSON untuk seluruh API.
// Konsistensi envelope mempermudah parsing di sisi client/frontend.
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

// ErrorInfo merepresentasikan rincian error saat request gagal.
type ErrorInfo struct {
	Code    string      `json:"code"`
	Details interface{} `json:"details,omitempty"`
}

// JSON mengirimkan respons JSON dengan status code tertentu.
func JSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

// Success mengirimkan format sukses standar.
func Success(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	JSON(w, statusCode, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error mengirimkan format error standar.
func Error(w http.ResponseWriter, statusCode int, errCode, message string, details interface{}) {
	JSON(w, statusCode, Response{
		Success: false,
		Message: message,
		Error: &ErrorInfo{
			Code:    errCode,
			Details: details,
		},
	})
}
