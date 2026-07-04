package main

import (
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type ControlPanelServer struct {
	configStorage       *ConfigStorage
	minecraftController *MinecraftController
	templates           *template.Template
	httpServer          *http.Server
}

func (s *ControlPanelServer) InitHttpServer() {
	r := chi.NewRouter()
	r.Use(addSecurityHeaders)
	r.Group(func(ar chi.Router) {
		ar.Use(s.checkAuth)
		ar.Get("/", s.renderControlPanel)
		ar.Post("/switch_target", s.renderSwitchTarget)
		ar.Get("/restart_form", s.renderRestartForm)
		ar.Post("/restart_action", s.renderRestartAction)
	})
	r.Get("/login_form", s.renderLoginForm)
	r.Post("/login", s.renderLogin)
	staticContent, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatalf("Failed to load embedded static assets: %v\n", err)
	}
	fileServer := http.FileServer(http.FS(staticContent))
	r.Handle("/*", fileServer)

	s.httpServer = &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

func NewControlPanelServer() (*ControlPanelServer, error) {
	configStorage := CreateConfigStorage()
	minecraftController := NewMinecraftController(configStorage)
	templates, err := template.ParseFS(templatesFS, "templates/*.html")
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
