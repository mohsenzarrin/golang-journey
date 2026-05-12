package model

import (
	"database/sql"
	_ "encoding/json"
	"fmt"

	_ "github.com/go-playground/validator/v10"
)

type DBModel struct {
	Db_go *sql.DB
}

type CustomMessage struct {
	ErrorCode    int    `json:"errorCode"`
	ErrorMessage string `json:"errorMessage"`
}

type SqlCustomError struct {
	ErrorCode    int
	ErrorMessage string
}

func (se *SqlCustomError) Error() string {
	return fmt.Sprintf("%v - %v ", se.ErrorMessage, se.ErrorCode)
}

/*
func (im InputMediatorType) validateOperationFlag(flag string) (error,bool) {
	if flag==""{
		return errors.New("operation flag is empty"),false
	}

}

type InputMediatorType struct {
	OperationFlag               string `json:"operationFlag" validate:"required,min=1,max=1"`
	ApiId                       uint32 `validate:"required"`
	InputMediatorElementDtoList []InputMediatorElementType
}

type InputMediatorElementClientInfoType struct {
	ClientId uint32 `validate:"required"`
	Status   byte   `validate:"required"`
}
type InputMediatorElementType struct {
	MediatorTitle                                string `validate:"required"`
	MediatorId                                   uint32 `validate:"required"`
	ClientInfo                                   []InputMediatorElementClientInfoType
	InputJsonTest                                string
	OutputJsonTest                               string
	SourceNodeName                               string `validate:"required"`
	SourceNodeType                               byte   `validate:"required"`
	SourceNodeShouldDecode                       byte   `validate:"required"`
	SourceNodeHasValidator                       byte   `validate:"required"`
	SourceNodeValidatorComparatorValue           string
	SourceNodeValidatorOperand                   byte
	TargetNodeName                               string `validate:"required"`
	TargetNodeType                               byte   `validate:"required"`
	TargetNodePrefixValue                        string
	TargetNodeSuffixValue                        string
	TargetNodeActionType                         byte `validate:"required"`
	TargetNodeMappingValue                       string
	TargetNodeCalculationScript                  string
	TargetNodeEncode                             byte `validate:"required"`
	TargetNodeCalledApiId                        uint32
	TargetNodeExtraValueNodePath                 string
	ParticipateTargetNodeAsForwardEndpointDetail byte `validate:"required"`
}*/
