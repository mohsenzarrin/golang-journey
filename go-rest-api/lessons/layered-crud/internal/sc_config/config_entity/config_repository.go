package config_entity

import (
	"database/sql"
	"fmt"
)

type ConfigRepositoryInterface interface {
	ListConfig() ([]*ConfigModel, error)
	FindById(configId int) (*ConfigModel, error)
}

type ConfigRepository struct {
	db *sql.DB
}

func NewConfigRepository(db *sql.DB) ConfigRepositoryInterface {
	return &ConfigRepository{db: db}
}

func (c *ConfigRepository) ListConfig() ([]*ConfigModel, error) {
	query :=
		`select 
			CONFIGID,ENABLE_APITIME_CONSTRAINT_MODULE,ENABLE_APIRATE_CONSTRAINT_MODULE,
			COMPANYNAME,ROUTING_MICROSERVICE_CIRCUITBREAKER_TIMEOUT_CONFIG,APPVERSION,LASTCACHEDLOGJOBRUNTIME,
			LASTTIMECACHE    
 from sc_config.tb_config`
	result, err := c.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("Can not load app config %w", err)
	}
	defer result.Close()
	var items []*ConfigModel
	for result.Next() {
		var configModel ConfigModel
		if err := result.Scan(&configModel); err != nil {
			return nil, fmt.Errorf("Error on fetching rows %w", err)
		}
		items = append(items, &configModel)
	}
	return items, nil
}
func (c *ConfigRepository) FindById(configId int) (*ConfigModel, error) {
	var configModel ConfigModel

	return &configModel, nil
}

var _ ConfigRepositoryInterface = (*ConfigRepository)(nil)
