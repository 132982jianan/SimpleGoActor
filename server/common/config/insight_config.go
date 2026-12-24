package config

/*
Insight 运维后台专属配置段（静态资源目录、JWT 签名密钥与初始超管密码）
*/
type InsightConfig struct {
	AdminDistDir      string `yaml:"admin_dist_dir"`      //前端静态产物 dist 所在目录路径
	JWTSecret         string `yaml:"jwt_secret"`          //GM 后台 JWT HS256 签名密钥
	JWTExpireHours    int    `yaml:"jwt_expire_hours"`    //GM 登录会话有效期（小时）
	InitAdminPassword string `yaml:"init_admin_password"` //首次引导超管 admin 的默认初始密码
}
