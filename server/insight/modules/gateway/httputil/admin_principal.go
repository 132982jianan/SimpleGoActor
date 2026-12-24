package httputil

const (
	RoleSuperAdmin = "super_admin" //超级管理员角色（可管理 GM 账号与全部运维写操作）
	RoleOperator   = "operator"    //运营操作员角色（可执行日常运维写操作，不可管理 GM 账号）
	RoleViewer     = "viewer"      //只读观察员角色（仅可查看监控、etcd 与日志，禁止写操作）
)

/*
当前已通过 JWT + 数据库会话双重校验的 GM 认证主体
*/
type AdminPrincipal struct {
	Username           string //GM 登录用户名
	Role               string //当前账号角色标识
	UsedBy             string //使用人备注说明
	SessionID          string //本次登录对应的数据库会话 jti
	SessionVersion     int64  //账号会话版本号
	MustChangePassword bool   //是否需要提醒修改初始密码
}

/*
功能: IsSuperAdmin 判断当前认证主体是否为超级管理员
*/
func (adminPrincipal *AdminPrincipal) IsSuperAdmin() bool {
	return adminPrincipal != nil && adminPrincipal.Role == RoleSuperAdmin
}

/*
功能: CanWrite 判断当前认证主体是否具备运维写操作权限（super_admin 或 operator）
*/
func (adminPrincipal *AdminPrincipal) CanWrite() bool {
	if adminPrincipal == nil {
		return false
	}
	return adminPrincipal.Role == RoleSuperAdmin || adminPrincipal.Role == RoleOperator
}
