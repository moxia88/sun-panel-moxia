package router

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sun-panel/global"
	// "sun-panel/router/admin"
	"sun-panel/router/openness"
	"sun-panel/router/panel"
	"sun-panel/router/system"

	"github.com/gin-gonic/gin"
)

// 初始化总路由
func InitRouters(addr string) error {
	router := gin.New()
	router.Use(APILogger(), gin.Recovery(), CacheHeaders(), Gzip())
	rootRouter := router.Group("/")
	routerGroup := rootRouter.Group("api")

	// 接口
	system.Init(routerGroup)
	panel.Init(routerGroup)
	openness.Init(routerGroup)

	// WEB文件服务
	{
		webPath := "./web"
		router.StaticFile("/", webPath+"/index.html")
		router.GET("/assets/*filepath", staticHandler(webPath+"/assets", "/assets"))
		router.HEAD("/assets/*filepath", staticHandler(webPath+"/assets", "/assets"))
		router.GET("/custom/*filepath", staticHandler(webPath+"/custom", "/custom"))
		router.HEAD("/custom/*filepath", staticHandler(webPath+"/custom", "/custom"))
		router.StaticFile("/favicon.ico", webPath+"/favicon.ico")
		router.StaticFile("/favicon.svg", webPath+"/favicon.svg")
	}

	// 上传的文件
	sourcePath := global.Config.GetValueString("base", "source_path")
	// Normalize "./uploads" / "uploads" / "/uploads" to the URL prefix
	// "/uploads"; cutting the first character broke the bare form.
	staticPrefix := "/" + strings.Trim(strings.ReplaceAll(sourcePath, "\\", "/"), "./")
	router.GET(staticPrefix+"/*filepath", staticHandler(sourcePath, staticPrefix))
	router.HEAD(staticPrefix+"/*filepath", staticHandler(sourcePath, staticPrefix))

	global.Logger.Info("Sun-Panel is Started.  Listening and serving HTTP on ", addr)
	return newHTTPServer(addr, router).ListenAndServe()
}

// staticHandler serves files with an explicit 200. gin's router.Static
// pre-sets status 404 on the writer and relies on net/http's implicit 200,
// which breaks when a gzip middleware writes to the underlying writer.
func staticHandler(root, prefix string) gin.HandlerFunc {
	fileServer := http.StripPrefix(prefix, http.FileServer(http.Dir(root)))
	return func(c *gin.Context) {
		file := c.Param("filepath")
		if info, err := os.Stat(filepath.Join(root, filepath.Clean("/"+file))); err != nil || info.IsDir() {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		c.Writer.WriteHeader(http.StatusOK)
		fileServer.ServeHTTP(c.Writer, c.Request)
	}
}
