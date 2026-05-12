package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	//"github.com/gin-gonic/gin"
	validator "github.com/go-playground/validator/v10"
	//"gorm.io/gorm"
	"log"
	conn "p_2/db_connect"
	//"flag"
	"net/http"
	"p_2/common"
	model "p_2/model"
	"time"
	//_ "github.com/go-goracle/go-oracledb"
	//_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	//_ "github.com/mattn/go-oci8"
	//_ "github.com/sijms/go-ora"
)

var (
	//connection *sql.DB
	loc *time.Location
)

type database struct {
	Connection *sql.DB
	//CONNECTION *model.DBModel
}

type application struct {
	AppVersion string
	db         database
	//db         *sql.DB
	//CONNECTION model.DBModel
}

/*
		username character varying(100) COLLATE pg_catalog."default" NOT NULL,
	    fullname character varying(120) COLLATE pg_catalog."default",
	    email character varying(100) COLLATE pg_catalog."default" NOT NULL,
	    address character varying(150) COLLATE pg_catalog."default",
	    gender smallint NOT NULL,
	    lastlogin date,
	    password character varying(100) COLLATE pg_catalog."default" NOT NULL,
	    userstatus bit(1),
*/
type UserInfo struct {
	Id            uint32    `json:"id"`
	UserName      string    `json:"userName" validate:"required,min=10,max=100"`
	FullName      string    `json:"fullName" validate:"required,min=10,max=100"`
	Email         string    `json:"email"  validate:"required" `
	Address       string    `json:"address" validate:"required,max=100"`
	Gender        byte      `json:"gender" validate:"required,min=1,max=1"`
	LastLoginDate time.Time `json:"lastLoginDate"`
	Password      string    `json:"password" validate:"required,min=5,max=100"`
	UserStatus    byte      `json:"userStatus" `
}

func (db *database) updateUserInfo(info *UserInfo) error {
	if info.UserName == "" || info.Id == 0 {
		return errors.New("username or id must send for finding a user")
	}
	args := []any{}
	query := `
	update  acc.accountinfo
		SET username=$1, fullname=$2, email=$3, address=$4, gender=$5, lastlogin=$6, password=$7, userstatus=$8
	where id=$9
	`
	args = append(args, &info.UserName, &info.FullName, &info.Email, &info.Address,
		&info.Gender, &info.LastLoginDate, &info.Password, &info.UserStatus, &info.Id)
	if info.UserName != "" {
		query += ` and username = $10`
		args = append(args, &info.UserName)
	}
	log.Print("try to update user info :", query)
	result, err := db.Connection.Exec(query, args...)
	if err != nil {
		return errors.New("can not update user info")
	} else {
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			return errors.New("no records were updated!")
		} else {
			return nil
		}
	}
}
func (db *database) getUserInfoByUserName(username string) (*UserInfo, error) {
	user := new(UserInfo)
	//var user UserInfo
	query := `
	select 
		id, username, fullname, email, address, gender  
	from acc.accountinfo
	where username= $1
	`
	err := db.Connection.QueryRow(query, username).Scan(&user.Id, &user.UserName, &user.FullName, &user.Email,
		&user.Address, &user.Gender)
	if errors.Is(err, sql.ErrNoRows) {
		return user, nil //errors.New("no user info found")
	}
	if err != nil {
		return user, err
	}
	//app.CONNECTION.CONNECTION.Query(\"SELECT * FROM acc.accountinfo WHERE username=\"+\"'\"+username+\"'\", nil)
	//fmt.Sprintf(\"%c%v%c\", "'`, username, `'`))
	/*	userInfo := new(UserInfo)
		if err != nil {
			return userInfo, err
		}
		rows.Scan(&userInfo)*/
	return user, nil
}

