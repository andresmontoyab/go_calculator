package main

import (
	"log"
	"net/http"

	httphandler "calculator/adapters/http"
	"calculator/application"
)

func main() {
	calculateUseCase := application.CalculateUseCase{}
	http.HandleFunc("/calculate", httphandler.CalculateHandler(calculateUseCase))

	log.Println("Server listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
