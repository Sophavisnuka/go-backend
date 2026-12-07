// API gateway: the single address clients use. It forwards each request to the
// service that owns it, so the studio and portfolio don't know about the split.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func proxyTo(name, target string) http.Handler {
	u, err := url.Parse(target)
	if err != nil {
		log.Fatalf("invalid %s URL %q: %v", name, target, err)
	}
	p := httputil.NewSingleHostReverseProxy(u)
	p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("%s service unreachable: %v", name, err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "The " + name + " service is unavailable."})
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s -> %s", r.Method, r.URL.Path, name)
		p.ServeHTTP(w, r)
	})
}

// health reports each service separately, so one being down is visible.
func health(services map[string]string) http.HandlerFunc {
	client := &http.Client{Timeout: 2 * time.Second}
	return func(w http.ResponseWriter, r *http.Request) {
		status, result := http.StatusOK, map[string]string{"gateway": "ok"}
		for name, base := range services {
			result[name] = "ok"
			res, err := client.Get(base + "/api/health")
			if err == nil {
				res.Body.Close()
			}
			if err != nil || res.StatusCode != http.StatusOK {
				result[name], status = "down", http.StatusServiceUnavailable
			}
		}
		writeJSON(w, status, result)
	}
}

func main() {
	contentURL := env("CONTENT_URL", "http://localhost:8081")
	mediaURL := env("MEDIA_URL", "http://localhost:8082")
	content := proxyTo("content", contentURL)
	media := proxyTo("media", mediaURL)

	mux := http.NewServeMux()
	mux.Handle("GET /api/health", health(map[string]string{"content": contentURL, "media": mediaURL}))
	mux.Handle("/api/admin/files", media)
	mux.Handle("/api/admin/files/", media)
	mux.Handle("/uploads/", media)
	mux.Handle("/", content)

	port := env("PORT", "8080")
	log.Printf("gateway listening on :%s", port)
	server := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}
