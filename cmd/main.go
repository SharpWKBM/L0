package main

import (
	"github.com/SharpWKBM/L0/pkg/db"
	"github.com/SharpWKBM/L0/pkg/handlers"
	"github.com/SharpWKBM/L0/pkg/service"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	database, err := db.Connect()
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer database.Close()

	svc := service.NewService(database)

	r := mux.NewRouter()
	r.HandleFunc("/order/{id}", handlers.GetOrderHandler(svc)).Methods("GET")

	log.Println("Сервер запущен на :8081")
	http.ListenAndServe(":8081", r)
}
