package db

/*
GM 运维后台用户主档（位于 simplegoactor_insight.db_gm_user）
*/
type DbGmUser struct {
	Username           string `bson:"_id"` //GM 登录用户名（超管固定为 admin）
	PasswordHash       string //BCrypt 加盐密码哈希
	Role               string //角色标识（super_admin / operator / viewer）
	UsedBy             string //使用人备注说明
	SessionVersion     int64  //会话版本号（改密或重置密码时自增以吊销全部旧 Token）
	MustChangePassword bool   //首次登录是否提示修改初始密码
	Disabled           bool   //是否已停用该账号
	CreatedAt          int64  //账号创建时间戳（毫秒）
	UpdatedAt          int64  //账号更新时间戳（毫秒）
	LastLoginAt        int64  //最近一次登录时间戳（毫秒）
}
