package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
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
		"/":               s.renderControlPanel,
		"/switch_target":  s.renderSwitchTarget,
		"/restart_form":   s.renderRestartForm,
		"/restart_action": s.renderRestartAction,
	}

	s.httpServer = &http.Server{
		Addr:         ":8080",
		Handler:      s.CreateHandlerWithMiddleware(dynamicPages),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

func NewControlPanelServer() (*ControlPanelServer, error) {
	configStorage := CreateConfigStorage()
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
