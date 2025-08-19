package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/SharpWKBM/L0/pkg/models"
	"github.com/SharpWKBM/L0/pkg/service"

	"github.com/gorilla/mux"
)

// GET /api/order/{id}
func GetOrderHandler(svc *service.OrderService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := mux.Vars(r)["id"]

		order, ok := svc.GetOrder(id)
		if !ok {
			http.Error(w, "Заказ не найден", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(order)
	}
}

// POST /api/order
func CreateOrderHandler(svc *service.OrderService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var order models.Order
		if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
			http.Error(w, "Ошибка JSON: "+err.Error(), http.StatusBadRequest)
			return
		}

		if order.OrderUID == "" {
			http.Error(w, "order_uid is required", http.StatusBadRequest)
			return
		}

		if err := svc.CreateOrder(order); err != nil {
			http.Error(w, "Ошибка создания заказа: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(order)
	}
}
