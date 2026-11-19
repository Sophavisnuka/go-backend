package main

import (
	"context"
	"log"
	"os"

	"go-backend/config"
	"go-backend/database"
	"go-backend/routes"
)

func main() {
	cfg := config.Load()

	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		log.Fatalf("cannot create upload dir: %v", err)
	}

	client, err := database.Connect(cfg.MongoURI)
	if err != nil {
		log.Fatalf("cannot connect to MongoDB at %s: %v\n(start it with: docker run -d --name portfolio-mongo -p 27017:27017 -v portfolio-mongo-data:/data/db mongo:7)", cfg.MongoURI, err)
	}
	defer client.Disconnect(context.Background())

	r := routes.Setup(cfg, client.Database(cfg.DBName))
	log.Printf("Portfolio studio API listening on http://localhost:%s (db=%s)", cfg.Port, cfg.DBName)
	if err := r.Run("127.0.0.1:" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
