package routes

import (
	"github.com/cloudinary/cloudinary-go/v2"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"go-backend/config"
	"go-backend/handlers"
	"go-backend/middleware"
)

// Setup builds the all-in-one API (`go run ./api`).
func Setup(cfg config.Config, db *mongo.Database) *gin.Engine {
	r := newEngine(cfg)
	addMedia(r, cfg)
	addContent(r, cfg, db)
	return r
}

// Content builds the content service: collections and documents (needs MongoDB).
func Content(cfg config.Config, db *mongo.Database) *gin.Engine {
	r := newEngine(cfg)
	addContent(r, cfg, db)
	return r
}

// Media builds the media service: uploaded files (no database).
func Media(cfg config.Config) *gin.Engine {
	r := newEngine(cfg)
	addMedia(r, cfg)
	return r
}

func newEngine(cfg config.Config) *gin.Engine {
	r := gin.Default()
	r.MaxMultipartMemory = 8 << 20
	r.Use(middleware.CORS(cfg.AllowedOrigins))
	r.GET("/api/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	return r
}

func addMedia(r *gin.Engine, cfg config.Config) {
	s := &handlers.Studio{UploadDir: cfg.UploadDir}
	if cfg.CloudinaryURL != "" {
		cld, err := cloudinary.NewFromURL(cfg.CloudinaryURL)
		if err != nil {
			log.Fatalf("invalid CLOUDINARY_URL: %v", err)
		}
		s.Cloud = cld
		log.Println("uploads: Cloudinary")
	} else {
		log.Println("uploads: local disk (" + cfg.UploadDir + ")")
	}

	// Uploaded images are public so the portfolio site and the studio can display them.
	r.StaticFS("/uploads", gin.Dir(cfg.UploadDir, false))

	admin := r.Group("/api/admin", middleware.AdminAuth(cfg.AdminToken))
	{
		admin.GET("/files", s.ListFiles)
		admin.POST("/files", s.UploadFile)
		admin.DELETE("/files/:name", s.DeleteFile)
	}
}

func addContent(r *gin.Engine, cfg config.Config, db *mongo.Database) {
	s := &handlers.Studio{DB: db}

	// Read-only endpoints for the public portfolio site (no auth, GET only).
	r.GET("/api/public/:name", s.ListDocuments)
	r.GET("/api/public/:name/:id", s.GetDocument)

	// Admin / studio API.
	admin := r.Group("/api/admin", middleware.AdminAuth(cfg.AdminToken))
	{
		admin.GET("/collections", s.ListCollections)
		admin.POST("/collections", s.CreateCollection)
		admin.DELETE("/collections/:name", s.DropCollection)

		admin.GET("/collections/:name/documents", s.ListDocuments)
		admin.POST("/collections/:name/documents", s.CreateDocument)
		admin.GET("/collections/:name/documents/:id", s.GetDocument)
		admin.PUT("/collections/:name/documents/:id", s.UpdateDocument)
		admin.DELETE("/collections/:name/documents/:id", s.DeleteDocument)
	}
}
