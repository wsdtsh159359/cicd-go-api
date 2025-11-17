package controllers

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

type JfrogArtifactoryController struct {
}

// QueryFiles
// @Summary 查询文件
// @Description 查询文件
// @Accept json
// @Produce json
// @Param key query string true "制品库标识"
// @Success 200 {string} string "success"
// @Router  /jfrog/queryFiles [get]
func (jfrog *JfrogArtifactoryController) QueryFiles(c *gin.Context) {
	viper.SetConfigName("jfrog_config.yaml")
	// 设置配置文件的类型
	viper.SetConfigType("yaml")
	// 添加配置文件的路径，指定 conf 目录下寻找
	viper.AddConfigPath("./templates")
	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("fatal error conf file: %w", err))
	}
	key := c.Query("key")
	url := viper.Get(key)
	println(url)
}
