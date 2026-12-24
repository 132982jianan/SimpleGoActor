package manager

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/insight/modules/auth/model"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

const (
	superAdminUsername  = "admin" //不可删除的默认超级管理员用户名
	minPasswordLength   = 6       //GM 密码最小长度要求
	defaultExpireHours  = 24      //默认登录会话有效小时数
	defaultJWTSecretKey = "simplegoactor-insight-dev-secret"
)

/*
GM 后台认证、会话吊销与账号生命周期管理器（BCrypt + HS256 JWT + MongoDB 会话双重校验）
*/
type GmAuthManager struct {
	appConfig      *config.AppConfig `inject:""` //读取 JWT 密钥、过期时间与默认超管初始密码配置
	gmAuditManager *GmAuditManager   `inject:""` //记录登录、登出、改密与 GM 用户管理审计日志
}

/*
功能: BootstrapAdmin 在 Insight 启动阶段初始化默认超级管理员账号 admin（已存在则幂等跳过）
*/
func (gmAuthManager *GmAuthManager) BootstrapAdmin() error {
	// 1. 校验用户集合句柄并检测 admin 账号是否已存在
	if mongo.Db.DbGmUser == nil {
		return nil
	}
	existingAdmin, err := mongo.Db.DbGmUser.FindOne(superAdminUsername)
	if err != nil {
		return fmt.Errorf("check bootstrap admin failed: %w", err)
	}
	if existingAdmin != nil {
		return nil
	}

	// 2. 使用配置初始密码生成 BCrypt 哈希并写入默认超管文档
	initPassword := strings.TrimSpace(gmAuthManager.appConfig.Insight.InitAdminPassword)
	if len(initPassword) < minPasswordLength {
		initPassword = "admin123"
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(initPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash bootstrap admin password failed: %w", err)
	}
	nowMillis := time.Now().UnixMilli()
	adminDoc := &db.DbGmUser{
		Username:           superAdminUsername,
		PasswordHash:       string(passwordHash),
		Role:               httputil.RoleSuperAdmin,
		UsedBy:             "系统默认超级管理员",
		SessionVersion:     1,
		MustChangePassword: true,
		Disabled:           false,
		CreatedAt:          nowMillis,
		UpdatedAt:          nowMillis,
	}
	inserted, err := mongo.Db.DbGmUser.Insert(adminDoc)
	if err != nil {
		return fmt.Errorf("insert bootstrap admin failed: %w", err)
	}
	if inserted {
		slog.Info("insight bootstrap super admin initialized", "username", superAdminUsername)
	}
	return nil
}

/*
功能: HandleLogin 校验 GM 账号密码、签发 JWT 与数据库会话并写入登录审计日志
*/
func (gmAuthManager *GmAuthManager) HandleLogin(loginRequest *model.LoginRequest, remoteIP string) (*model.LoginResponse, error) {
	// 1. 校验参数与账号存在性、停用状态及 BCrypt 密码匹配
	username := strings.TrimSpace(loginRequest.Username)
	if username == "" || loginRequest.Password == "" {
		return nil, httputil.BadRequest("用户名和密码不能为空")
	}
	if mongo.Db.DbGmUser == nil || mongo.Db.DbGmSession == nil {
		return nil, httputil.ServiceUnavailable("auth database unavailable")
	}
	userDoc, err := mongo.Db.DbGmUser.FindOne(username)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	if userDoc == nil || bcrypt.CompareHashAndPassword([]byte(userDoc.PasswordHash), []byte(loginRequest.Password)) != nil {
		gmAuthManager.gmAuditManager.RecordAuditLog(username, "auth", "auth.login", username, "login attempt", false, "用户名或密码错误", remoteIP)
		return nil, httputil.Unauthorized("用户名或密码错误")
	}
	if userDoc.Disabled {
		gmAuthManager.gmAuditManager.RecordAuditLog(username, "auth", "auth.login", username, "login attempt", false, "账号已被停用", remoteIP)
		return nil, httputil.Forbidden("该 GM 账号已被停用")
	}

	// 2. 生成会话 jti、签发 HS256 JWT 并持久化至 db_gm_session
	sessionID := generateRandomSessionID()
	nowTime := time.Now()
	expireHours := gmAuthManager.appConfig.Insight.JWTExpireHours
	if expireHours <= 0 {
		expireHours = defaultExpireHours
	}
	expiresAtTime := nowTime.Add(time.Duration(expireHours) * time.Hour)
	claims := httputil.JWTClaims{
		SessionID:      sessionID,
		Username:       userDoc.Username,
		Role:           userDoc.Role,
		SessionVersion: userDoc.SessionVersion,
		IssuedAt:       nowTime.Unix(),
		ExpiresAt:      expiresAtTime.Unix(),
	}
	tokenString, err := httputil.SignHS256Token(claims, gmAuthManager.jwtSecret())
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}

	nowMillis := nowTime.UnixMilli()
	expiresAtMillis := expiresAtTime.UnixMilli()
	sessionDoc := &db.DbGmSession{
		SessionID:      sessionID,
		Username:       userDoc.Username,
		SessionVersion: userDoc.SessionVersion,
		RemoteIP:       remoteIP,
		ExpiresAt:      expiresAtMillis,
		CreatedAt:      nowMillis,
	}
	if err := mongo.Db.DbGmSession.Replace(sessionID, sessionDoc); err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}

	// 3. 更新最近登录时间并记录成功登录审计
	userSchema := mongo.Schema[db.DbGmUser]()
	_, _ = mongo.Db.DbGmUser.UpdateOne(
		mongo.Eq(userSchema, &userSchema.Username, userDoc.Username),
		mongo.Set(mongo.Assign(userSchema, &userSchema.LastLoginAt, nowMillis)),
	)
	userDoc.LastLoginAt = nowMillis
	gmAuthManager.gmAuditManager.RecordAuditLog(userDoc.Username, "auth", "auth.login", userDoc.Username, "login success", true, "ok", remoteIP)

	return &model.LoginResponse{
		Token:     tokenString,
		ExpiresAt: expiresAtMillis,
		User:      toGmUserView(userDoc),
	}, nil
}

