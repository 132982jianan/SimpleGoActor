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

/*
功能: writeHandledError 识别 HttpError 状态码或回退默认状态码写出统一 JSON 错误响应
*/
func writeHandledError(writer http.ResponseWriter, defaultStatus int, err error) {
	var httpErr *HttpError
	if errors.As(err, &httpErr) && httpErr.StatusCode > 0 {
		WriteError(writer, httpErr.StatusCode, httpErr.Message)
		return
	}
	WriteError(writer, defaultStatus, err.Error())
}

/*
功能: HandleGet 统一封装无参 GET 接口的 CORS、方法校验与 JSON 响应输出
*/
func HandleGet[Resp any](handler func() Resp) http.HandlerFunc {
	return WithCORS(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			WriteError(writer, http.StatusMethodNotAllowed, "仅支持 GET 请求")
			return
		}
		WriteJSON(writer, http.StatusOK, handler())
	})
}

/*
功能: HandleGetQuery 统一封装单查询参数 GET 接口的 CORS、方法校验、Query 提取与 JSON 响应输出
*/
func HandleGetQuery[Resp any](queryKey string, handler func(queryValue string) Resp) http.HandlerFunc {
	return WithCORS(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			WriteError(writer, http.StatusMethodNotAllowed, "仅支持 GET 请求")
			return
		}
		WriteJSON(writer, http.StatusOK, handler(request.URL.Query().Get(queryKey)))
	})
}

/*
功能: HandlePost 统一封装 POST JSON 接口的 CORS、方法校验、请求体解码与错误状态映射
*/
func HandlePost[Req any, Resp any](handler func(request *Req) (Resp, error)) http.HandlerFunc {
	return WithCORS(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			WriteError(writer, http.StatusMethodNotAllowed, "仅支持 POST 请求")
			return
		}
		var reqBody Req
		if err := json.NewDecoder(request.Body).Decode(&reqBody); err != nil {
			WriteError(writer, http.StatusBadRequest, "JSON 参数解析失败")
			return
		}
		resp, err := handler(&reqBody)
		if err != nil {
			writeHandledError(writer, http.StatusInternalServerError, err)
			return
		}
		WriteJSON(writer, http.StatusOK, resp)
	})
}

/*
功能: HandlePostOptional 统一封装允许空 Body 的 POST JSON 接口（空请求体按零值结构体处理）
*/
func HandlePostOptional[Req any, Resp any](handler func(request *Req) (Resp, error)) http.HandlerFunc {
	return WithCORS(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			WriteError(writer, http.StatusMethodNotAllowed, "仅支持 POST 请求")
			return
		}
		var reqBody Req
		if err := json.NewDecoder(request.Body).Decode(&reqBody); err != nil && !errors.Is(err, io.EOF) {
			WriteError(writer, http.StatusBadRequest, "JSON 参数解析失败")
			return
		}
		resp, err := handler(&reqBody)
		if err != nil {
			writeHandledError(writer, http.StatusInternalServerError, err)
			return
		}
		WriteJSON(writer, http.StatusOK, resp)
	})
}
