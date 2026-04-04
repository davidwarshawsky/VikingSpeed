package main

import (
	"log"

	"github.com/volcengine/vikingspeed/go/internal/api"
)

func main() {
	server := api.NewServer()
	
	log.Println("Starting VikingSpeed API Server on :8080")
	if err := server.Start(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}