package config_entity

import (
	"apigateway-management-project/model/common"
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
	configModels, err := c.svc.ListConfig()
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			common.ApiResponseWithError(w, http.StatusNotFound, "NotFound Data")
		} else {
			common.ApiResponseWithError(w, http.StatusInternalServerError, "Unknown Error")
		}
	}
	common.ApiResponse(w, http.StatusOK, configModels)
}

func (c *ConfigHandler) FindById(w http.ResponseWriter, r *http.Request) {
	configId := chi.URLParam(r, "configid")
	configModel, err := c.svc.FindById(configId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			common.ApiResponseWithError(w, http.StatusNotFound, "NotFound Data")
		} else {
			common.ApiResponseWithError(w, http.StatusInternalServerError, "Unknown Error")
		}
	}
	common.ApiResponse(w, http.StatusOK, configModel)

}
