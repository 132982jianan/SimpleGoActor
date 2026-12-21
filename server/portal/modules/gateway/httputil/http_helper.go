package httputil

import (
	"encoding/json"
	"net/http"
)

/*
功能: WithCORS 为 Portal HTTP 路由中间件注入跨域访问（CORS）响应头
*/
func WithCORS(nextHandler http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Access-Control-Allow-Origin", "*")
		writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if request.Method == http.MethodOptions {
			writer.WriteHeader(http.StatusNoContent)
			return
		}
		nextHandler(writer, request)
	}
}

/*
功能: WriteJSON 将响应结构体序列化为 JSON 并写入 HTTP ResponseWriter
*/
func WriteJSON(writer http.ResponseWriter, statusCode int, payload any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(statusCode)
	_ = json.NewEncoder(writer).Encode(payload)
}

/*
功能: WriteError 以统一 ErrorResponse 结构写入 HTTP 错误响应
*/
func WriteError(writer http.ResponseWriter, statusCode int, message string) {
	WriteJSON(writer, statusCode, ErrorResponse{
		Code:    statusCode,
		Message: message,
	})
}
