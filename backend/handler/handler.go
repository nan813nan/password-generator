// Package handler 提供 HTTP 请求处理器。
// 负责解析请求、调用业务逻辑、返回 JSON 响应。
package handler

import (
	"encoding/json"
	"net/http"
	"password-generator/generator"
	"password-generator/strength"
)

// GenerateRequest 密码生成请求的参数。
type GenerateRequest struct {
	Length           int  `json:"length"`
	IncludeUpper     bool `json:"includeUpper"`
	IncludeLower     bool `json:"includeLower"`
	IncludeDigits    bool `json:"includeDigits"`
	IncludeSymbols   bool `json:"includeSymbols"`
	ExcludeAmbiguous bool `json:"excludeAmbiguous"`
}

// GenerateResponse 密码生成请求的响应。
type GenerateResponse struct {
	Password string  `json:"password"`
	Entropy  float64 `json:"entropy"`
}

// StrengthRequest 密码强度检测请求的参数。
type StrengthRequest struct {
	Password string `json:"password"`
}

// StrengthResponse 密码强度检测请求的响应。
type StrengthResponse struct {
	Score       int      `json:"score"`
	Level       string   `json:"level"`
	Entropy     float64  `json:"entropy"`
	Suggestions []string `json:"suggestions"`
}

// ErrorResponse 通用错误响应。
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// HandleGenerate 处理密码生成请求。
// POST /api/generate
func HandleGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}

	var req GenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误: "+err.Error())
		return
	}

	// 验证参数
	if req.Length < 8 {
		req.Length = 8
	}
	if req.Length > 32 {
		req.Length = 32
	}

	// 确保至少选择一种字符类型
	if !req.IncludeUpper && !req.IncludeLower && !req.IncludeDigits && !req.IncludeSymbols {
		req.IncludeLower = true
		req.IncludeUpper = true
		req.IncludeDigits = true
	}

	opts := generator.Options{
		Length:           req.Length,
		IncludeUpper:     req.IncludeUpper,
		IncludeLower:     req.IncludeLower,
		IncludeDigits:    req.IncludeDigits,
		IncludeSymbols:   req.IncludeSymbols,
		ExcludeAmbiguous: req.ExcludeAmbiguous,
	}

	password, entropy := generator.Generate(opts)

	resp := GenerateResponse{
		Password: password,
		Entropy:  entropy,
	}

	writeJSON(w, http.StatusOK, resp)
}

// HandleCheckStrength 处理密码强度检测请求。
// POST /api/check-strength
func HandleCheckStrength(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}

	var req StrengthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误: "+err.Error())
		return
	}

	result := strength.Analyze(req.Password)

	resp := StrengthResponse{
		Score:       result.Score,
		Level:       result.Level,
		Entropy:     result.Entropy,
		Suggestions: result.Suggestions,
	}

	writeJSON(w, http.StatusOK, resp)
}

// writeJSON 写入 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError 写入错误响应。
func writeError(w http.ResponseWriter, status int, message string) {
	resp := ErrorResponse{
		Error:   http.StatusText(status),
		Message: message,
	}
	writeJSON(w, status, resp)
}
