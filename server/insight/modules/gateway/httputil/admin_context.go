package httputil

import "net/http"

/*
运维后台 HTTP 请求上下文（封装已认证主体、来源 IP 与原始查询/路径参数访问能力）
*/
type AdminContext struct {
	Principal *AdminPrincipal //当前通过双重校验的 GM 认证主体（公开接口为 nil）
	RemoteIP  string          //请求来源客户端 IP
	Request   *http.Request   //原始 HTTP 请求句柄（供 Manager 读取 Query/Path 参数）
}

/*
功能: Query 读取 URL 查询字符串参数值
*/
func (adminContext *AdminContext) Query(paramName string) string {
	if adminContext == nil || adminContext.Request == nil {
		return ""
	}
	return adminContext.Request.URL.Query().Get(paramName)
}

/*
功能: QueryInt 读取 URL 整型查询参数（为空或非法时返回默认值）
*/
func (adminContext *AdminContext) QueryInt(paramName string, defaultValue int) int {
	if adminContext == nil || adminContext.Request == nil {
		return defaultValue
	}
	return QueryInt(adminContext.Request, paramName, defaultValue)
}

/*
功能: QueryInt64 读取 URL 64 位整型查询参数（为空或非法时返回默认值）
*/
func (adminContext *AdminContext) QueryInt64(paramName string, defaultValue int64) int64 {
	if adminContext == nil || adminContext.Request == nil {
		return defaultValue
	}
	return QueryInt64(adminContext.Request, paramName, defaultValue)
}

/*
功能: PathParam 读取 Go 1.22+ ServeMux 路径占位参数值
*/
func (adminContext *AdminContext) PathParam(paramName string) string {
	if adminContext == nil || adminContext.Request == nil {
		return ""
	}
	return adminContext.Request.PathValue(paramName)
}
