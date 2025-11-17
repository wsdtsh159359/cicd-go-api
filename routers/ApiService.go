package routers

import (
	"cicd-service/controllers"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// RegisterRouter 注册路由
func RegisterRouter(router *gin.Engine) {
	apiService(router)
	swagger(router)
	deployService(router)
	jfrogService(router)
}

func apiService(router *gin.Engine) {
	var group = router.Group("/api")
	{
		con := &controllers.BuildImageController{}
		//动态参数:patchVersion，等同于java中的restfull path
		group.GET("/emePatchRebuildImage", con.EmePatchRebuildImage)
		group.GET("/chooseCosmicVersion", con.ChooseCosmicVersion)
	}

}

func jfrogService(router *gin.Engine) {
	var group = router.Group("/jfrog")
	{
		con := &controllers.JfrogArtifactoryController{}
		//动态参数:patchVersion，等同于java中的restfull path
		group.GET("/queryFiles", con.QueryFiles)
	}

}

func deployService(router *gin.Engine) {
	var group = router.Group("/deploy")
	{
		con := &controllers.DeployController{}
		//动态参数:patchVersion，等同于java中的restfull path
		group.GET("/deployCiCdGoApi", con.DeployCiCdGoApi)

	}
}

func swagger(router *gin.Engine) {
	var group = router.Group("/swagger")
	{
		group.GET("/*any", func(c *gin.Context) {
			ginSwagger.DisablingWrapHandler(swaggerFiles.Handler, "SWAGGER")(c)
		})
	}
}
