// 访问接口路由配置
package router

import (
	"admin-go-api/api/controller"
	"admin-go-api/common/config"
	"admin-go-api/middleware"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"net/http"
)

// 初始化路由
func InitRouter() *gin.Engine {
	router := gin.New()
	//跌机恢复
	router.Use(gin.Recovery())
	router.Use(middleware.Cors())
	router.Use(middleware.Logger())
	register(router)
	//把./upload服务器本地路径映射成/static,用户浏览器请求
	router.StaticFS("/static", http.Dir(config.Config.ImageSettings.UploadDir))
	return router
}

// 路由接口
func register(router *gin.Engine) {
	router.GET("/api/captcha", controller.Captcha)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.POST("/api/login", controller.Login)
	router.POST("/api/post/add", controller.CreateSysPost)
	router.GET("/api/post/info", controller.GetSysPostById)
	router.PUT("/api/post/update", controller.UpdateSysPost)
	router.DELETE("/api/post/delete", controller.DeleteSysPostById)
	router.DELETE("/api/post/batch/delete", controller.BatchDeleteSysPost)
	router.PUT("/api/post/updateStatus", controller.UpdateSysPostStatus)
	router.GET("/api/post/list", controller.GetSysPostList)
	router.GET("/api/post/vo/list", controller.QuerySysPostVoList)
}
