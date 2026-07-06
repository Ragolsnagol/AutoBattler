package main

import (
	"fmt"
	"net/http"
	"server/internal/handlers"

	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file")
		return
	}

	ss := handlers.NewSocketServer()

	// TODO: Configure CORs for production
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Origin", "Accept"},
		MaxAge:         300,
	})

	err = http.ListenAndServe(":8080", c.Handler(ss))
	if err != nil {
		fmt.Println("Error starting server")
	}
}
