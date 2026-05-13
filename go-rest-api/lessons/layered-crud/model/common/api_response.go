package common

import (
	"encoding/json"
	"net/http"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error"`
	Meta    *Meta       `json:"meta,omitempty"`
}
type Meta struct {
	Total    int `json:"total"`
	PageNo   int `json:"pageNo"`
	PageSize int `json:"PageSize"`
}

func ApiResponse(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.WriteHeader(statusCode)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payload)
}
func ApiResponseWithError(w http.ResponseWriter, statusCode int, msg string) {
	response := APIResponse{
		Success: false,
		Error:   msg,
	}
	ApiResponse(w, statusCode, response)
}
