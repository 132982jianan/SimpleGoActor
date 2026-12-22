package httputil

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

/*
功能: WithCORS 为 Portal HTTP 路由中间件注入跨域访问（CORS）响应头
*/
func WithCORS(nextHandler http.HandlerFunc) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		responseWriter.Header().Set("Access-Control-Allow-Origin", "*")
		responseWriter.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		responseWriter.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if httpRequest.Method == http.MethodOptions {
			responseWriter.WriteHeader(http.StatusNoContent)
			return
		}
		nextHandler(responseWriter, httpRequest)
	}
}

/*
功能: WriteJSON 将响应结构体序列化为 JSON 并写入 HTTP ResponseWriter
*/
func WriteJSON(responseWriter http.ResponseWriter, statusCode int, payload any) {
	responseWriter.Header().Set("Content-Type", "application/json; charset=utf-8")
	responseWriter.WriteHeader(statusCode)
	_ = json.NewEncoder(responseWriter).Encode(payload)
}

/*
功能: WriteError 以统一 ErrorResponse 结构写入 HTTP 错误响应
*/
func WriteError(responseWriter http.ResponseWriter, statusCode int, message string) {
	WriteJSON(responseWriter, statusCode, ErrorResponse{
		Code:    statusCode,
		Message: message,
	})
}

/*
功能: writeHandledError 识别 HttpError 状态码或回退默认状态码写出统一 JSON 错误响应
*/
func writeHandledError(responseWriter http.ResponseWriter, defaultStatus int, err error) {
	var httpError *HttpError
	if errors.As(err, &httpError) && httpError.StatusCode > 0 {
		WriteError(responseWriter, httpError.StatusCode, httpError.Message)
		return
	}
	WriteError(responseWriter, defaultStatus, err.Error())
}

/*
功能: HandleGet 统一封装无参 GET 接口的 CORS、方法校验与 JSON 响应输出
*/
func HandleGet[Resp any](handler func() Resp) http.HandlerFunc {
	return WithCORS(func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		if httpRequest.Method != http.MethodGet {
			WriteError(responseWriter, http.StatusMethodNotAllowed, "仅支持 GET 请求")
			return
		}
		WriteJSON(responseWriter, http.StatusOK, handler())
	})
}

/*
功能: HandleGetQuery 统一封装单查询参数 GET 接口的 CORS、方法校验、Query 提取与 JSON 响应输出
*/
func HandleGetQuery[Resp any](queryKey string, handler func(queryValue string) Resp) http.HandlerFunc {
	return WithCORS(func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		if httpRequest.Method != http.MethodGet {
			WriteError(responseWriter, http.StatusMethodNotAllowed, "仅支持 GET 请求")
			return
		}
		WriteJSON(responseWriter, http.StatusOK, handler(httpRequest.URL.Query().Get(queryKey)))
	})
}

/*
功能: HandlePost 统一封装 POST JSON 接口的 CORS、方法校验、请求体解码与错误状态映射
*/
func HandlePost[Req any, Resp any](handler func(requestBody *Req) (Resp, error)) http.HandlerFunc {
	return WithCORS(func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		if httpRequest.Method != http.MethodPost {
			WriteError(responseWriter, http.StatusMethodNotAllowed, "仅支持 POST 请求")
			return
		}
		var requestBody Req
		if err := json.NewDecoder(httpRequest.Body).Decode(&requestBody); err != nil {
			WriteError(responseWriter, http.StatusBadRequest, "JSON 参数解析失败")
			return
		}
		responseBody, err := handler(&requestBody)
		if err != nil {
			writeHandledError(responseWriter, http.StatusInternalServerError, err)
			return
		}
		WriteJSON(responseWriter, http.StatusOK, responseBody)
	})
}

/*
功能: HandlePostOptional 统一封装允许空 Body 的 POST JSON 接口（空请求体按零值结构体处理）
*/
func HandlePostOptional[Req any, Resp any](handler func(requestBody *Req) (Resp, error)) http.HandlerFunc {
	return WithCORS(func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		if httpRequest.Method != http.MethodPost {
			WriteError(responseWriter, http.StatusMethodNotAllowed, "仅支持 POST 请求")
			return
		}
		var requestBody Req
		if err := json.NewDecoder(httpRequest.Body).Decode(&requestBody); err != nil && !errors.Is(err, io.EOF) {
			WriteError(responseWriter, http.StatusBadRequest, "JSON 参数解析失败")
			return
		}
		responseBody, err := handler(&requestBody)
		if err != nil {
			writeHandledError(responseWriter, http.StatusInternalServerError, err)
			return
		}
		WriteJSON(responseWriter, http.StatusOK, responseBody)
	})
}
