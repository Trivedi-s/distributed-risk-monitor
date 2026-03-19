package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/transactions", transactionRouter)
	http.HandleFunc("/transactions/", transactionRouter)

	fmt.Println("Transaction service running on :8001")
	log.Fatal(http.ListenAndServe(":8001", nil))
}
