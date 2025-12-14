package main

import (
	"fmt"
	"net/http"
)

func renderSwitchTarget(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		fmt.Printf("Error parsing form: %s\n", err)
	}
	target := r.PostForm.Get("target")
	fmt.Printf("Switching target to %s!\n", target)
	minecraftController.TargetServerId = target
	minecraftController.ControllerProcess.Signal()
	http.Redirect(w, r, "/", http.StatusFound)
}
