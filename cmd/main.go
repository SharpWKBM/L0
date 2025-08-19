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
	dbConn, err := db.Connect()
	if err != nil {
		log.Fatal("Подключение к Бд не выполнено:", err)
	}

	orderService := service.NewOrderService(dbConn)

	r := mux.NewRouter()
	r.HandleFunc("/api/order/{id}", handlers.GetOrderHandler(orderService)).Methods("GET")
	r.HandleFunc("/api/order", handlers.CreateOrderHandler(orderService)).Methods("POST")
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./frontend")))

	log.Println("Сервер запущен на http://localhost:8081")
	log.Fatal(http.ListenAndServe(":8081", r))
}
