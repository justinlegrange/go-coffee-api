package controllers

import (
	"fmt"
	"io"
	"log"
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
		log.Fatalln("[!] Error running GetOrders query: %s", res.Error)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.MarshalWrite(w, orders)
}

func GetOrderById(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("orderId")
	var order models.Order
	if res := models.DB.First(&order, id); res.Error != nil {
		log.Fatal(res.Error)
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
		fmt.Println("[*] JSON successfully decoded")
	} else if err != nil {
		log.Fatal(err)
	}
	if res := models.DB.Create(&data); res.Error != nil {
		log.Fatalln("[!] Error inserting record into DB: %s", res.Error)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.MarshalWrite(w, data)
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
	mux.HandleFunc("PUT /orders", EditOrder)
	mux.HandleFunc("DELETE /orders/{orderId}", DeleteOrder)
	return mux
}
