package main

import (
	"jwt-prohect/internal/handler"
	"log"
	"net/http"
)

func main() {

	r := handler.RegisterHandlers()

	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Println("error -", err)
		return
	}
}
