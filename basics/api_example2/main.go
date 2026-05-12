package main

import (
	"encoding/json"
	"net/http"
)

type CustomMessage struct {
	ErrorCode    int    `json:"errorCode"`
	ErrorMessage string `json:"errorMessage"`
}
type myMux struct{}

func (m *myMux) ServHttp(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/handle1":
		handle1(w, r)
	case "/handle2":
		handle2(w, r)
	default:
		notFound(w, r)
	}
}
func notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")
	customeMsg := CustomMessage{ErrorCode: 404, ErrorMessage: "Api not found!"}
	encoder := json.NewEncoder(w)
	encoder.Encode(customeMsg)
}

func handle2(w http.ResponseWriter, r *http.Request) {
	var (
		result    CustomMessage
		errorCode int    = 0
		errorMsg  string = "Ok!"
	)
	w.Header().Add("Content-Type", "application/json")
	encoder := json.NewEncoder(w)
	if encoder != nil {
		errorCode = 1000
		errorMsg = "Problem on prepare request!"
	}
	err := encoder.Encode(result)
	if err != nil {
		errorCode = 1001
		errorMsg = "Problem on write response!"
	}
	result = CustomMessage{ErrorCode: errorCode, ErrorMessage: errorMsg}
	if errorCode != 0 {
		w.WriteHeader(http.StatusBadRequest)
	} else {
		w.WriteHeader(http.StatusOK)
	}
}
func handle1(w http.ResponseWriter, r *http.Request) {
	var (
		result    CustomMessage
		errorCode int    = 0
		errorMsg  string = "Ok!"
	)
	w.Header().Add("Content-Type", "application/json")
	encoder := json.NewEncoder(w)
	if encoder != nil {
		errorCode = 1000
		errorMsg = "Problem on prepare request!"
	}
	err := encoder.Encode(result)
	if err != nil {
		errorCode = 1001
		errorMsg = "Problem on write response!"
	}
	result = CustomMessage{ErrorCode: errorCode, ErrorMessage: errorMsg}
	if errorCode != 0 {
		w.WriteHeader(http.StatusBadRequest)
	} else {
		w.WriteHeader(http.StatusOK)
	}
}
func init() {

}
func main() {
	mux1 := http.NewServeMux()
	mux2 := http.NewServeMux()
	mux1.HandleFunc("GET /handle1", handle1)
	mux2.HandleFunc("GET /handle2", handle2)
	go http.ListenAndServe("localhost:1010", mux1)
	http.ListenAndServe("localhost:1011", mux2)
}
