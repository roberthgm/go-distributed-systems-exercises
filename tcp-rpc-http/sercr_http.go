package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hi this is my first web server in golang")
	})
	http.ListenAndServe(":8082", nil)
	fmt.Println("Web server is running at http://localhost:8082")
}
