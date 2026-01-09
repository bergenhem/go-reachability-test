package main

import (
	"fmt"
	"net/http"
	
	// Direct dependencies
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
	
	// This will pull in golang.org/x/net transitively
	_ "golang.org/x/net/html"
)

func main() {
	log := logrus.New()
	log.Info("Starting application")
	
	router := mux.NewRouter()
	router.HandleFunc("/", HomeHandler)
	router.HandleFunc("/health", HealthHandler)
	
	log.Info("Server listening on :8080")
	http.ListenAndServe(":8080", router)
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, World!")
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "OK")
}