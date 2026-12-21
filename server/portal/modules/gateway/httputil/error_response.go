package httputil

/*
Portal HTTP 接口通用错误响应载荷
*/
type ErrorResponse struct {
	Code    int    `json:"code"`    //HTTP 或业务错误状态码
	Message string `json:"message"` //面向客户端展示的错误提示信息
}
