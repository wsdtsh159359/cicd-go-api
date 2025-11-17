package main

import (
	"cicd-service/conf"
	_ "cicd-service/docs"
	"cicd-service/middlewares"
	"cicd-service/routers"
	"github.com/gin-gonic/gin"
)

// @title CICD-GO-API
// @version 1.0
// @description go api接口文档
// @termsOfService http://swagger.io/terms/

// @contact.name 高伟(47205)
// @contact.url http://www.swagger.io/support
// @contact.email gao_wei@kingdee.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host 127.0.0.1:8088
// @BasePath
func main() {
	println("开启go服务")
	engine := gin.Default()

	//设置生产模式
	gin.SetMode(gin.ReleaseMode)
	//加载全局异常返回处理hander
	middlewares.Recovery()
	//注册路由
	routers.RegisterRouter(engine)
	//服务注册
	conf.NacosSetup()
	engine.Run(":8088")

}
