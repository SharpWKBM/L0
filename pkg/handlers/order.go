package handlers

import (
	"encoding/json"
	"net/http"
	"github.com/SharpWKBM/L0/pkg/service"

	"github.com/gorilla/mux"
)

func GetOrderHandler(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id := vars["id"]

		order, ok := svc.GetOrder(id)
		if !ok {
			http.Error(w, "Заказ не найден", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(order)
	}
}
