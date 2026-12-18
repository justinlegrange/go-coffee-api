package controllers

import (
	"io"
	"log/slog"
	"net/http"
	"encoding/json/v2"
	"github.com/justinlegrange/go-coffee-api/internal/models"
)

type Status struct {
	Status	string
}

func respondWithJson(w http.ResponseWriter, payload Status) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.MarshalWrite(w, payload)
}

func GetIndex(w http.ResponseWriter, r *http.Request) {
	s := Status{"OK"}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.MarshalWrite(w, s)
}

func GetOrders(w http.ResponseWriter, r *http.Request) {
	var orders []models.Order
	if res := models.DB.Find(&orders); res.Error != nil {
		slog.Warn("[!] Error running GetOrders query", "ERR", res.Error)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.MarshalWrite(w, orders)
}

func GetOrderById(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("orderId")
	var order models.Order
	if res := models.DB.First(&order, id); res.Error != nil {
		slog.Warn("[!] Error retrieving order", "ERR", res.Error)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.MarshalWrite(w, order)
}

func CreateOrder(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var data models.Order
	body, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(body, &data); err == io.EOF {
		slog.Info("[*] JSON successfully decoded", "JSON", data)
	} else if err != nil {
		slog.Warn("[!] Error unmarshaling JSON", "ERR", err)
	}
	if res := models.DB.Create(&data); res.Error != nil {
		slog.Warn("[!] Error inserting record into DB", "ERR", res.Error)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.MarshalWrite(w, data)
}

func EditOrder(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	data := models.Order{}
	body, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(body, &data); err != nil {
		slog.Warn("[!] Unable to unmarshal JSON", "WARN", err)
	}
	if res := models.DB.Save(&data); res.Error != nil {
		slog.Warn("[!] Error updating record", "WARN", res.Error)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.MarshalWrite(w, data)
}

func DeleteOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("orderId")
	if res := models.DB.Delete(&models.Order{}, id); res.Error != nil {
		slog.Warn("[!] Error deleting record from DB", "ERR", res.Error)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.MarshalWrite(w, "OK")
}

func RegisterRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", GetIndex)
	mux.HandleFunc("GET /orders", GetOrders)
	mux.HandleFunc("GET /orders/{orderId}", GetOrderById)
	mux.HandleFunc("POST /orders", CreateOrder)
	mux.HandleFunc("PUT /orders", EditOrder)
	mux.HandleFunc("DELETE /orders/{orderId}", DeleteOrder)
	return mux
}
