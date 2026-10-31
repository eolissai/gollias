package httpx

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Success bool         `json:"success"`
	Code    ResponseCode `json:"code"`
	Data    any          `json:"data"`
}

func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func SendSuccess(w http.ResponseWriter, data any) {
	response := &Response{
		Success: true,
		Code:    SUCCESS,
		Data:    data,
	}

	JSON(w, 200, response)
}

func SendError(w http.ResponseWriter, status int, code ResponseCode, data any) {
	response := &Response{
		Success: false,
		Code:    code,
		Data:    data,
	}
	JSON(w, status, response)
}
