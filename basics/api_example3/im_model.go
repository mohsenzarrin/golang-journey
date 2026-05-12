package main

import (
	"errors"
	regex "regexp"
)

const OPERATION_FLAG_REGEX string = "^[IU]$"

var operationFlagRegex = regex.MustCompile(OPERATION_FLAG_REGEX)

func (im InputMediatorType) ValidateOperationFlag(flag string) (error, bool) {
	if !operationFlagRegex.MatchString(flag) {
		return errors.New("operation flag value is not validate"), false
	}
	return nil, true
}

func (im InputMediatorType) ValidateInputMediatorElement(operationFlag string, list []InputMediatorElementType) (int, string) {
	errorCode, errorMsg := 0, ""
	for _, item := range list {
		if operationFlag == "I" && len(item.ClientInfo) == 0 {
			errorCode = 11998
			errorMsg = ""
		} else if item.SourceNodeName == "" {
			errorCode, errorMsg = 11991, "نام نود ورودی را وارد نکرده اید"
			break
		} else if item.SourceNodeType == 0 {
			errorCode, errorMsg = 11992, "نوع نود ورودی را مشخص نکرده اید"
			break
		} else if len(item.TargetNodeName) == 0 || item.TargetNodeName == "" {
			errorCode, errorMsg = 11993, "مقدار برای نام نود خروجی را مشخص نکرده اید"
			break
		} else if item.TargetNodeActionType == 0 {
			errorCode, errorMsg = 11994, "مقدار برای نوع عملیات بر روی نود مشخص نیست"
			break
		}
		/*args = append(args, fmt.Sprint(item.SourceNodeType), fmt.Sprint(item.SourceNodeHasValidator), fmt.Sprint(item.TargetNodeName),
		fmt.Sprint(item.TargetNodeType), fmt.Sprint(item.TargetNodeActionType))*/
	}
	return errorCode, errorMsg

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
}
