package main

import (
	"fmt"
	"net/http"
)

func (s *ControlPanelServer) renderSwitchTarget(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		fmt.Printf("Error parsing form: %s\n", err)
		return
	}
	target := r.PostForm.Get("target")
	fmt.Printf("Switching target to %s!\n", target)
	s.minecraftController.TargetServerId = target
	s.minecraftController.ControllerProcess.Signal()
	http.Redirect(w, r, "/", http.StatusFound)
}
