package config_entity

import (
	"apigateway-management-project/pkg/logger"
	_ "github.com/go-chi/chi/v5"
	"net/http"
)

type ConfigHandler struct {
	svc ConfigServiceInterface
	log *logger.Logger
}

func NewConfigHandler(svc ConfigServiceInterface, log *logger.Logger) *ConfigHandler {
	return &ConfigHandler{svc: svc, log: log}
}

func (h *ConfigHandler) List(w http.ResponseWriter, r *http.Request) {
	
}

func (h *ConfigHandler) FindById(w http.ResponseWriter, r *http.Request) {

}
