package conf

import (
	"fmt"
	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/clients/config_client"
	"github.com/nacos-group/nacos-sdk-go/clients/naming_client"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
	"github.com/nacos-group/nacos-sdk-go/vo"
	"gopkg.in/yaml.v3"
	"log"
	"net"
	"strings"
)

var NamingClient naming_client.INamingClient
var ConfigClient config_client.IConfigClient
var ServiceName = "cicd-go-api"

func NacosSetup() {
	//服务端配置
	sc := []constant.ServerConfig{
		*constant.NewServerConfig("172.17.52.97", 30048, constant.WithContextPath("/nacos")),
	}
	//客户端配置
	cc := *constant.NewClientConfig(
		constant.WithNamespaceId("gw-dev"),
		constant.WithTimeoutMs(5000),
		constant.WithNotLoadCacheAtStart(true),
		//constant.WithLogDir("/tmp/nacos/log"),
		//constant.WithCacheDir("/tmp/nacos/cache"),
		constant.WithUsername("nacos"),
		constant.WithPassword("nacos"),
	)
	client, _ := clients.NewNamingClient(
		vo.NacosClientParam{
			ClientConfig:  &cc,
			ServerConfigs: sc,
		},
	)

	configClient, _ := clients.NewConfigClient(
		vo.NacosClientParam{
			ClientConfig:  &cc,
			ServerConfigs: sc,
		},
	)

	ConfigClient = configClient
	NamingClient = client

	// 注册服务
	registerServiceInstance(client, vo.RegisterInstanceParam{
		Ip:          getHostIp(),
		Port:        8088,
		ServiceName: ServiceName,
		Weight:      10,
		Enable:      true,
		Healthy:     true,
		Ephemeral:   true,
	})

}

// 注册服务
func registerServiceInstance(nacosClient naming_client.INamingClient, param vo.RegisterInstanceParam) {
	success, err := nacosClient.RegisterInstance(param)
	if !success || err != nil {
		panic("注册服务实例失败")
	}
}

// 获取本机ip地址
func getHostIp() string {
	conn, err := net.Dial("udp", "8.8.8.8:53")
	if err != nil {
		fmt.Println("get current host ip err: ", err)
		return ""
	}
	addr := conn.LocalAddr().(*net.UDPAddr)
	ip := strings.Split(addr.String(), ":")[0]
	return ip
}

// GetSpecifiedConfig 获取指定的配置
func GetSpecifiedConfig(param string) string {
	config, _ := ConfigClient.GetConfig(vo.ConfigParam{
		DataId: ServiceName + ".yaml",
		Group:  "DEFAULT_GROUP",
	})
	// 解析YAML数据
	var data map[string]interface{}
	err := yaml.Unmarshal([]byte(config), &data)
	if err != nil {
		log.Println("error unmarshalling YAML", err)
	}
	return getValue(data, param)
}

func getValue(data map[string]interface{}, keyPath string) string {
	keys := strings.Split(keyPath, ".")
	var value interface{} = data
	for _, key := range keys {
		if v, ok := value.(map[string]interface{}); ok {
			value = v[key]
		} else {
			return ""
		}
	}
	if v, ok := value.(string); ok {
		return v
	}
	return fmt.Sprintf("%v", value)
}
