package main

import (
	"go-gcp-cloud-run/configs"
	"go-gcp-cloud-run/infra/webserver/handlers"
	"net/http"
)

func main() {
	config := configs.LoadConfig(".")

	temperatureHandler := handlers.NewTemperatureHandler(config)
	http.HandleFunc("/temperature", temperatureHandler.TemperatureHandler)
	http.HandleFunc("/", handlers.IndexHandler)

	http.ListenAndServe(":8080", nil)
}
