package db_connect

import (
	"database/sql"
	"fmt"

	_ "github.com/sijms/go-ora/v2"
)

const (
	PSQL_DBNAME   = "go_db"
	PSQL_IP       = "192.168.160.40"
	PSQL_PORT     = 5432
	PSQL_USER     = "user1"
	PSQL_PASSWORD = "s3cr3tpa$$w0rd"
)
const (
	OCL_DBNAME   = "apigateway"
	OCL_USERNAME = "APIDBA"
	OCL_PASSWORD = "Api##2025"
	OCL_HOST     = "172.24.41.130"
)

func ConnectToPsgDatabase() (*sql.DB, error) {
	connectionString := fmt.Sprintf("host=%s port=%d user=%s "+"password=%s dbname=%s sslmode=disable",
		PSQL_IP, PSQL_PORT, PSQL_USER, PSQL_PASSWORD, PSQL_DBNAME)
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		panic("can not connect to db")
	}
	if err = db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}

func ConnectToOracleDatabase() (*sql.DB, error) {
	connectionString := fmt.Sprintf("oracle://APIDBA:%s@172.24.41.130:1521/apigateway", "Api%23%232025")
	db, err := sql.Open("oracle", connectionString)
	if err != nil {
		panic("can not connect to db")
	}
	if err = db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
