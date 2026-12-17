package controllers

import (
	"net/http"
	"encoding/json/v2"
)

func GetIndex(w http.ResponseWriter, r *http.Request) {
	type Status struct {
		Status	string
	}
	s := Status{"OK"}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.MarshalWrite(w, s)
}

func GetOrders(w http.ResponseWriter, r *http.Request) {
}

func GetOrderById(w http.ResponseWriter, r *http.Request) {
}

func CreateOrder(w http.ResponseWriter, r *http.Request) {
}

func EditOrder(w http.ResponseWriter, r *http.Request) {
}

func DeleteOrder(w http.ResponseWriter, r *http.Request) {
}

func RegisterRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", GetIndex)
	mux.HandleFunc("GET /orders", GetOrders)
	mux.HandleFunc("GET /orders/{orderId}", GetOrderById)
	mux.HandleFunc("POST /orders", CreateOrder)
	mux.HandleFunc("PUT /orders/{orderId}", EditOrder)
	mux.HandleFunc("DELETE /orders/{orderId}", DeleteOrder)
	return mux
}
