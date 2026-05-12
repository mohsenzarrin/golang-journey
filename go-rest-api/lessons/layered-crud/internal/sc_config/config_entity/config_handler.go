package config_entity

import (
	"apigateway-management-project/pkg/logger"
	"database/sql"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	_ "github.com/go-chi/chi/v5"
)

type ConfigHandler struct {
	svc ConfigServiceInterface
	log *logger.Logger
}

func NewConfigHandler(svc ConfigServiceInterface, log *logger.Logger) *ConfigHandler {
	return &ConfigHandler{svc: svc, log: log}
}

func (c *ConfigHandler) List(w http.ResponseWriter, r *http.Request) {

}

func (c *ConfigHandler) FindById(w http.ResponseWriter, r *http.Request) {
	configId := chi.URLParam(r, "configid")
	response := ApiRes
	configModels, err := c.svc.FindById(configId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {

		} else {

		}
	}

}
