package main

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

type ControlPanelServer struct {
	configStorage       *ConfigStorage
	minecraftController *MinecraftController
	templates           *template.Template
	httpServer          *http.Server
}

func (s *ControlPanelServer) InitHttpServer() {
	dynamicPages := map[string]DynamicPage{
		"/":              s.renderControlPanel,
		"/switch_target": s.renderSwitchTarget,
	}

	fs := http.FileServer(http.Dir("./static"))
	s.httpServer = &http.Server{
		Addr:         ":8080",
		Handler:      addSecurityHeaders(s.addDynamicPages(fs, dynamicPages)),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

func NewControlPanelServer() (*ControlPanelServer, error) {
	configStorage := &ConfigStorage{}
	configStorage.MakeUpdateConfigForever(context.Background())
	minecraftController := NewMinecraftController(configStorage)
	templates, err := template.ParseGlob("templates/*.html")
	if err != nil {
		return nil, err
	}
	server := &ControlPanelServer{
		configStorage:       configStorage,
		minecraftController: minecraftController,
		templates:           templates,
	}
	server.InitHttpServer()
	return server, nil
}

func (s *ControlPanelServer) Serve() error {
	log.Printf("Server starting on :8080\n")
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

type DynamicPage func(w http.ResponseWriter, r *http.Request)

func isStaticAsset(path string) bool {
	staticExtensions := []string{".png", ".jpg", ".jpeg", ".gif", ".svg", ".ico", ".woff", ".woff2", ".ttf"}
	ext := strings.ToLower(filepath.Ext(path))
	for _, staticExt := range staticExtensions {
		if ext == staticExt {
			return true
		}
	}
	return false
}

// Middleware to add security and caching headers
func addSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Security headers
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Content Security Policy (adjust as needed for your application)
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:;")

		// Set appropriate Content-Type based on file extension
		ext := strings.ToLower(filepath.Ext(r.URL.Path))
		switch ext {
		case ".css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		case ".js":
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		case ".json":
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
		case ".png":
			w.Header().Set("Content-Type", "image/png")
		case ".jpg", ".jpeg":
			w.Header().Set("Content-Type", "image/jpeg")
		case ".gif":
			w.Header().Set("Content-Type", "image/gif")
		case ".svg":
			w.Header().Set("Content-Type", "image/svg+xml")
		case ".ico":
			w.Header().Set("Content-Type", "image/x-icon")
		case ".html", ".htm":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		default:
			// For other files, let the file server determine the type
			if ext == "" {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
			}
		}

		// Caching headers (adjust cache duration as needed)
		if isStaticAsset(r.URL.Path) {
			w.Header().Set("Cache-Control", "public, max-age=3600") // 1 hour for static assets
		} else {
			w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		}

		next.ServeHTTP(w, r)
	})
}

func (s *ControlPanelServer) addDynamicPages(next http.Handler, dynamicPages map[string]DynamicPage) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, ok := dynamicPages[r.URL.Path]
		if ok {
			if s.renderLogin(w, r) {
				page(w, r)
			}
		} else {
			next.ServeHTTP(w, r)
		}
	})
}

func main() {
	server, err := NewControlPanelServer()
	if err != nil {
		fmt.Printf("Error creating control panel server %s", err.Error())
		return
	}
	err = server.Serve()
	if err != nil {
		log.Fatalf("Server failed: %v\n", err)
	}
	// var err error
	// mcServer, err = StartServer("/home/waley3/gtnh_server/startserver-java9.sh", "/home/waley3/gtnh_server")
	// if err != nil {
	// 	fmt.Printf("Error starting server %s\n", err.Error())
	// }
	// var serverController ServerController
	// serverController.Run(context.Background())
}
