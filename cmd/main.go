package main

import (
	"fmt"
	"go-rest-api/handlers"
	"net/http"
)

func main(){
	http.HandleFunc("/add", handlers.AddItem)
	http.HandleFunc("/items", handlers.GetItems)

	fmt.Println("server running on port 8081....")

	http.ListenAndServe(":8081", nil)
}