package config

import "os"

type Config struct {
	Port        string
	Environment string
	Version     string
	ReleaseDate string
	ServiceName string

	DB_UserName string
	DB_Password string
	DB_Host     string
	DB_Port     string
	DB_Name     string
}

func LoadConfig() *Config {
	return &Config{
		Port:        getEnv("port", "4141"),
		Environment: getEnv("env", "development"),
		Version:     getEnv("version", "1.0.0"),
		ReleaseDate: getEnv("published_date", "1405/01/01"),
		ServiceName: getEnv("service_name", "ApiGatewayService"),

		DB_UserName: getEnv("db_username", "APIDBA"),
		DB_Password: getEnv("db_password", "123"),
		DB_Host:     getEnv("db_host", "localhost"),
		DB_Port:     getEnv("db_port", "1521"),
		DB_Name:     getEnv("db_name", "apigateway"),
	}
}

func getEnv(key string, fallbackValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallbackValue
}
