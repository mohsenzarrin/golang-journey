package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"p_2/common"
	conn "p_2/db_connect"
	"p_2/model"
	"reflect"
	"time"

	validator2 "github.com/go-playground/validator/v10"
)

type appDBConnection struct {
	Connection *sql.DB
}
type application struct {
	appVersion string
	database   appDBConnection
	//database   *sql.DB
}

func getformatedDateTime() string {
	t := time.Now()
	return fmt.Sprintf("%d/%02d/%02d %02d:%02d:%02d",
		t.Year(), t.Month(), t.Day(),
		t.Hour(), t.Minute(), t.Second())
}

func logQueryParams(args ...interface{}) {
	for i, arg := range args {
		log.Printf("param[%d]: value=%v | type= %s | kind=%s \n", i, arg, reflect.TypeOf(arg), reflect.TypeOf(arg).Kind())
	}
}
func (db *appDBConnection) registerInputMediator(inputMediator *InputMediatorType) error {
	lastReturnIdentity := 0
	tx, err := db.Connection.Begin()
	if err != nil {
		return fmt.Errorf("can not open new transaction")
	}
	//row := db.Connection.QueryRow(query, args...).Scan(&lastReturnIdentity)
	for _, item := range inputMediator.InputMediatorElementDtoList {
		args := []any{}
		query := "Insert into SC_GATEWAY.TB_INPUTMEDIATOR\n   (STATUS, RDATE, INPUTJSON, OUTPUTJSON, \n    SOURCENODE_NAME, SOURCENODE_TYPE, SOURCENODE_DECODE, SOURCENODE_HASVALIDATOR, " +
			"TARGETNODE_NAME, TARGETNODE_TYPE, TARGETNODE_ACTIONTYPE, TARGETNODE_CALCULATION_SCRIPT, TARGETNODE_ENCODE, \n    TARGETNODE_CALLED_APIID, " +
			"TARGETNODE_CALLED_API_PARTICIPATE_NODE_AS_ENDPOINTDETAIL, TITLE)\n Values (:1,:2,:3,:4,:5,:6,:7,:8,:9,:10,:11,:12,:13,:14,:15,:16) RETURNING id INTO :17"

		args = append(args, 1, time.Now() /*fmt.Sprint(getformatedDateTime())*/)                                                                                                                     //1,2
		args = append(args, common.NullableString(item.InputJsonTest))                                                                                                                               // ,3
		args = append(args, common.NullableString(item.OutputJsonTest))                                                                                                                              //,4
		args = append(args, item.SourceNodeName, item.SourceNodeType, item.SourceNodeShouldDecode, item.SourceNodeHasValidator, item.TargetNodeName, item.TargetNodeType, item.TargetNodeActionType) //,5,6,7,8,9,10,11
		args = append(args, common.NullableString(item.TargetNodeCalculationScript))                                                                                                                 //,12
		args = append(args, item.TargetNodeEncode)                                                                                                                                                   //,13
		args = append(args, common.NullableInt(item.TargetNodeCalledApiId))                                                                                                                          //,14
		args = append(args, item.ParticipateTargetNodeAsForwardEndpointDetail)                                                                                                                       //,15
		args = append(args, item.MediatorTitle)                                                                                                                                                      //,16
		args = append(args, sql.Out{Dest: &lastReturnIdentity})                                                                                                                                      //,17 out
		//logQueryParams(args)
		if _, err = tx.Exec(query, args...); err != nil {
			tx.Rollback()
			return fmt.Errorf("can not insert record!(%w)", err)
		}
		for _, c := range item.ClientInfo {
			query = `Insert into SC_GATEWAY.TB_INPUTMEDIATOR_DETAIL (INPUTMEDIATORID, CLIENTID, STATUS, APIID) Values (:1, :2, :3, :4) `
			args = []any{}
			args = append(args, lastReturnIdentity, c.ClientId, c.Status, inputMediator.ApiId)
			if _, err = tx.Exec(query, args...); err != nil {
				tx.Rollback()
				return fmt.Errorf("can not insert client info!(%w)", err)
			}
		}

	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("can not commit transaction!.(%w)", err)
	}
	return nil
}

func (app *application) handleRegisterInputMediator(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var inputMediator InputMediatorType
	validator := validator2.New()
	if err := json.NewDecoder(r.Body).Decode(inputMediator); err == nil {
		if err := validator.Struct(inputMediator); err == nil {
			if _, result := inputMediator.ValidateOperationFlag(inputMediator.OperationFlag); result == true {
				if errorCode, _ := inputMediator.ValidateInputMediatorElement(inputMediator.OperationFlag, inputMediator.InputMediatorElementDtoList); errorCode == 0 {
					err = app.database.registerInputMediator(&inputMediator)
					if err != nil {
						common.ResponseWithError(w, 400, 100100, err.Error())
						return
					}
				}
			} else {
				common.ResponseWithError(w, 400, 11977, "can not validate operation flag ")
				return
			}
		} else {
			for _, v := range err.(validator2.ValidationErrors) {
				common.ResponseWithError(w, 400, 90010, common.ValidationMessage(v))
				return
			}
		}
	} else {
		common.ResponseWithError(w, 400, 90011, "can not read json body")
		return
	}
	common.ResponseJson(w, 200, model.CustomMessage{ErrorCode: 0, ErrorMessage: "ok!"})

}
func main() {
	connection, err := conn.ConnectToOracleDatabase()
	defer connection.Close()
	if err != nil {
		panic("can not connect to db")
	}
	app := &application{
		appVersion: "1.0.0",
		database:   appDBConnection{Connection: connection},
		//db: {database: appDBConnection{ database: connection}},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/inputmediator/register", app.handleRegisterInputMediator)
	http.ListenAndServe("localhost:1010", mux)

}
