package httputil

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
)

const maxAuditSummaryBytes = 2048 //审计日志请求摘要最大保留字节数

/*
功能: ApplyCORS 设置运维后台 API 通用 CORS 响应头（处理预检 OPTIONS 返回 true）
*/
func ApplyCORS(responseWriter http.ResponseWriter, httpRequest *http.Request) bool {
	responseWriter.Header().Set("Access-Control-Allow-Origin", "*")
	responseWriter.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	responseWriter.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	if httpRequest.Method == http.MethodOptions {
		responseWriter.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

/*
功能: ExtractBearerToken 从 Authorization 请求头中提取 Bearer Token
*/
func ExtractBearerToken(httpRequest *http.Request) string {
	authHeader := strings.TrimSpace(httpRequest.Header.Get("Authorization"))
	if len(authHeader) < 7 || !strings.EqualFold(authHeader[:7], "Bearer ") {
		return ""
	}
	return strings.TrimSpace(authHeader[7:])
}

/*
功能: ExtractRemoteIP 提取请求来源客户端 IP（优先 X-Forwarded-For / X-Real-IP）
*/
func ExtractRemoteIP(httpRequest *http.Request) string {
	if forwarded := strings.TrimSpace(httpRequest.Header.Get("X-Forwarded-For")); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		if len(parts) > 0 && strings.TrimSpace(parts[0]) != "" {
			return strings.TrimSpace(parts[0])
		}
	}
	if realIP := strings.TrimSpace(httpRequest.Header.Get("X-Real-IP")); realIP != "" {
		return realIP
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(httpRequest.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(httpRequest.RemoteAddr)
}

/*
功能: DecodeJSON 解析必选 JSON 请求体
*/
func DecodeJSON[Req any](httpRequest *http.Request) (*Req, error) {
	var requestBody Req
	decoder := json.NewDecoder(httpRequest.Body)
	if err := decoder.Decode(&requestBody); err != nil {
		return nil, BadRequest("invalid json body: " + err.Error())
	}
	return &requestBody, nil
}

/*
功能: DecodeOptionalJSON 解析可选 JSON 请求体（空请求体时返回零值结构体）
*/
func DecodeOptionalJSON[Req any](httpRequest *http.Request) (*Req, error) {
	var requestBody Req
	if httpRequest.Body == nil {
		return &requestBody, nil
	}
	err := json.NewDecoder(httpRequest.Body).Decode(&requestBody)
	if err != nil && err != io.EOF {
		return nil, BadRequest("invalid json body: " + err.Error())
	}
	return &requestBody, nil
}

/*
功能: QueryInt 读取 URL 查询参数整型值（为空或非法时返回默认值）
*/
func QueryInt(httpRequest *http.Request, paramName string, defaultValue int) int {
	rawValue := strings.TrimSpace(httpRequest.URL.Query().Get(paramName))
	if rawValue == "" {
		return defaultValue
	}
	parsed, err := strconv.Atoi(rawValue)
	if err != nil {
		return defaultValue
	}
	return parsed
}

/*
功能: QueryInt64 读取 URL 查询参数 64 位整型值（为空或非法时返回默认值）
*/
func QueryInt64(httpRequest *http.Request, paramName string, defaultValue int64) int64 {
	rawValue := strings.TrimSpace(httpRequest.URL.Query().Get(paramName))
	if rawValue == "" {
		return defaultValue
	}
	parsed, err := strconv.ParseInt(rawValue, 10, 64)
	if err != nil {
		return defaultValue
	}
	return parsed
}

/*
功能: TruncateSummary 将审计摘要文本截断至安全上限长度，避免超大载荷撑爆日志集合
*/
func TruncateSummary(rawSummary string) string {
	trimmed := strings.TrimSpace(rawSummary)
	if len(trimmed) <= maxAuditSummaryBytes {
		return trimmed
	}
	return trimmed[:maxAuditSummaryBytes] + "...(truncated)"
}