func (app *application) UpdateUserInfoService(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var (
		err          error
		errorCode    int
		errorMessage string
		//userInfo     UserInfo
	)
	validate := validator.New()
	decoder := json.NewDecoder(r.Body)
	encoder := json.NewEncoder(w)
	if decoder != nil {
		userInfo := new(UserInfo)
		err = decoder.Decode(userInfo)
		if err == nil {
			err = validate.Struct(userInfo)
			if err == nil {
				err := app.db.updateUserInfo(userInfo)
				if err != nil {
					errorCode = 1001
					errorMessage = "can not update user info" //err.Error()
				} else {
					errorCode = 0
					errorMessage = "Ok!"
				}
			} else {
				errorCode = 1002
				for _, e := range err.(validator.ValidationErrors) {
					errorMessage = " error on validating json " + common.ValidationMessage(e)
					//+ e.StructField() + " , " + e.Tag()
					break
				}
			}
		} else {
			errorCode = 1019
		}
	} else {
		errorCode = 1020
	}
	if errorCode != 0 {
		w.WriteHeader(http.StatusBadRequest)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	customError := model.CustomMessage{errorCode, errorMessage}
	setResult(encoder, customError)
}
func (app *application) RegisterUserService(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var (
		err          error
		errorCode    int
		errorMessage string
		//userInfo     UserInfo
	)
	validate := validator.New()
	decoder := json.NewDecoder(r.Body)
	encoder := json.NewEncoder(w)
	if decoder != nil {
		userInfo := new(UserInfo)
		err = decoder.Decode(userInfo)
		if err == nil {
			err = validate.Struct(userInfo)
			if err == nil {
				u, err := app.db.getUserInfoByUserName(userInfo.UserName)
				if err != nil {
					errorCode, errorMessage = 1014, "can not access to users info"
				} else {
					if u.UserName != "" {
						errorCode, errorMessage = 1015, "username is already exist!"
					} else {
						err = app.db.insertUserInfo(userInfo)
						if err == nil {
							setResult(encoder, userInfo)
							w.WriteHeader(http.StatusOK)
						} else {
							errorCode, errorMessage = 1004, "can not register data"
							fmt.Println(err)
						}
					}
				}
			} else {
				errorCode = 1002
				for _, e := range err.(validator.ValidationErrors) {
					errorMessage = " error on validating | " + common.ValidationMessage(e)
					break
				}
				//errorCode, errorMessage = 1002, "error on validating input json"
			}
		} else {
			errorCode, errorMessage = 1001, "can not decode body"
		}
	} else {
		errorCode, errorMessage = 1000, "can not create decoder"
	}
	if errorCode != 0 {
		setResult(encoder, model.CustomMessage{errorCode, errorMessage})
		w.WriteHeader(http.StatusBadRequest)
	}

}
func setResult(encoder *json.Encoder, object any) {
	err := encoder.Encode(object)
	if err != nil {
		errorCode, errorMessage := 1004, "can not encode data"
		_ = encoder.Encode(model.CustomMessage{errorCode, errorMessage})
	}
}

func init() {
	loc, _ = time.LoadLocation("Asia/Tehran")
	//defer connection.Close()
}

func (app *application) AllUserInfoService(w http.ResponseWriter, r *http.Request) {
	encoder := json.NewEncoder(w)
	w.Header().Set("Content-Type", "application/json")
	users, err := app.db.getAllUsers()
	if err != nil {
		setResult(encoder, model.CustomMessage{ErrorCode: 1001, ErrorMessage: "error"})
		w.WriteHeader(http.StatusBadRequest)
	} else {
		setResult(encoder, users)
		w.WriteHeader(http.StatusOK)
	}
}
func (db *database) getAllUsers() (users *[]UserInfo, err error) {
	allUsers := []UserInfo{}
	args := []any{}
	var user UserInfo
	//query := ``
	rows, err := db.Connection.Query("Select id, username, fullname, email, address, gender,lastlogin,password , userstatus from acc.accountinfo order by id asc", args...)
	defer rows.Close()
	if err != nil {
		return &allUsers, err
	}
	for rows.Next() {
		rows.Scan(&user.Id, &user.UserName, &user.FullName, &user.Email, &user.Address, &user.Gender, &user.LastLoginDate, &user.Password, &user.UserStatus)
		allUsers = append(allUsers, user)
	}
	return &allUsers, nil
}
func (app *application) UserInfoByNameService(w http.ResponseWriter, r *http.Request) {
	userName := r.URL.Query().Get("username")
	w.Header().Set("Content-Type", "application/json")
	enocder := json.NewEncoder(w)
	if userName == "" {
		setResult(enocder, model.CustomMessage{ErrorCode: 1001, ErrorMessage: "user query param not found"})
		w.WriteHeader(http.StatusBadRequest)
	} else {
		//userInfo := new(UserInfo)
		userInfo, err := app.db.getUserInfoByUserName(userName)
		if err != nil {
			setResult(enocder, model.CustomMessage{ErrorCode: 1002, ErrorMessage: "user find occurred with error"})
			w.WriteHeader(http.StatusBadRequest)
		} else if errors.Is(err, sql.ErrNoRows) {
			setResult(enocder, model.CustomMessage{ErrorCode: 1002, ErrorMessage: "user not found error"})
			w.WriteHeader(http.StatusNotFound)
		} else {
			setResult(enocder, userInfo)
			w.WriteHeader(http.StatusOK)
		}
	}

	//return rows.Next()
}
func (db *database) insertUserInfo(user *UserInfo) error {
	args := []any{}
	var lastReturnId uint32 = 0
	args = append(args,
		fmt.Sprint(user.UserName),
		fmt.Sprint(user.FullName),
		fmt.Sprint(user.Email),
		fmt.Sprint(user.Address),
		fmt.Sprint(byte(user.Gender)),
		//fmt.Sprint(time.Now().In(loc)),
		//fmt.Sprint(nil),
		fmt.Sprint(user.Password),
		fmt.Sprint(1),
		time.Now())
	//connectToDatabase()
	//defer connection.Close()
	rows := db.Connection.QueryRow(
		"INSERT INTO acc.accountinfo( username, fullname, email, address, gender, password,userstatus , lastlogin ) "+
			"VALUES ($1,$2, $3, $4, $5, $6, $7 , $8  ) RETURNING id", args...).Scan(&lastReturnId)
	if rows != nil {
		return errors.New("can not insert new record ")
	}
	user.Id = lastReturnId
	return nil
}
func main() {
	mux := http.NewServeMux()
	/*var (
		err error
		db  *sql.DB
	) */
	/*
		connectionString := fmt.Sprintf("host=%s port=%d user=%s "+"password=%s dbname=%s sslmode=disable",
			PSQL_IP, PSQL_PORT, PSQL_USER, PSQL_PASSWORD, PSQL_DBNAME)
		if db, err = sql.Open("postgres", connectionString); err != nil {
			panic("can not connect to db")
		}*/
	//if err = db.Ping(); err != nil {

	//db_model := model.DBModel{Db_go: db}
	//ds := database{CONNECTION: &db_model}
	//fmt.Print(ds.CONNECTION.Db_go.Close())
	connection, err := conn.ConnectToPsgDatabase()
	if err != nil {
		panic("connection is not ready to connect")
	}
	app := &application{
		AppVersion: "1.0.0",
		db:         database{Connection: connection},
	}

	mux.HandleFunc("POST /user/register", app.RegisterUserService)
	mux.HandleFunc("GET /user/find", app.UserInfoByNameService)
	mux.HandleFunc("GET /user/users", app.AllUserInfoService)
	mux.HandleFunc("POST /user/update", app.UpdateUserInfoService)

	http.ListenAndServe("localhost:1010", mux)
}
