package conf

import (
	"flag"
	"fmt"
	tektonv1beta1 "github.com/tektoncd/pipeline/pkg/client/clientset/versioned/typed/pipeline/v1beta1"
	"golang.org/x/net/context"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
	"log"
	"path/filepath"
	"runtime"
)

type K8sConfig struct {
}

func NewK8sConfig() *K8sConfig {
	return &K8sConfig{}
}

func getKubeConfig() string {
	var kubeconfig *string
	// home是家目录，如果能取得家目录的值，就可以用来做默认值
	if home := homedir.HomeDir(); home != "" {
		// 如果输入了kubeconfig参数，该参数的值就是kubeconfig文件的绝对路径，
		// 如果没有输入kubeconfig参数，就用默认路径~/.kube/conf
		kubeconfig = flag.String("kubeconfig", filepath.Join(home, ".kube", "config"), "(optional) absolute path to the kubeconfig file")
	} else {
		// 如果取不到当前用户的家目录，就没办法设置kubeconfig的默认目录了，只能从入参中取
		kubeconfig = flag.String("kubeconfig", "", "absolute path to the kubeconfig file")
	}

	flag.Parse()
	return *kubeconfig
}

func TektonClient() *tektonv1beta1.TektonV1beta1Client {
	sysType := runtime.GOOS
	if sysType == "windows" {
		//本地开发
		configPath := "conf/config"
		config, err := clientcmd.BuildConfigFromFlags("", configPath)
		if err != nil {
			log.Fatal(err)
		}
		return tektonv1beta1.NewForConfigOrDie(config)
	} else {
		//部署在测试/生产集群内，无需任何配置
		config, err := clientcmd.BuildConfigFromFlags("", "")
		if err != nil {
			log.Fatal(err)
		}
		return tektonv1beta1.NewForConfigOrDie(config)
	}

}

// 读取kubeconfig 配置文件
func (this *K8sConfig) K8sRestConfig() *rest.Config {
	//kubeConfig, _ := clientcmd.NewDefaultClientConfigLoadingRules().DefaultClientConfig.ClientConfig()
	configPath := "conf/config"
	kubeConfig, err := clientcmd.BuildConfigFromFlags("", configPath)
	if err != nil {
		log.Fatal(err)
	}
	return kubeConfig
}

// 初始化 clientSet
func (this *K8sConfig) InitClient() *kubernetes.Clientset {
	c, err := kubernetes.NewForConfig(this.K8sRestConfig())

	if err != nil {
		log.Fatal(err)
	}

	return c
}

// 初始化 dynamicClient
func (this *K8sConfig) InitDynamicClient() dynamic.Interface {
	c, err := dynamic.NewForConfig(this.K8sRestConfig())

	if err != nil {
		log.Fatal(err)
	}

	return c
}

// 初始化 DiscoveryClient
func (this *K8sConfig) InitDiscoveryClient() *discovery.DiscoveryClient {
	return discovery.NewDiscoveryClient(this.InitClient().RESTClient())
}

func LisPodsInNs(name string) {
	client := NewK8sConfig().InitClient()
	pods, err := client.CoreV1().Pods(name).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	// 表头
	fmt.Printf("命名空间\t 状态\t\t pod名称\n")
	// 每个pod都打印namespace、status.Phase、name三个字段
	for _, d := range pods.Items {
		fmt.Printf("%v\t %v\t %v\n",
			d.Namespace,
			d.Status.Phase,
			d.Name)
	}
}