/*
功能: Authenticate 执行 JWT 验签 + 数据库会话存在性 + SessionVersion 一致性三重校验
*/
func (gmAuthManager *GmAuthManager) Authenticate(bearerToken string) (*httputil.AdminPrincipal, error) {
	// 1. 校验 JWT 签名与过期时间
	if strings.TrimSpace(bearerToken) == "" {
		return nil, httputil.Unauthorized("未登录或缺少认证令牌")
	}
	claims, err := httputil.VerifyHS256Token(bearerToken, gmAuthManager.jwtSecret())
	if err != nil {
		return nil, httputil.Unauthorized("登录凭证无效或已过期")
	}
	if mongo.Db.DbGmSession == nil || mongo.Db.DbGmUser == nil {
		return nil, httputil.ServiceUnavailable("auth database unavailable")
	}

	// 2. 校验数据库会话存在且未过期
	sessionDoc, err := mongo.Db.DbGmSession.FindOne(claims.SessionID)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	if sessionDoc == nil || sessionDoc.ExpiresAt <= time.Now().UnixMilli() || sessionDoc.Username != claims.Username {
		return nil, httputil.Unauthorized("登录会话已失效，请重新登录")
	}

	// 3. 校验账号未被删除/停用且 SessionVersion 未发生变更
	userDoc, err := mongo.Db.DbGmUser.FindOne(claims.Username)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	if userDoc == nil || userDoc.Disabled || userDoc.SessionVersion != claims.SessionVersion {
		return nil, httputil.Unauthorized("账号状态或密码已变更，请重新登录")
	}

	return &httputil.AdminPrincipal{
		Username:           userDoc.Username,
		Role:               userDoc.Role,
		UsedBy:             userDoc.UsedBy,
		SessionID:          sessionDoc.SessionID,
		SessionVersion:     userDoc.SessionVersion,
		MustChangePassword: userDoc.MustChangePassword,
	}, nil
}

