package main

import (
	"log"
	"log/slog"
	"net/http"
	"github.com/justinlegrange/go-coffee-api/internal/controllers"
	"github.com/justinlegrange/go-coffee-api/internal/models"
)

func main() {
	mux := controllers.RegisterRoutes()
	models.ConnectDB()

	s := &http.Server{
		Addr: ":http",
		Handler: mux,
	}
	slog.Info("[*] Server starting", "ADDR", s.Addr)
	log.Fatal(s.ListenAndServe())
}
