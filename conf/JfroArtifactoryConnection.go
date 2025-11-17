package conf

import (
	"fmt"
	"github.com/jfrog/jfrog-client-go/artifactory"
	"github.com/jfrog/jfrog-client-go/artifactory/auth"
	"github.com/jfrog/jfrog-client-go/config"
	"github.com/jfrog/jfrog-client-go/utils/log"
	"os"
	"time"
)

func GetByKey(key string) (artifactory.ArtifactoryServicesManager, error) {
	return getJfrogManager("", "", "")
}

func getJfrogManager(url, user, password string) (artifactory.ArtifactoryServicesManager, error) {
	var file *os.File
	log.SetLogger(log.NewLogger(log.INFO, file))
	rtDetails := auth.NewArtifactoryDetails()
	//rtDetails.SetUrl("http://172.17.201.59:8082/artifactory/")
	//rtDetails.SetUser("admin")
	//rtDetails.SetPassword("KDd@41fDLqt*()168")
	rtDetails.SetUrl(url)
	rtDetails.SetUser(user)
	rtDetails.SetPassword(password)

	serviceConfig, err := config.NewConfigBuilder().
		SetServiceDetails(rtDetails).
		// Optionally overwrite the default HTTP timeout, which is set to 30 seconds.
		SetDialTimeout(180 * time.Second).
		// Optionally overwrite the default HTTP retries, which is set to 3.
		SetHttpRetries(8).
		Build()
	if err != nil {
		fmt.Println(err)
	}
	rtManager, err := artifactory.New(serviceConfig)

	ping, err := rtManager.Ping()
	if err != nil {
		log.Error("artifactory connect is %s\n", string(ping))
	}
	return rtManager, err
}
