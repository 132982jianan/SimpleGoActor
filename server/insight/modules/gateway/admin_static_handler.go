package gateway

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

/*
Insight 运维前端 SPA 静态资源托管处理器（对标参考版 AdminFrontendStaticEx.kt，免 Nginx 反代）
*/
type AdminStaticHandler struct {
	distDir string //前端构建产物 dist 所在绝对路径
}

/*
功能: NewAdminStaticHandler 按配置与回退候选路径定位前端静态资源目录并构造托管处理器
*/
func NewAdminStaticHandler(configuredDir string) *AdminStaticHandler {
	resolvedDir := resolveAdminDistDir(configuredDir)
	if resolvedDir != "" {
		slog.Info("insight admin static frontend mounted", "distDir", resolvedDir)
	} else {
		slog.Warn("insight admin static frontend dist not found, only /api/admin/* will be served", "configured", configuredDir)
	}
	return &AdminStaticHandler{distDir: resolvedDir}
}

/*
功能: ServeHTTP 托管静态构建产物，并对非 API 的浏览器导航请求回退返回 index.html 支持 Vue Router history 模式
*/
func (adminStaticHandler *AdminStaticHandler) ServeHTTP(responseWriter http.ResponseWriter, httpRequest *http.Request) {
	// 1. 绝不吞掉未匹配的 /api/ 路径，直接返回 404
	requestPath := httpRequest.URL.Path
	if strings.HasPrefix(requestPath, "/api/") {
		http.NotFound(responseWriter, httpRequest)
		return
	}
	if adminStaticHandler.distDir == "" {
		http.Error(responseWriter, "insight_admin dist not mounted (run server/insight_admin/build.bat)", http.StatusServiceUnavailable)
		return
	}

	// 2. 清理路径并校验相对关系，彻底阻止路径穿越漏洞
	cleanRelPath := strings.TrimPrefix(filepath.Clean("/"+requestPath), string(filepath.Separator))
	if cleanRelPath == "" || cleanRelPath == "." {
		cleanRelPath = "index.html"
	}
	candidatePath := filepath.Join(adminStaticHandler.distDir, cleanRelPath)
	relCheck, relErr := filepath.Rel(adminStaticHandler.distDir, candidatePath)
	if relErr != nil || strings.HasPrefix(relCheck, "..") {
		http.NotFound(responseWriter, httpRequest)
		return
	}

	// 3. 命中真实静态文件时按路径类型设置缓存策略直接返回
	if fileStat, statErr := os.Stat(candidatePath); statErr == nil && !fileStat.IsDir() {
		if strings.HasPrefix(requestPath, "/assets/") {
			responseWriter.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			setNoCacheHeaders(responseWriter)
		}
		http.ServeFile(responseWriter, httpRequest, candidatePath)
		return
	}

	// 4. 浏览器页面导航（Accept 含 text/html）回退 index.html，其余缺失资源返回 404
	if strings.Contains(httpRequest.Header.Get("Accept"), "text/html") {
		indexPath := filepath.Join(adminStaticHandler.distDir, "index.html")
		setNoCacheHeaders(responseWriter)
		http.ServeFile(responseWriter, httpRequest, indexPath)
		return
	}
	http.NotFound(responseWriter, httpRequest)
}

/*
功能: resolveAdminDistDir 按优先级查找包含 index.html 的前端静态产物目录
*/
func resolveAdminDistDir(configuredDir string) string {
	candidates := []string{
		strings.TrimSpace(configuredDir),
		"/app/admin_dist",
		"admin_dist",
		"insight_admin/dist",
		"../insight_admin/dist",
		"../../server/insight_admin/dist",
	}
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		absPath, err := filepath.Abs(candidate)
		if err != nil {
			continue
		}
		indexFile := filepath.Join(absPath, "index.html")
		if info, statErr := os.Stat(indexFile); statErr == nil && !info.IsDir() {
			return absPath
		}
	}
	return ""
}

/*
功能: setNoCacheHeaders 为 SPA 入口页设置禁缓存响应头，保证前端发版后刷新即时生效
*/
func setNoCacheHeaders(responseWriter http.ResponseWriter) {
	responseWriter.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	responseWriter.Header().Set("Pragma", "no-cache")
	responseWriter.Header().Set("Expires", "0")
}
