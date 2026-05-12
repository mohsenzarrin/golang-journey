package config_entity

import (
	"apigateway-management-project/pkg/logger"
)

type ConfigServiceInterface interface {
	ListConfig() ([]ConfigModel, error)
	FindById(configId int) (ConfigModel, error)
}

type ConfigService struct {
	repo ConfigRepositoryInterface
	log  *logger.Logger
}

func NewConfigService(repo ConfigRepositoryInterface, log *logger.Logger) ConfigServiceInterface {
	return &ConfigService{repo: repo, log: log}
}

func (svc *ConfigService) ListConfig() ([]ConfigModel, error) {
	return nil, nil
}
func (svc ConfigService) FindById(configId int) (ConfigModel, error) {
	var configModel ConfigModel
	return configModel, nil
}

var _ ConfigServiceInterface = (*ConfigService)(nil)
