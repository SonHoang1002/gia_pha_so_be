package main

import (
	"ALL_IN_PROJECT/handlers"
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello World")
	})
	http.HandleFunc("/user/register", handlers.Register)
	fmt.Println("Server running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

//http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
//	fmt.Fprintf(w, "Hello World")
//})
//http.HandleFunc("/hi", func(w http.ResponseWriter, r *http.Request) {
//	fmt.Fprintf(w, "Hi")
//})
//port := ":5000"
//fmt.Print("Listening on port: http://localhost", port)
//http.ListenAndServe(port, nil)
