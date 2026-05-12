package main

/*
go get github.com/go-goracle/go-oracledb
	
*/
/*
type User struct {
    Name  string `validate:"required,min=3,max=50" validateMessage:"Name must be between 3 and 50 characters long"`
    Age   int    `validate:"gte=0,lte=130" validateMessage:"Age must be between 0 and 130"`
    Email string `validate:"required,email" validateMessage:"Invalid email format"`
}
eqcsfield	Field Equals Another Field (relative)
eqfield	Field Equals Another Field
fieldcontains	Check the indicated characters are present in the Field
fieldexcludes	Check the indicated characters are not present in the field
gtcsfield	Field Greater Than Another Relative Field
gtecsfield	Field Greater Than or Equal To Another Relative Field
gtefield	Field Greater Than or Equal To Another Field
gtfield	Field Greater Than Another Field
ltcsfield	Less Than Another Relative Field
ltecsfield	Less Than or Equal To Another Relative Field
ltefield	Less Than or Equal To Another Field
ltfield	Less Than Another Field
necsfield	Field Does Not Equal Another Field (relative)
nefield	Field Does Not Equal Another Field
*/
import (
	"encoding/json"
	"fmt"
	"net/http"
	//"golang.org/x/exp/contraints"
	"github.com/go-playground/validator/v10"
)

type User struct {
	Id        int      `json:"id"`
	UserName  string   `json:"username"`
	Age       uint     `json:"age"`
	Languages []string `json:"languages"` //{"persian","kurdish","turkish","english"}
	Freinds   []User   `json:"freinds"`
}
type User2 struct {
	Id       int    `json:"id" validate:"required,gt=0" validateMessage:"Id is not define"`
	UserName string `json:"username" validate:"required,gt=5" validateMessage:"UserName is not define or is empty"`
	Age      uint   `json:"age" validate:"required,gte=5,lte=77" validateMessage:"Age is not define or value must between 10 , 70 "`
}
type CustomError struct {
	ErrorCode    int    `json:"errorCode"`
	ErrorMessage string `json:"errorMessage"`
}

func handler2(w http.ResponseWriter, r *http.Request) {
	var (
		err            error
		customErrorMsg string
	)
	validate := validator.New()
	w.Header().Add("Content-Type", "application/json")

	if r.Method == "GET" {
		user := User2{Id: 100, UserName: "ahmadi", Age: 49}
		encoder := json.NewEncoder(w)
		err = encoder.Encode(user)
	} else {
		user2 := new(User2)
		//gjson.Validate(nil, nil)
		decoder := json.NewDecoder(r.Body)
		err = decoder.Decode(user2)
		if err == nil { //handle decode error
			err = validate.Struct(user2)
			if err != nil { //handle validate error
				//var ve validator.ValidationErrors
				for _, e := range err.(validator.ValidationErrors) {
					//fieldName := e.Field()
					customErrorMsg = "Error has occurred : " + e.StructField() + " ," + e.Tag() + " , "
					fmt.Println(customErrorMsg)
					break
				}
			}
		}
	}
	if err != nil || customErrorMsg != "" {
		myCustomError := CustomError{ErrorCode: 1000, ErrorMessage: customErrorMsg}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(myCustomError)
	} else {
		//do smth
		myCustomError := CustomError{ErrorCode: 0, ErrorMessage: "Successful message"}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(myCustomError)

	}
}
func handler1(w http.ResponseWriter, r *http.Request) {
	user := User{Id: 1, UserName: "m", Age: 1, Languages: []string{"persian", "turkish"}, Freinds: []User{
		{Id: 2, UserName: "f", Age: 20, Languages: []string{"turkish", "english"}},
		{Id: 3, UserName: "g", Age: 30, Languages: []string{"turkish", "english"}},
	}}
	/*	user2 := User2{
		Id:       1,
		UserName: "mohssen_zarrin",
		Age:      1}*/
	w.Header().Add("Content-Type", "application/json")
	/*	marshal, _ := json.Marshal(user)
		fmt.Println(string(marshal))*/
	encoder := json.NewEncoder(w)
	fmt.Println(user)
	err := encoder.Encode(user)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
	}
	w.WriteHeader(http.StatusOK)

}

func main() {

	http.HandleFunc("POST /sample1", handler1)
	http.HandleFunc("POST /sample2", handler2)
	http.HandleFunc("GET /sample2", handler2)
	http.ListenAndServe("localhost:1010", nil)
}
