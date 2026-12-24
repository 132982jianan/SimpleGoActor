package httputil

import "net/http"

/*
功能: WithGlobalCORS 为整个 Insight HTTP 路由树注入 API 跨域响应头与 OPTIONS 预检处理
*/
func WithGlobalCORS(nextHandler http.Handler) http.Handler {
	return http.HandlerFunc(func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		if ApplyCORS(responseWriter, httpRequest) {
			return
		}
		nextHandler.ServeHTTP(responseWriter, httpRequest)
	})
}

/*
功能: HandlePublicPost 封装公开 POST JSON 接口（无鉴权，如登录）
*/
func HandlePublicPost[Req any, Resp any](
	handler func(adminContext *AdminContext, requestBody *Req) (Resp, error),
) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		requestBody, err := DecodeJSON[Req](httpRequest)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		adminContext := &AdminContext{
			RemoteIP: ExtractRemoteIP(httpRequest),
			Request:  httpRequest,
		}
		responseData, err := handler(adminContext, requestBody)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		WriteSuccess(responseWriter, responseData)
	}
}

/*
功能: HandleAuthGet 封装需登录鉴权的 GET 接口
*/
func HandleAuthGet[Resp any](
	authenticator Authenticator,
	handler func(adminContext *AdminContext) (Resp, error),
) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		adminContext, err := buildAuthContext(authenticator, httpRequest, false, false)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		responseData, err := handler(adminContext)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		WriteSuccess(responseWriter, responseData)
	}
}

/*
功能: HandleAuthPost 封装需登录鉴权的 POST JSON 接口（如修改个人密码）
*/
func HandleAuthPost[Req any, Resp any](
	authenticator Authenticator,
	handler func(adminContext *AdminContext, requestBody *Req) (Resp, error),
) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		adminContext, err := buildAuthContext(authenticator, httpRequest, false, false)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		requestBody, err := DecodeJSON[Req](httpRequest)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		responseData, err := handler(adminContext, requestBody)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		WriteSuccess(responseWriter, responseData)
	}
}

/*
功能: HandleAuthPostEmpty 封装需登录鉴权的无体 POST 接口（如登出）
*/
func HandleAuthPostEmpty[Resp any](
	authenticator Authenticator,
	handler func(adminContext *AdminContext) (Resp, error),
) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		adminContext, err := buildAuthContext(authenticator, httpRequest, false, false)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		responseData, err := handler(adminContext)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		WriteSuccess(responseWriter, responseData)
	}
}

/*
功能: HandleWriteJSON 封装需写操作权限（operator / super_admin）的必选 JSON 写接口（POST/PUT/DELETE）
*/
func HandleWriteJSON[Req any, Resp any](
	authenticator Authenticator,
	handler func(adminContext *AdminContext, requestBody *Req) (Resp, error),
) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		adminContext, err := buildAuthContext(authenticator, httpRequest, true, false)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		requestBody, err := DecodeJSON[Req](httpRequest)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		responseData, err := handler(adminContext, requestBody)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		WriteSuccess(responseWriter, responseData)
	}
}

/*
功能: HandleWriteOptionalJSON 封装需写操作权限且允许空 Body 的写接口
*/
func HandleWriteOptionalJSON[Req any, Resp any](
	authenticator Authenticator,
	handler func(adminContext *AdminContext, requestBody *Req) (Resp, error),
) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		adminContext, err := buildAuthContext(authenticator, httpRequest, true, false)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		requestBody, err := DecodeOptionalJSON[Req](httpRequest)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		responseData, err := handler(adminContext, requestBody)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		WriteSuccess(responseWriter, responseData)
	}
}

/*
功能: HandleWriteAction 封装需写操作权限（operator / super_admin）的无体写接口（POST/DELETE 等）
*/
func HandleWriteAction[Resp any](
	authenticator Authenticator,
	handler func(adminContext *AdminContext) (Resp, error),
) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		adminContext, err := buildAuthContext(authenticator, httpRequest, true, false)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		responseData, err := handler(adminContext)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		WriteSuccess(responseWriter, responseData)
	}
}

/*
功能: HandleSuperAdminGet 封装仅超级管理员可调用的无体 GET/DELETE 接口
*/
func HandleSuperAdminAction[Resp any](
	authenticator Authenticator,
	handler func(adminContext *AdminContext) (Resp, error),
) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		adminContext, err := buildAuthContext(authenticator, httpRequest, true, true)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		responseData, err := handler(adminContext)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		WriteSuccess(responseWriter, responseData)
	}
}

/*
功能: HandleSuperAdminJSON 封装仅超级管理员可调用的 JSON 请求接口
*/
func HandleSuperAdminJSON[Req any, Resp any](
	authenticator Authenticator,
	handler func(adminContext *AdminContext, requestBody *Req) (Resp, error),
) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		adminContext, err := buildAuthContext(authenticator, httpRequest, true, true)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		requestBody, err := DecodeJSON[Req](httpRequest)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		responseData, err := handler(adminContext, requestBody)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		WriteSuccess(responseWriter, responseData)
	}
}

/*
功能: HandleSuperAdminOptionalJSON 封装仅超级管理员可调用且允许空 Body 的 JSON 接口（如 DELETE 兼容 Query 与 Body）
*/
func HandleSuperAdminOptionalJSON[Req any, Resp any](
	authenticator Authenticator,
	handler func(adminContext *AdminContext, requestBody *Req) (Resp, error),
) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		adminContext, err := buildAuthContext(authenticator, httpRequest, true, true)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		requestBody, err := DecodeOptionalJSON[Req](httpRequest)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		responseData, err := handler(adminContext, requestBody)
		if err != nil {
			WriteError(responseWriter, err)
			return
		}
		WriteSuccess(responseWriter, responseData)
	}
}

/*
功能: buildAuthContext 统一执行 JWT + 会话双重鉴权与角色权限校验并构造 AdminContext
*/
func buildAuthContext(
	authenticator Authenticator,
	httpRequest *http.Request,
	requireWrite bool,
	requireSuperAdmin bool,
) (*AdminContext, error) {
	principal, err := authenticator.Authenticate(ExtractBearerToken(httpRequest))
	if err != nil {
		return nil, err
	}
	if requireSuperAdmin && !principal.IsSuperAdmin() {
		return nil, Forbidden("仅超级管理员可执行此操作")
	}
	if requireWrite && !principal.CanWrite() {
		return nil, Forbidden("当前只读角色禁止执行修改操作")
	}
	return &AdminContext{
		Principal: principal,
		RemoteIP:  ExtractRemoteIP(httpRequest),
		Request:   httpRequest,
	}, nil
}
