package main

import (
	"log"
	"fmt"
	"net/http"
	"github.com/justinlegrange/go-coffee-api/internal/controllers"
)

func main() {
	fmt.Println("[+] Main thread starting")

	mux := controllers.RegisterRoutes()

	s := &http.Server{
		Addr: ":http",
		Handler: mux,
	}

	log.Fatal(s.ListenAndServe())
}
