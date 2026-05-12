package config_entity

import (
	"apigateway-management-project/pkg/logger"
)

type ConfigServiceInterface interface {
	ListConfig() ([]*ConfigModel, error)
	FindById(configId string) (*ConfigModel, error)
}

type ConfigService struct {
	repo ConfigRepositoryInterface
	log  *logger.Logger
}

func NewConfigService(repo ConfigRepositoryInterface, log *logger.Logger) ConfigServiceInterface {
	return &ConfigService{repo: repo, log: log}
}

func (svc *ConfigService) ListConfig() ([]*ConfigModel, error) {
	configModels, err := svc.repo.ListConfig()
	if err != nil {
		return nil, err
	}
	return configModels, nil
}
func (svc ConfigService) FindById(configId string) (*ConfigModel, error) {
	configModel, err := svc.repo.FindById(configId)
	if err != nil {
		return nil, err
	}
	return configModel, nil
}

var _ ConfigServiceInterface = (*ConfigService)(nil)
