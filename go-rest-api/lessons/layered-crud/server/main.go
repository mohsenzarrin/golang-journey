package main

import (
	"apigateway-management-project/config"
	"apigateway-management-project/internal/sc_config/config_entity"
	psg "apigateway-management-project/pkg/db"
	"apigateway-management-project/pkg/logger"
	"fmt"
	log2 "log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

func main() {
	var config = config.LoadConfig()

	log := logger.New(config.Environment)
	defer log.Sync()
	oracleDb, err := psg.ConnectToOracle(config)
	if err != nil {
		fmt.Println(err)
		panic("Can not connect to db.")
		return
	}
	defer oracleDb.Close()
	log.Info("Connect to Oracle Db")

	routers := chi.NewRouter()
	/*routeMap := make(map[string]string)
	routeMaps :=     make([],map[string]string,1,1)
	rt:=make(map[string]string)
	rt[""]=""
	routeMaps= append(routeMaps , rt)
	//keyvalueslice := make([] map[string]interface{}, 1, 1)
	routeMap["/api/v1/config_entity/list"] = "GET"
	routeMap["/api/v1/config_entity/register"] = "POST"*/

	configRepo := config_entity.NewConfigRepository(oracleDb)
	configService := config_entity.NewConfigService(configRepo, log)
	configHandler := config_entity.NewConfigHandler(configService, log)

	routers.Route("/api", func(r chi.Router) {
		r.Route("/v1/config", func(r chi.Router) {
			r.Get("/list", configHandler.List)
			//r.Post("/register", nil)
			r.Get("/find", configHandler.FindById)
		})
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", config.Port),
		Handler:      routers,
		WriteTimeout: 30 * time.Second,
		ReadTimeout:  30 * time.Second,
	}
	func() {
		fmt.Printf("Server is going to run on port %d", config.Port)
		if err := srv.ListenAndServe(); err != nil {
			fmt.Printf("Server load failed %s", err)
		}
		fmt.Println("Server is up")
	}()

}
