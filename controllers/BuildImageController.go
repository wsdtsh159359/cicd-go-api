package controllers

import (
	"cicd-service/conf"
	"cicd-service/constant"
	"cicd-service/models"
	"cicd-service/util"
	"github.com/gin-gonic/gin"
	"github.com/tektoncd/pipeline/pkg/apis/pipeline/v1beta1"
	"golang.org/x/net/context"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"log"
)

type BuildImageController struct {
}

// EmePatchRebuildImage
// @Summary 紧急补丁重构镜像
// @Description 紧急补丁重构镜像
// @Accept json
// @Produce json
// @Success 200 {string} string "success"
// @Router  /api/emePatchRebuildImage [get]
func (cosmic *BuildImageController) EmePatchRebuildImage(c *gin.Context) {
	log.Println("紧急补丁重构星瀚构建镜像")
	//从nacos配置文件中获取当前苍穹稳定版本
	value := conf.GetSpecifiedConfig("currentPatchVersion")
	pipelineRun := v1beta1.PipelineRun{}
	pipelineRun.APIVersion = constant.API_VERSION
	pipelineRun.Kind = constant.PIPELINE_RUN_KIND
	pipelineRun.Namespace = constant.DEFAULT_NAMESPACE
	pipelineRun.Name = util.GetPipelineRunName("cosmic", "image")
	runSpec := getPipelineRunSpecConfig("create-constallation-build-image-pipeline", value)
	pipelineRun.Spec = util.GetPipelineRunSpec(runSpec)
	client := conf.TektonClient()
	if _, err := client.PipelineRuns("tekton-pipelines").Create(context.Background(), &pipelineRun, metav1.CreateOptions{}); err != nil {
		log.Panic(err)
	}
	models.ReturnSuccess(c, 200, true, "", "ok")

}

// ChooseCosmicVersionBuildImage
// @Summary 选择苍穹版本创建构建镜像
// @Description 选择苍穹版本创建构建镜像
// @Accept json
// @Produce json
// @Param cosmicVersion query string true "苍穹版本"
// @Success 200 {string} string "success"
// @Router  /api/chooseCosmicVersion [get]
func (cosmic *BuildImageController) ChooseCosmicVersion(c *gin.Context) {
	log.Println("星瀚选择苍穹版本生成构建镜像")
	cosmicVersion := c.Query("cosmicVersion")
	pipelineRun := v1beta1.PipelineRun{}
	pipelineRun.APIVersion = constant.API_VERSION
	pipelineRun.Kind = constant.PIPELINE_RUN_KIND
	pipelineRun.Namespace = constant.DEFAULT_NAMESPACE
	pipelineRun.Name = util.GetPipelineRunName("constallation", "image")
	runSpec := getPipelineRunSpecConfig("create-constallation-build-image-pipeline", cosmicVersion)
	pipelineRun.Spec = util.GetPipelineRunSpec(runSpec)
	client := conf.TektonClient()
	if _, err := client.PipelineRuns("tekton-pipelines").Create(context.Background(), &pipelineRun, metav1.CreateOptions{}); err != nil {
		log.Panic(err)
	}
	models.ReturnSuccess(c, 200, true, "", "ok")
}

func getPipelineRunSpecConfig(pipelineName string, patchVersion string) *util.PipelineRunSpecParams {
	var config util.PipelineRunSpecParams
	config.PipelineRefName = pipelineName
	var nodeLabel = map[string]string{constant.COSMIC_BUILD_NODE_LABEL_KEY: constant.COSMIC_BUILD_NODE_LABEL_VALUE}
	nodeLabel["schedulerName"] = "crane-scheduler"
	config.NodeSelector = nodeLabel
	config.RunParams = GetParams(patchVersion)
	config.Workspaces = CreateWorkspace()
	return &config
}

func GetParams(currentPatchVersion string) []v1beta1.Param {
	var params []v1beta1.Param
	slice := params[:]
	var paramsMap = make(map[string]string)
	paramsMap["patchVersion"] = currentPatchVersion
	paramsMap["IMAGE"] = "172.17.54.12:1180/devops/build:" + currentPatchVersion
	for key, value := range paramsMap {
		//其中n=arr[i]
		paramValue := v1beta1.Param{Name: key, Value: v1beta1.ParamValue{StringVal: value, Type: v1beta1.ParamTypeString}}
		slice = append(slice, paramValue)
	}
	return slice
}

func CreateWorkspace() []v1beta1.WorkspaceBinding {
	var workspace []v1beta1.WorkspaceBinding
	dockerConfig := new(v1beta1.WorkspaceBinding)
	dockerConfig.Name = "dockerconfig"
	svs := new(corev1.SecretVolumeSource)
	svs.SecretName = "dockerconfig"
	dockerConfig.Secret = svs
	workspace = append(workspace, *dockerConfig)
	return workspace
}
