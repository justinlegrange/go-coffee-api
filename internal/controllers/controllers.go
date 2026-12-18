package controllers

import (
	"encoding/json/v2"
	"github.com/justinlegrange/go-coffee-api/internal/models"
	"io"
	"log/slog"
	"net/http"
)

type Status struct {
	Status string
}

func respondWithJson(w http.ResponseWriter, s any, h int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(h)
	json.MarshalWrite(w, s)
}

func GetIndex(w http.ResponseWriter, r *http.Request) {
	s := Status{"Service up"}
	respondWithJson(w, s, http.StatusOK)
}

func GetOrders(w http.ResponseWriter, r *http.Request) {
	var orders []models.Order
	if res := models.DB.Find(&orders); res.Error != nil {
		slog.Warn("[!] Error running GetOrders query", "ERR", res.Error)
		respondWithJson(w, "There was an error running the query.", http.StatusInternalServerError)
		return
	}
	respondWithJson(w, orders, http.StatusOK)
}

func GetOrderById(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("orderId")
	var order models.Order
	if res := models.DB.First(&order, id); res.Error != nil {
		slog.Warn("[!] Error retrieving order", "ERR", res.Error)
		respondWithJson(w, "There was an error finding that order.", http.StatusInternalServerError)
		return
	}

	respondWithJson(w, order, http.StatusOK)
}

func CreateOrder(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var data models.Order
	body, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(body, &data); err == io.EOF {
		slog.Info("[*] JSON successfully decoded", "JSON", data)
	} else if err != nil {
		slog.Warn("[!] Error unmarshaling JSON", "ERR", err)
		respondWithJson(w, "There was an error reading the input data.", http.StatusBadRequest)
		return
	}
	if res := models.DB.Create(&data); res.Error != nil {
		slog.Warn("[!] Error inserting record into DB", "ERR", res.Error)
		respondWithJson(w, "There was an error creating the order.", http.StatusInternalServerError)
		return
	}
	respondWithJson(w, data, http.StatusOK)
}

func EditOrder(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	data := models.Order{}
	body, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(body, &data); err != nil {
		slog.Warn("[!] Unable to unmarshal JSON", "WARN", err)
		respondWithJson(w, "There was an error reading the input data.", http.StatusBadRequest)
		return
	}
	if res := models.DB.Save(&data); res.Error != nil {
		slog.Warn("[!] Error updating record", "WARN", res.Error)
		respondWithJson(w, "There was an error updating the record.", http.StatusInternalServerError)
		return
	}
	respondWithJson(w, data, http.StatusOK)
}

func DeleteOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("orderId")
	if res := models.DB.Delete(&models.Order{}, id); res.Error != nil {
		slog.Warn("[!] Error deleting record from DB", "ERR", res.Error)
		respondWithJson(w, "There was an error deleting the order.", http.StatusInternalServerError)
		return
	}
	respondWithJson(w, "Order successfully deleted.", http.StatusOK)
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
