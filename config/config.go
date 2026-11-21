package config

import (
	"bufio"
	"os"
	"strings"
)

type Config struct {
	Port           string
	MongoURI       string
	DBName         string
	UploadDir      string
	AllowedOrigins []string
	AdminToken     string
	CloudinaryURL  string // cloudinary://KEY:SECRET@CLOUD_NAME; empty => local disk
}

// Load reads .env (if present) and then the process environment.
func Load() Config {
	loadDotEnv(".env")
	origins := strings.Split(get("ALLOWED_ORIGINS", "http://localhost:3000,http://localhost:3001"), ",")
	for i := range origins {
		origins[i] = strings.TrimSpace(origins[i])
	}
	return Config{
		Port:           get("PORT", "8080"),
		MongoURI:       get("MONGO_URI", "mongodb://localhost:27017"),
		DBName:         get("DB_NAME", "portfolio"),
		UploadDir:      get("UPLOAD_DIR", "uploads"),
		AllowedOrigins: origins,
		AdminToken:     os.Getenv("ADMIN_TOKEN"),
		CloudinaryURL:  get("CLOUDINARY_URL", ""),
	}
}

func get(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// loadDotEnv is a minimal KEY=VALUE parser; real env vars win over the file.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.Trim(strings.TrimSpace(v), `"'`)
		if _, exists := os.LookupEnv(k); !exists {
			os.Setenv(k, v)
		}
	}
}
