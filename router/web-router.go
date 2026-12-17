package router

import (
	"bytes"
	"embed"
	"html"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
)

func SetWebRouter(router *gin.Engine, buildFS embed.FS, indexPage []byte) {
	router.Use(gzip.Gzip(gzip.DefaultCompression))
	router.Use(middleware.GlobalWebRateLimit())
	router.Use(middleware.Cache())
	// 首页 HTML 由后端输出：把标题和网站图标替换成后台设置的系统名称和 Logo，
	// 首次访问（浏览器还没缓存设置）时标签页也直接显示正确的名称和图标
	router.Use(func(c *gin.Context) {
		if c.Request.Method == http.MethodGet && (c.Request.URL.Path == "/" || c.Request.URL.Path == "/index.html") {
			c.Header("Cache-Control", "no-cache")
			c.Data(http.StatusOK, "text/html; charset=utf-8", renderIndexPage(indexPage))
			c.Abort()
			return
		}
		c.Next()
	})
	router.Use(static.Serve("/", common.EmbedFolder(buildFS, "web/dist")))
	router.NoRoute(func(c *gin.Context) {
		c.Set(middleware.RouteTagKey, "web")
		if strings.HasPrefix(c.Request.RequestURI, "/v1") || strings.HasPrefix(c.Request.RequestURI, "/api") || strings.HasPrefix(c.Request.RequestURI, "/assets") {
			controller.RelayNotFound(c)
			return
		}
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", renderIndexPage(indexPage))
	})
}

// renderIndexPage 用当前系统名称和 Logo 替换 index.html 里的默认标题与图标
func renderIndexPage(indexPage []byte) []byte {
	page := indexPage
	if name := strings.TrimSpace(common.SystemName); name != "" {
		page = bytes.Replace(page, []byte("<title>New API</title>"),
			[]byte("<title>"+html.EscapeString(name)+"</title>"), 1)
	}
	if logo := strings.TrimSpace(common.Logo); logo != "" {
		page = bytes.Replace(page, []byte(`<link rel="icon" href="/logo.png" />`),
			[]byte(`<link rel="icon" href="`+html.EscapeString(logo)+`" />`), 1)
	}
	return page
}
