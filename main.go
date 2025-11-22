package main

import (
	"fmt"
	"net/http"
	"time"

)


type Login struct{
	HashedPassword string
	SessionTOken string
	CSRFToken string
}

///key is username
var users = map[string]Login{}


func main() {
    fmt.Println("Hello, Go Project!")
	http.HandleFunc("/register", register)
	http.HandleFunc("/login", login)
	http.HandleFunc("/logout", logout)
	http.HandleFunc("/protected", protected)
	http.ListenAndServe(":8080", nil);

}

func register(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		er := http.StatusMethodNotAllowed;
		http.Error(w, "Invalid Method", er);
		return;
	}

	// Implement registration logic here

	username := r.FormValue("username");
	password := r.FormValue("password");

	if(len(username)<8) || len(password)<8{
		er:= http.StatusNotAcceptable;
		http.Error(w, "Invalid username or password", er);
		return;
	}

	if _, ok := users[username]; ok{
		er:= http.StatusConflict;
		http.Error(w, "username already Exists", er);
	}

	hashedPassword, _ := hashPassWord((password));
	users[username] = Login{
		HashedPassword: hashedPassword,
	}

	fmt.Fprintln(w, "user registered successfully");
}


func login(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		er := http.StatusMethodNotAllowed
		http.Error(w, "Invalid Method", er)
	}
}
func logout(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		er := http.StatusMethodNotAllowed
		http.Error(w, "Invalid Method", er)
	}
}
func protected(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		er := http.StatusMethodNotAllowed
		http.Error(w, "Invalid Method", er)
		return;
	}

}