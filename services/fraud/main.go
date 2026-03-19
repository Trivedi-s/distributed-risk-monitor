package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/fraud/check", handleFraudCheck)
	http.HandleFunc("/fraud/health", handleHealth)

	fmt.Println("Fraud service running on :8002")
	log.Fatal(http.ListenAndServe(":8002", nil))
}
