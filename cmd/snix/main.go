package main

import (
	"log"
	"net/http"

	"github.com/Atharv3221/snix/internal/apis"
)

func main() {
	server := http.NewServeMux()

	server.HandleFunc("POST /", apis.ForwardHandler("http://localhost:8081"))

	http.ListenAndServe(":8000", server)

	log.Println("Proxy Started")
}
