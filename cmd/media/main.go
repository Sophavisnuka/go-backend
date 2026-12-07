// Media service: upload, list, delete and serve files. Needs no database.
package main

import (
	"log"
	"os"

	"go-backend/config"
	"go-backend/routes"
)

func main() {
	cfg := config.Load()

	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		log.Fatalf("cannot create upload dir: %v", err)
	}

	log.Printf("media service listening on :%s", cfg.Port)
	if err := routes.Media(cfg).Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
