package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type users struct {
	id    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var usuarios = []users{
	{id: 1, Name: "roberth", Email: "dsa@gmail.com"},
	{id: 2, Name: "roberth", Email: "addsadsa@gmail.com"},
	{id: 3, Name: "roberth", Email: "third@gmail.com"},
}

func listUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(usuarios)
}

func main() {
	http.HandleFunc("/users", listUsers)
	fmt.Println("heard api	 on http://localhost:8082/users")
	http.ListenAndServe(":8082", nil)
}
