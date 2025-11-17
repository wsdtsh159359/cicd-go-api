package util

import (
	"cicd-service/constant"
	"github.com/tektoncd/pipeline/pkg/apis/pipeline/pod"
	"github.com/tektoncd/pipeline/pkg/apis/pipeline/v1beta1"
	"k8s.io/apimachinery/pkg/util/rand"
	"strings"
)

type RandomStrCommon struct {
}

func (con RandomStrCommon) GetRandString(stringLen int) string {
	var stringArray = []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z",
		"1", "2", "3", "4", "5", "6", "7", "8", "9", "0"}
	str := strings.Builder{}
	for i := 0; i < stringLen; i++ {
		str.WriteString(stringArray[rand.Intn(len(stringArray))])
	}
	return str.String()
}

func GetPipelineRunName(productCode string, runType string) string {
	/*
	  GetPipelineRunName 生成pipelineRun名称
	  productCode 产品编码
	  runType 运行类型
	  keys 自定义参数 !只能放在参数最后面

	  返回值：字符串
	  返回pipelineRun名称
	*/
	var runName strings.Builder
	first := RandomStrCommon{}.GetRandString(1)
	runName.WriteString(productCode)
	runName.WriteString("-")
	runName.WriteString(runType)
	runName.WriteString("-")
	runName.WriteString(first)
	runName.WriteString("-")
	second := RandomStrCommon{}.GetRandString(5)
	runName.WriteString(second)
	return runName.String()
}

type PipelineRunSpecParams struct {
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

func GetPipelineRunSpec(params *PipelineRunSpecParams) v1beta1.PipelineRunSpec {
	runSpec := v1beta1.PipelineRunSpec{}
	runSpec.ServiceAccountName = constant.DEFAULT_SERVICE_ACCOUNT_NAME
	runSpec.PipelineRef = &v1beta1.PipelineRef{Name: params.PipelineRefName}
	runSpec.PodTemplate = &pod.Template{NodeSelector: params.NodeSelector, SchedulerName: params.SchedulerName}
	runSpec.Params = params.RunParams
	runSpec.Workspaces = params.Workspaces
	return runSpec
}
