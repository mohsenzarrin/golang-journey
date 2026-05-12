package main

import (
	"fmt"
	"net/http"
)

func sayHiHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("transactionId", "192.168.0.01-SDFSA-TR234S-T5D")
	body := "{\"id\":100020}"
	w.Write([]byte(body))
	w.WriteHeader(http.StatusOK)
}

type userInfo struct {
	userId   string
	userName string
}

func validateUserInfo(w http.ResponseWriter, r *http.Request) {
	user := userInfo{r.PathValue("userid"), r.PathValue("username")}
	if user.userId == "" {
		fmt.Println("userid is empty")
	}
	if user.userName == "" {
		fmt.Println("username is empty")
	}
	w.Header().Add("transactionId", "192.168.0.01-SDFSA-TR234S-T5D")
	//body := "{\"userid\":%v , \"username\": \"%v\" }"
	w.Write([]byte(fmt.Sprintf("{\"userid\":%v , \"username\": \"%v\" }", user.userId, user.userName)))
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}

func redirectToHtmlPage(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/static_file/mainpage.html", http.StatusTemporaryRedirect)
}
func checkPageInfo(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("host:%v , uri:%v , query:%v , path:%v , name:%v ",
		r.Host, r.RequestURI, r.URL.RawQuery, r.URL.Path, r.URL.Query().Get("name"))
}
func registerForm(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Redirect(w, r, "/static_file/error_page.html", http.StatusTemporaryRedirect)
	}
	first_name, last_name := r.Form.Get("firstname"), r.Form.Get("lastname")
	http.Redirect(w, r,
		fmt.Sprintf("/static_file/register_result.html?first_name=%v&last_name=%v", first_name, last_name), http.StatusTemporaryRedirect)
}
func main() {
	//handle static pages
	fileServer := http.FileServer(http.Dir("./static_file/"))
	http.Handle("/static_file/", http.StripPrefix("/static_file", fileServer))
	//web services
	http.HandleFunc("POST /hi", sayHiHandler)
	http.HandleFunc("POST /h1/{userid}/{username}", validateUserInfo)
	http.HandleFunc("POST /h2", checkPageInfo)
	http.HandleFunc("POST /user/register", registerForm)
	http.HandleFunc("GET /landing", redirectToHtmlPage)

	//load server
	http.ListenAndServe("localhost:7070", nil)
}
