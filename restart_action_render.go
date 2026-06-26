package main

import (
	"fmt"
	"net/http"
)

func (s *ControlPanelServer) trySendRestartEvent(event ServerRestartEvent, w http.ResponseWriter, r *http.Request) {
	select {
	case s.minecraftController.RestartEventQueue <- event:
		s.minecraftController.ControllerProcess.Signal()
		http.Redirect(w, r, "/", http.StatusFound)
	default:
		fmt.Printf("Unable to process restart event for server %s, restart queue is full\n", event.TargetServerId)
		s.renderError("Очередь событий перезапуска переполнена", w, r)
	}
}

func (s *ControlPanelServer) renderRestartAction(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		fmt.Printf("Error parsing form: %s\n", err)
		return
	}
	restartTarget := r.PostForm.Get("restart_target")
	if restartTarget != "" {
		fmt.Printf("Restarting server %s\n", restartTarget)
		restartEvent := ServerRestartEvent{
			TargetServerId: restartTarget,
		}
		s.trySendRestartEvent(restartEvent, w, r)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	backupTarget := r.PostForm.Get("backup_target")
	backupName := r.PostForm.Get("backup_name")
	if backupTarget != "" && backupName != "" {
		fmt.Printf("Backing up server %s\n", backupTarget)
		restartEvent := ServerRestartEvent{
			TargetServerId: backupTarget,
			IsBackup:       true,
			BackupName:     backupName,
		}
		s.trySendRestartEvent(restartEvent, w, r)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
