// Command migrate-uploads uploads every file in the local uploads folder to
// Cloudinary and rewrites "/uploads/<name>" strings in MongoDB to the
// Cloudinary https URLs. Safe to re-run.
//
//	CLOUDINARY_URL=cloudinary://KEY:SECRET@CLOUD go run ./cmd/migrate-uploads
//
// Point MONGO_URI/DB_NAME at the database you want to update (e.g. Atlas).
package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"go.mongodb.org/mongo-driver/v2/bson"

	"go-backend/config"
	"go-backend/database"
)

func main() {
	cfg := config.Load()
	if cfg.CloudinaryURL == "" {
		log.Fatal("set CLOUDINARY_URL")
	}
	cld, err := cloudinary.NewFromURL(cfg.CloudinaryURL)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// 1. Upload files, remembering old path -> new URL.
	urls := map[string]string{}
	entries, err := os.ReadDir(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		res, err := cld.Upload.Upload(ctx, filepath.Join(cfg.UploadDir, e.Name()), uploader.UploadParams{
			PublicID: id, ResourceType: "auto", Overwrite: api.Bool(true),
		})
		if err != nil {
			log.Fatalf("upload %s: %v", e.Name(), err)
		}
		if res.Error.Message != "" || res.SecureURL == "" {
			log.Fatalf("upload %s failed: %s (check CLOUDINARY_URL key/secret/cloud name)", e.Name(), res.Error.Message)
		}
		urls["/uploads/"+e.Name()] = res.SecureURL
		log.Printf("uploaded %s -> %s", e.Name(), res.SecureURL)
	}

	// 2. Rewrite references in every collection.
	client, err := database.Connect(cfg.MongoURI)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx)
	db := client.Database(cfg.DBName)
	names, err := db.ListCollectionNames(ctx, bson.D{})
	if err != nil {
		log.Fatal(err)
	}
	changed := 0
	for _, n := range names {
		cur, err := db.Collection(n).Find(ctx, bson.D{})
		if err != nil {
			log.Fatal(err)
		}
		var docs []bson.M
		if err := cur.All(ctx, &docs); err != nil {
			log.Fatal(err)
		}
		for _, d := range docs {
			if rewrite(d, urls) {
				if _, err := db.Collection(n).ReplaceOne(ctx, bson.M{"_id": d["_id"]}, d); err != nil {
					log.Fatal(err)
				}
				changed++
			}
		}
	}
	log.Printf("done: %d files uploaded, %d documents updated", len(urls), changed)
}

// rewrite walks a decoded document and swaps known upload paths in place.
func rewrite(v any, urls map[string]string) bool {
	changed := false
	switch t := v.(type) {
	case bson.M:
		for k, x := range t {
			if s, ok := x.(string); ok {
				if u, ok := urls[s]; ok {
					t[k], changed = u, true
				}
			} else if rewrite(x, urls) {
				changed = true
			}
		}
	case bson.A:
		for i, x := range t {
			if s, ok := x.(string); ok {
				if u, ok := urls[s]; ok {
					t[i], changed = u, true
				}
			} else if rewrite(x, urls) {
				changed = true
			}
		}
	}
	return changed
}