/*
功能: HandleLogout 注销当前登录会话并写入登出审计
*/
func (gmAuthManager *GmAuthManager) HandleLogout(principal *httputil.AdminPrincipal, remoteIP string) error {
	if mongo.Db.DbGmSession != nil && principal.SessionID != "" {
		_, _ = mongo.Db.DbGmSession.DeleteOne(principal.SessionID)
	}
	gmAuthManager.gmAuditManager.RecordAuditLog(principal.Username, "auth", "auth.logout", principal.Username, "logout", true, "ok", remoteIP)
	return nil
}

/*
功能: HandleGetMe 返回当前登录账号的脱敏视图
*/
func (gmAuthManager *GmAuthManager) HandleGetMe(principal *httputil.AdminPrincipal) (*model.GmUserView, error) {
	if mongo.Db.DbGmUser == nil {
		return nil, httputil.ServiceUnavailable("auth database unavailable")
	}
	userDoc, err := mongo.Db.DbGmUser.FindOne(principal.Username)
	if err != nil || userDoc == nil {
		return nil, httputil.Unauthorized("账号不存在")
	}
	view := toGmUserView(userDoc)
	return &view, nil
}

/*
功能: HandleChangePassword 校验旧密码并更新新密码，同时递增 SessionVersion 使全部旧会话失效
*/
func (gmAuthManager *GmAuthManager) HandleChangePassword(
	principal *httputil.AdminPrincipal,
	changePasswordRequest *model.ChangePasswordRequest,
	remoteIP string,
) error {
	// 1. 校验新密码长度与旧密码正确性
	if len(changePasswordRequest.NewPassword) < minPasswordLength {
		return httputil.BadRequest(fmt.Sprintf("新密码长度不能少于 %d 位", minPasswordLength))
	}
	userDoc, err := mongo.Db.DbGmUser.FindOne(principal.Username)
	if err != nil || userDoc == nil {
		return httputil.Unauthorized("账号不存在")
	}
	if bcrypt.CompareHashAndPassword([]byte(userDoc.PasswordHash), []byte(changePasswordRequest.OldPassword)) != nil {
		gmAuthManager.gmAuditManager.RecordAuditLog(principal.Username, "auth", "auth.change_password", principal.Username, "change password", false, "旧密码错误", remoteIP)
		return httputil.BadRequest("旧密码错误")
	}

	// 2. 更新 BCrypt 哈希、清除首次改密标记并递增 SessionVersion
	newHash, err := bcrypt.GenerateFromPassword([]byte(changePasswordRequest.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return httputil.ServiceUnavailable(err.Error())
	}
	nowMillis := time.Now().UnixMilli()
	userSchema := mongo.Schema[db.DbGmUser]()
	_, err = mongo.Db.DbGmUser.UpdateOne(
		mongo.Eq(userSchema, &userSchema.Username, userDoc.Username),
		mongo.CombineUpdates(
			mongo.Set(
				mongo.Assign(userSchema, &userSchema.PasswordHash, string(newHash)),
				mongo.Assign(userSchema, &userSchema.MustChangePassword, false),
				mongo.Assign(userSchema, &userSchema.UpdatedAt, nowMillis),
			),
			mongo.Inc(mongo.Assign(userSchema, &userSchema.SessionVersion, int64(1))),
		),
	)
	if err != nil {
		return httputil.ServiceUnavailable(err.Error())
	}

	// 3. 清理该用户全部旧会话并落库审计
	gmAuthManager.revokeAllUserSessions(userDoc.Username)
	gmAuthManager.gmAuditManager.RecordAuditLog(principal.Username, "auth", "auth.change_password", principal.Username, "password updated", true, "ok", remoteIP)
	return nil
}

/*
功能: HandleListUsers 返回全部 GM 后台账号列表（仅超级管理员可调用）
*/
func (gmAuthManager *GmAuthManager) HandleListUsers() ([]model.GmUserView, error) {
	if mongo.Db.DbGmUser == nil {
		return nil, httputil.ServiceUnavailable("auth database unavailable")
	}
	userSchema := mongo.Schema[db.DbGmUser]()
	docs, err := mongo.Db.DbGmUser.FindMany(mongo.All[db.DbGmUser](), mongo.SortBy(mongo.Asc(userSchema, &userSchema.CreatedAt)), 500)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	views := make([]model.GmUserView, 0, len(docs))
	for _, userDoc := range docs {
		views = append(views, toGmUserView(userDoc))
	}
	return views, nil
}

/*
功能: HandleCreateUser 创建新的 GM 账号并记录审计日志（仅超级管理员可调用）
*/
func (gmAuthManager *GmAuthManager) HandleCreateUser(
	principal *httputil.AdminPrincipal,
	createRequest *model.CreateGmUserRequest,
	remoteIP string,
) (*model.GmUserView, error) {
	// 1. 校验用户名、密码与角色合法性
	username := strings.TrimSpace(createRequest.Username)
	if len(username) < 2 || len(username) > 32 {
		return nil, httputil.BadRequest("用户名长度需在 2~32 个字符之间")
	}
	if len(createRequest.Password) < minPasswordLength {
		return nil, httputil.BadRequest(fmt.Sprintf("密码长度不能少于 %d 位", minPasswordLength))
	}
	role := strings.TrimSpace(createRequest.Role)
	if role == "" {
		role = httputil.RoleOperator
	}
	if role != httputil.RoleSuperAdmin && role != httputil.RoleOperator && role != httputil.RoleViewer {
		return nil, httputil.BadRequest("非法角色，可选：super_admin / operator / viewer")
	}

	// 2. 加密密码并插入 db_gm_user 集合
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(createRequest.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	nowMillis := time.Now().UnixMilli()
	userDoc := &db.DbGmUser{
		Username:           username,
		PasswordHash:       string(passwordHash),
		Role:               role,
		UsedBy:             strings.TrimSpace(createRequest.UsedBy),
		SessionVersion:     1,
		MustChangePassword: true,
		Disabled:           false,
		CreatedAt:          nowMillis,
		UpdatedAt:          nowMillis,
	}
	inserted, err := mongo.Db.DbGmUser.Insert(userDoc)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	if !inserted {
		return nil, httputil.Conflict(fmt.Sprintf("用户名 %s 已存在", username))
	}

	// 3. 记录审计日志并返回脱敏视图
	summary := fmt.Sprintf("role=%s, usedBy=%s", role, userDoc.UsedBy)
	gmAuthManager.gmAuditManager.RecordAuditLog(principal.Username, "user", "user.create", username, summary, true, "ok", remoteIP)
	view := toGmUserView(userDoc)
	return &view, nil
}

/*
功能: HandleResetPassword 超级管理员重置指定 GM 账号密码并吊销其历史会话
*/
func (gmAuthManager *GmAuthManager) HandleResetPassword(
	principal *httputil.AdminPrincipal,
	resetRequest *model.ResetPasswordRequest,
	remoteIP string,
) error {
	username := strings.TrimSpace(resetRequest.Username)
	if username == "" {
		return httputil.BadRequest("目标用户名不能为空")
	}
	if len(resetRequest.NewPassword) < minPasswordLength {
		return httputil.BadRequest(fmt.Sprintf("新密码长度不能少于 %d 位", minPasswordLength))
	}
	existingUser, err := mongo.Db.DbGmUser.FindOne(username)
	if err != nil {
		return httputil.ServiceUnavailable(err.Error())
	}
	if existingUser == nil {
		return httputil.NotFound("目标 GM 用户不存在")
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(resetRequest.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return httputil.ServiceUnavailable(err.Error())
	}
	userSchema := mongo.Schema[db.DbGmUser]()
	_, err = mongo.Db.DbGmUser.UpdateOne(
		mongo.Eq(userSchema, &userSchema.Username, username),
		mongo.CombineUpdates(
			mongo.Set(
				mongo.Assign(userSchema, &userSchema.PasswordHash, string(newHash)),
				mongo.Assign(userSchema, &userSchema.MustChangePassword, true),
				mongo.Assign(userSchema, &userSchema.UpdatedAt, time.Now().UnixMilli()),
			),
			mongo.Inc(mongo.Assign(userSchema, &userSchema.SessionVersion, int64(1))),
		),
	)
	if err != nil {
		return httputil.ServiceUnavailable(err.Error())
	}

	gmAuthManager.revokeAllUserSessions(username)
	gmAuthManager.gmAuditManager.RecordAuditLog(principal.Username, "user", "user.reset_password", username, "admin reset password", true, "ok", remoteIP)
	return nil
}

/*
功能: HandleDeleteUser 删除指定 GM 账号（超级管理员 admin 受保护不可删除）
*/
func (gmAuthManager *GmAuthManager) HandleDeleteUser(
	principal *httputil.AdminPrincipal,
	targetUsername string,
	remoteIP string,
) error {
	username := strings.TrimSpace(targetUsername)
	if username == "" {
		return httputil.BadRequest("目标用户名不能为空")
	}
	if username == superAdminUsername {
		return httputil.Forbidden("默认超级管理员 admin 不可删除")
	}
	if username == principal.Username {
		return httputil.Forbidden("不能删除当前正在登录的账号")
	}
	deletedCount, err := mongo.Db.DbGmUser.DeleteOne(username)
	if err != nil {
		return httputil.ServiceUnavailable(err.Error())
	}
	if deletedCount == 0 {
		return httputil.NotFound("目标 GM 用户不存在")
	}
	gmAuthManager.revokeAllUserSessions(username)
	gmAuthManager.gmAuditManager.RecordAuditLog(principal.Username, "user", "user.delete", username, "delete gm user", true, "ok", remoteIP)
	return nil
}

/*
功能: revokeAllUserSessions 清理指定用户在数据库中的全部在线会话记录
*/
func (gmAuthManager *GmAuthManager) revokeAllUserSessions(username string) {
	if mongo.Db.DbGmSession == nil {
		return
	}
	sessionSchema := mongo.Schema[db.DbGmSession]()
	_, _ = mongo.Db.DbGmSession.DeleteMany(mongo.Eq(sessionSchema, &sessionSchema.Username, username))
}

/*
功能: jwtSecret 返回当前生效的 JWT HS256 签名密钥
*/
func (gmAuthManager *GmAuthManager) jwtSecret() string {
	secret := strings.TrimSpace(gmAuthManager.appConfig.Insight.JWTSecret)
	if secret == "" {
		return defaultJWTSecretKey
	}
	return secret
}

/*
功能: toGmUserView 将数据库用户文档转换为不含密码哈希的脱敏视图
*/
func toGmUserView(userDoc *db.DbGmUser) model.GmUserView {
	return model.GmUserView{
		Username:           userDoc.Username,
		Role:               userDoc.Role,
		UsedBy:             userDoc.UsedBy,
		MustChangePassword: userDoc.MustChangePassword,
		Disabled:           userDoc.Disabled,
		CreatedAt:          userDoc.CreatedAt,
		LastLoginAt:        userDoc.LastLoginAt,
	}
}

/*
功能: generateRandomSessionID 生成 128 位高熵随机十六进制会话 ID
*/
func generateRandomSessionID() string {
	randomBytes := make([]byte, 16)
	_, _ = rand.Read(randomBytes)
	return hex.EncodeToString(randomBytes)
}
