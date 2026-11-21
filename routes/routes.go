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

func Setup(cfg config.Config, db *mongo.Database) *gin.Engine {
	r := gin.Default()
	r.MaxMultipartMemory = 8 << 20
	r.Use(middleware.CORS(cfg.AllowedOrigins))

	s := &handlers.Studio{DB: db, UploadDir: cfg.UploadDir}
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

	r.GET("/api/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	// Uploaded images are public so the portfolio site and the studio can display them.
	r.StaticFS("/uploads", gin.Dir(cfg.UploadDir, false))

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

		admin.GET("/files", s.ListFiles)
		admin.POST("/files", s.UploadFile)
		admin.DELETE("/files/:name", s.DeleteFile)
	}
	return r
}
