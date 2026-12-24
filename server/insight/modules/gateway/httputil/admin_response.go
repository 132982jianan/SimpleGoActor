package httputil

import (
	"encoding/json"
	"net/http"
)

const (
	CodeOK                    = 0     //请求处理成功
	CodeBadRequest            = 40000 //请求参数非法
	CodeUnauthorized          = 40100 //未登录或会话已失效
	CodeForbidden             = 40300 //当前角色无操作权限
	CodeNotFound              = 40400 //目标资源不存在
	CodeConflict              = 40900 //资源冲突或违反业务约束
	CodeDangerConfirmRequired = 42800 //核心危险路径操作需要二次确认
	CodeInternalError         = 50000 //服务端内部错误
	CodeServiceUnavailable    = 50300 //下游节点或依赖服务不可用
)

/*
Insight 运维后台统一 HTTP JSON 响应包裹体
*/
type AdminResponse struct {
	Code    int    `json:"code"`           //业务状态码（0=成功，非0=失败）
	Message string `json:"message"`        //结果摘要或错误提示文案
	Data    any    `json:"data,omitempty"` //业务返回载荷数据
}

/*
功能: WriteSuccess 写出成功状态的统一 JSON 响应
*/
func WriteSuccess(responseWriter http.ResponseWriter, data any) {
	writeJSONResponse(responseWriter, http.StatusOK, AdminResponse{
		Code:    CodeOK,
		Message: "ok",
		Data:    data,
	})
}

/*
功能: WriteError 将错误统一映射为带明确业务状态码的 JSON 响应写出
*/
func WriteError(responseWriter http.ResponseWriter, err error) {
	if err == nil {
		WriteSuccess(responseWriter, nil)
		return
	}
	if adminErr, ok := err.(*AdminError); ok {
		writeJSONResponse(responseWriter, adminErr.HTTPStatus, AdminResponse{
			Code:    adminErr.Code,
			Message: adminErr.Message,
		})
		return
	}
	writeJSONResponse(responseWriter, http.StatusInternalServerError, AdminResponse{
		Code:    CodeInternalError,
		Message: err.Error(),
	})
}

/*
功能: writeJSONResponse 统一设置响应头并编码写出 JSON 响应体
*/
func writeJSONResponse(responseWriter http.ResponseWriter, httpStatus int, payload AdminResponse) {
	responseWriter.Header().Set("Content-Type", "application/json; charset=utf-8")
	responseWriter.WriteHeader(httpStatus)
	_ = json.NewEncoder(responseWriter).Encode(payload)
}
