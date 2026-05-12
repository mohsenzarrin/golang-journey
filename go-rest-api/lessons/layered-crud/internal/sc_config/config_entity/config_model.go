package config_entity

type ConfigModel struct {
	ConfigId                                      int    `json:"configId" validate:"required"`
	EnableApiTimeConstraintModule                 int    `json:"enableApiTimeConstraintModule" validate:"required"`
	EnableApiRateConstraintModule                 int    `json:"enableApiRateConstraintModule" validate:"required"`
	CompanyName                                   string `json:"companyName" validate:"required"`
	RouteMicroServiceCircuiteBreakerTimeoutConfig string `json:"routeMicroServiceCircuitBreakerTimeoutConfig" validate:"required"`
	AppVersion                                    string `json:"appVersion"`
	LastJobRun                                    string `json:"LastJobRun"`
}
