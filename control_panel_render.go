package main

import (
	"fmt"
	"net/http"
)

type ControlPanelOption struct {
	Name            string
	Status          string
	TargetId        string
	RestartTargetId string
}

type ControlPanelData struct {
	Options  []ControlPanelOption
	PageType string
	Nonce    string
}

func (s *ControlPanelServer) getServerStatus(id string) string {
	tId := s.minecraftController.TargetServerId
	cId := s.minecraftController.CurrentServerId
	cServer := s.minecraftController.CurrentServer
	if cId == id && cServer != nil {
		cStatus := cServer.status
		switch cStatus {
		case Starting:
			return "Запускается"
		case Running:
			return "Запущен"
		case Stopping:
			return "Останавливается"
		}
	}
	if tId == id {
		return "Запланирован запуск"
	} else {
		return "Остановлен"
	}
}

func (s *ControlPanelServer) buildControlPanelOptions() []ControlPanelOption {
	cfg := s.configStorage.Config
	options := make([]ControlPanelOption, 0, len(cfg.ServerOptions))

	for _, option := range cfg.ServerOptions {
		var targetId string
		if s.minecraftController.TargetServerId == option.Id {
			targetId = ""
		} else {
			targetId = option.Id
		}
		options = append(options, ControlPanelOption{Name: option.Name, Status: s.getServerStatus(option.Id), TargetId: targetId, RestartTargetId: option.Id})
	}
	return options
}

func (s *ControlPanelServer) renderControlPanel(w http.ResponseWriter, r *http.Request) {
	data := ControlPanelData{
		PageType: "control_panel",
		Options:  s.buildControlPanelOptions(),
		Nonce:    getNonce(r.Context()),
	}
	err := s.templates.ExecuteTemplate(w, "base", data)
	if err != nil {
		fmt.Printf("Error executing template: %s\n", err.Error())
	}
}

func (s *ControlPanelServer) renderStatusFragment(w http.ResponseWriter, r *http.Request) {
	data := ControlPanelData{
		Options: s.buildControlPanelOptions(),
	}
	err := s.templates.ExecuteTemplate(w, "status_table", data)
	if err != nil {
		fmt.Printf("Error executing template: %s\n", err.Error())
	}
}
