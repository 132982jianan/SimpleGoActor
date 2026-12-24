package httputil

import "net/http"

/*
Insight 运维后台结构化 HTTP 业务错误
*/
type AdminError struct {
	HTTPStatus int    //HTTP 状态码
	Code       int    //业务错误码
	Message    string //错误描述文案
}

/*
功能: Error 返回可读的错误描述信息
*/
func (adminError *AdminError) Error() string {
	return adminError.Message
}

/*
功能: BadRequest 构造 400 参数非法错误
*/
func BadRequest(message string) *AdminError {
	return &AdminError{HTTPStatus: http.StatusBadRequest, Code: CodeBadRequest, Message: message}
}

/*
功能: Unauthorized 构造 401 未认证或会话过期错误
*/
func Unauthorized(message string) *AdminError {
	return &AdminError{HTTPStatus: http.StatusUnauthorized, Code: CodeUnauthorized, Message: message}
}

/*
功能: Forbidden 构造 403 权限不足错误
*/
func Forbidden(message string) *AdminError {
	return &AdminError{HTTPStatus: http.StatusForbidden, Code: CodeForbidden, Message: message}
}

/*
功能: NotFound 构造 404 目标不存在错误
*/
func NotFound(message string) *AdminError {
	return &AdminError{HTTPStatus: http.StatusNotFound, Code: CodeNotFound, Message: message}
}

/*
功能: Conflict 构造 409 状态或唯一键冲突错误
*/
func Conflict(message string) *AdminError {
	return &AdminError{HTTPStatus: http.StatusConflict, Code: CodeConflict, Message: message}
}

/*
功能: DangerConfirmRequired 构造 428 危险路径操作需二次确认错误
*/
func DangerConfirmRequired(message string) *AdminError {
	return &AdminError{HTTPStatus: http.StatusPreconditionRequired, Code: CodeDangerConfirmRequired, Message: message}
}

/*
功能: ServiceUnavailable 构造 503 下游服务不可用错误
*/
func ServiceUnavailable(message string) *AdminError {
	return &AdminError{HTTPStatus: http.StatusServiceUnavailable, Code: CodeServiceUnavailable, Message: message}
}
