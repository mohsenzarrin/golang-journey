package db

import (
	"apigateway-management-project/config"
	"database/sql"
	"fmt"
	"log"

	_ "github.com/sijms/go-ora/v2"
)

const MAX_RETRYIES = 10
const DELAY_BET_RETRY = 30000

func ConnectToOracle(cfg *config.Config) (*sql.DB, error) {
	connectionString := fmt.Sprintf("oracle://APIDBA:%s@172.24.41.130:1521/apigateway", "Api%23%232025")
	//connectionString := fmt.Sprintf("oracle://APIDBA:Api%23%232025@0.0.0.0:1521/apigateway")
	//db, err := sql.Open("oracle", connectionString)
	var (
		db  *sql.DB
		err error
	)
	for i := 0; i < MAX_RETRYIES; i++ {
		db, err = sql.Open("oracle", connectionString)
		if err != nil {
			log.Printf("Attempt(%d) connection to db failed!", i)
		} else if err = db.Ping(); err != nil {
			log.Panic("Database is not ready to get connect")
		} else {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("could not connect to db after %d retry", MAX_RETRYIES)
	}
	db.SetMaxIdleConns(25)
	db.SetMaxIdleConns(10)
	return db, nil
}
