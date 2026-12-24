package httputil

import "net/http"

/*
携带 HTTP 状态码的业务错误封装，供 Portal Service/Manager 向网关层精准传递错误码
*/
type HttpError struct {
	StatusCode int    //HTTP 响应状态码（如 400、503）
	Message    string //面向客户端展示的错误提示信息
}

/*
功能: Error 实现标准 error 接口并返回错误描述文本
*/
func (httpError *HttpError) Error() string {
	return httpError.Message
}

/*
功能: BadRequest 构造 400 参数非法错误
*/
func BadRequest(message string) error {
	return &HttpError{StatusCode: http.StatusBadRequest, Message: message}
}

/*
功能: Forbidden 构造 403 禁止访问错误
*/
func Forbidden(message string) error {
	return &HttpError{StatusCode: http.StatusForbidden, Message: message}
}

/*
功能: ServiceUnavailable 构造 503 下游服务不可用错误
*/
func ServiceUnavailable(message string) error {
	return &HttpError{StatusCode: http.StatusServiceUnavailable, Message: message}
}
