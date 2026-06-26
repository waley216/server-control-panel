package main

import (
	"fmt"
	"net/http"
)

type RestartFormData struct {
	PageType     string
	TargetId     string
	TargetName   string
	TargetActive bool
}

func (s *ControlPanelServer) renderRestartForm(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		fmt.Printf("Error parsing form: %s\n", err)
		return
	}
	cfg := s.configStorage.Config
	target := r.PostForm.Get("target")
	var targetName string
	for _, option := range cfg.ServerOptions {
		if option.Id == target {
			targetName = option.Name
		}
	}
	targetActive := s.minecraftController.TargetServerId == target
	data := RestartFormData{
		PageType:     "restart_form",
		TargetId:     target,
		TargetName:   targetName,
		TargetActive: targetActive,
	}
	err = s.templates.ExecuteTemplate(w, "base", data)
	if err != nil {
		fmt.Printf("Error executing template: %s\n", err.Error())
	}
}
