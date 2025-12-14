package main

import (
	"fmt"
	"net/http"
)

type ControlPanelOption struct {
	Name     string
	Status   string
	TargetId string
}

type ControlPanelData struct {
	Options  []ControlPanelOption
	PageType string
}

func getServerStatus(id string) string {
	tId := minecraftController.TargetServerId
	cId := minecraftController.CurrentServerId
	cServer := minecraftController.CurrentServer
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

func renderControlPanel(w http.ResponseWriter, r *http.Request) {
	data := ControlPanelData{
		PageType: "control_panel",
	}
	cfg := configStorage.Config
	data.Options = make([]ControlPanelOption, 0, len(cfg.ServerOptions))

	for _, option := range cfg.ServerOptions {
		var targetId string
		if minecraftController.TargetServerId == option.Id {
			targetId = ""
		} else {
			targetId = option.Id
		}
		data.Options = append(data.Options, ControlPanelOption{Name: option.Name, Status: getServerStatus(option.Id), TargetId: targetId})
	}
	err := templates.ExecuteTemplate(w, "base", data)
	if err != nil {
		fmt.Printf("Error executing template: %s\n", err.Error())
	}
}
