package controllers

import (
	"cicd-service/conf"
	"cicd-service/constant"
	"cicd-service/models"
	"cicd-service/util"
	"github.com/gin-gonic/gin"
	"github.com/tektoncd/pipeline/pkg/apis/pipeline/pod"
	"github.com/tektoncd/pipeline/pkg/apis/pipeline/v1beta1"
	"golang.org/x/net/context"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"log"
	"strconv"
	"time"
)

type DeployController struct {
}

// DeployCiCdGoApi
// @Summary 部署CICD-GO-API应用
// @Description 部署CICD-GO-API应用
// @Accept json
// @Produce json
// @Param branch query string true "分支名称"
// @Success 200 {string} string "success"
// @Router  /deploy/deployCiCdGoApi [get]
func (deploy *DeployController) DeployCiCdGoApi(c *gin.Context) {
	branch := c.Query("branch")
	log.Println("当前请求的分支参数:" + branch)
	pipelineRun := v1beta1.PipelineRun{}
	pipelineRun.APIVersion = constant.API_VERSION
	pipelineRun.Kind = constant.PIPELINE_RUN_KIND
	pipelineRun.Namespace = constant.DEFAULT_NAMESPACE
	pipelineRun.Name = util.GetPipelineRunName("deploy", "app")
	runSpec := getDeployAppSpecConfig("go-app-pipeline", branch)
	pipelineRun.Spec = getDeployPipelineRunSpec(&runSpec)
	client := conf.TektonClient()
	if _, err := client.PipelineRuns("tekton-pipelines").Create(context.Background(), &pipelineRun, metav1.CreateOptions{}); err != nil {
		log.Panic(err)
	}
	models.ReturnSuccess(c, 200, true, "", "ok")
}

func getDeployAppSpecConfig(pipelineName string, branch string) pipelineRunSpecParams {
	var config pipelineRunSpecParams
	config.PipelineRefName = pipelineName
	var nodeLabel = map[string]string{constant.COSMIC_BUILD_NODE_LABEL_KEY: constant.COSMIC_BUILD_NODE_LABEL_VALUE}
	config.SchedulerName = "crane-scheduler"
	config.NodeSelector = nodeLabel
	config.RunParams = getParams(branch)
	config.Workspaces = createGoDeployWorkspace()
	return config
}

func getDeployPipelineRunSpec(params *pipelineRunSpecParams) v1beta1.PipelineRunSpec {
	runSpec := v1beta1.PipelineRunSpec{}
	//runSpec.ServiceAccountName = constant.DEFAULT_SERVICE_ACCOUNT_NAME
	runSpec.PipelineRef = &v1beta1.PipelineRef{Name: params.PipelineRefName}
	runSpec.PodTemplate = &pod.Template{NodeSelector: params.NodeSelector, SchedulerName: params.SchedulerName}
	runSpec.Params = params.RunParams
	runSpec.Workspaces = params.Workspaces
	return runSpec
}

type pipelineRunSpecParams struct {
	/**
	pipelineRefName 引用的pipeline模版名称
	nodeSelector 选择调度节点标签map
	params 参数列表
	Workspaces 工作空间
	*/
	PipelineRefName string
	NodeSelector    map[string]string
	SchedulerName   string
	RunParams       []v1beta1.Param
	Workspaces      []v1beta1.WorkspaceBinding
}

func getParams(branch string) []v1beta1.Param {
	var params []v1beta1.Param
	slice := params[:]
	var paramsMap = make(map[string]string)
	paramsMap["branch"] = branch
	paramsMap["scmUrl"] = "http://gitlab.kingdee.com/cicd/cicd-go-api.git"
	nowTime := strconv.FormatInt(GetCurrentTimestamp(), 10)
	paramsMap["IMAGE"] = "172.17.54.12:1180/devops/cicdgoapi:" + nowTime
	for key, value := range paramsMap {
		//其中n=arr[i]
		paramValue := v1beta1.Param{Name: key, Value: v1beta1.ParamValue{StringVal: value, Type: v1beta1.ParamTypeString}}
		slice = append(slice, paramValue)
	}
	return slice
}

func createGoDeployWorkspace() []v1beta1.WorkspaceBinding {
	var workspace []v1beta1.WorkspaceBinding
	dockerConfig := new(v1beta1.WorkspaceBinding)
	dockerConfig.Name = "dockerconfig"
	svs := new(corev1.SecretVolumeSource)
	svs.SecretName = "dockerconfig"
	dockerConfig.Secret = svs
	workspace = append(workspace, *dockerConfig)
	goPath := new(v1beta1.WorkspaceBinding)
	goPath.Name = "go-path"
	pvc := new(corev1.PersistentVolumeClaimVolumeSource)
	pvc.ClaimName = "go-build-claim"
	goPath.PersistentVolumeClaim = pvc
	workspace = append(workspace, *goPath)
	return workspace
}

// 获取当前Unix时间戳（秒）
func GetCurrentTimestamp() int64 {
	return time.Now().Unix()
}
