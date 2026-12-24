package config

import (
	"fmt"
	"strings"
)

const DataIDInsight = "insight.yml" //Insight 运维后台专属配置文件名

/*
Insight 运维后台专属配置段（静态资源目录、JWT 签名密钥与初始超管密码，冷加载）
*/
type InsightConfig struct {
	AdminDistDir      string `yaml:"admin_dist_dir"`      //前端静态产物 dist 所在目录路径
	JWTSecret         string `yaml:"jwt_secret"`          //GM 后台 JWT HS256 签名密钥
	JWTExpireHours    int    `yaml:"jwt_expire_hours"`    //GM 登录会话有效期（小时）
	InitAdminPassword string `yaml:"init_admin_password"` //首次引导超管 admin 的默认初始密码
}

/*
功能: DataID 返回对应的配置中心 DataID 文件名
*/
func (insightConfig InsightConfig) DataID() string {
	return DataIDInsight
}

/*
功能: ApplyDefaults 在反序列化前填充 Insight 默认配置值
*/
func (insightConfig *InsightConfig) ApplyDefaults() {
	insightConfig.AdminDistDir = "/app/admin_dist"
	insightConfig.JWTSecret = "simplegoactor-insight-dev-secret"
	insightConfig.JWTExpireHours = 24
	insightConfig.InitAdminPassword = "admin123"
}

/*
功能: Validate 校验 Insight 后台配置合法性
*/
func (insightConfig InsightConfig) Validate() error {
	if strings.TrimSpace(insightConfig.AdminDistDir) == "" {
		return fmt.Errorf("insight.yml: admin_dist_dir 不能为空")
	}
	if len(strings.TrimSpace(insightConfig.JWTSecret)) < 8 {
		return fmt.Errorf("insight.yml: jwt_secret 长度不能少于 8 个字符")
	}
	if insightConfig.JWTExpireHours <= 0 || insightConfig.JWTExpireHours > 720 {
		return fmt.Errorf("insight.yml: jwt_expire_hours 必须在 1~720 之间，当前值=%d", insightConfig.JWTExpireHours)
	}
	if len(strings.TrimSpace(insightConfig.InitAdminPassword)) < 6 {
		return fmt.Errorf("insight.yml: init_admin_password 长度不能少于 6 个字符")
	}
	return nil
}
