package httputil

/*
GM 后台请求令牌校验器抽象接口（由 AuthService 实现）
*/
type Authenticator interface {
	Authenticate(bearerToken string) (*AdminPrincipal, error)
}
