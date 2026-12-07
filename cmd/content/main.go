// Content service: collections and documents. The only service that talks to MongoDB.
package main

import (
	"context"
	"log"

	"go-backend/config"
	"go-backend/database"
	"go-backend/routes"
)

func main() {
	cfg := config.Load()

	client, err := database.Connect(cfg.MongoURI)
	if err != nil {
		log.Fatalf("cannot connect to MongoDB: %v", err)
	}
	defer client.Disconnect(context.Background())

	log.Printf("content service listening on :%s (db=%s)", cfg.Port, cfg.DBName)
	if err := routes.Content(cfg, client.Database(cfg.DBName)).Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
