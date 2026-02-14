package main

import (
	"fmt"
	"time"
)

type ServerRestartEvent struct {
	TargetServerId string
	IsBackup       bool
	BackupName     string
}

type MinecraftController struct {
	TargetServerId      string
	CurrentServerId     string
	CurrentServer       *ServerProcess
	ControllerProcess   *PeriodicProcess
	ConfigStorage       *ConfigStorage
	CurrentRestartEvent *ServerRestartEvent
	RestartEventQueue   chan ServerRestartEvent
}

func (c *MinecraftController) getTargetServer() string {
	if c.CurrentRestartEvent == nil {
		return c.TargetServerId
	}
	return ""
}

func (c *MinecraftController) fetchRestartEvent() {
	if c.CurrentRestartEvent == nil {
		select {
		case event := <-c.RestartEventQueue:
			c.CurrentRestartEvent = &event
		default:
		}
	}
}

func (c *MinecraftController) updateRestartEvent() {
	if c.CurrentRestartEvent == nil {
		return
	}
	if c.CurrentServerId != "" {
		return
	}
	event := c.CurrentRestartEvent
	c.CurrentRestartEvent = nil
	c.ControllerProcess.Signal()
	if !event.IsBackup {
		return
	}
	config := c.ConfigStorage.Config
	var worldDir string
	for _, option := range config.ServerOptions {
		if option.Id == event.TargetServerId {
			worldDir = option.WorldDir
		}
	}
	if worldDir == "" {
		fmt.Printf("Unknown world dir for server id %s\n", event.TargetServerId)
	}
	c.backupServer(event, worldDir)
}

func (c *MinecraftController) updateServerStatus() {
	var status ServerStatus
	if c.CurrentServer != nil {
		status = c.CurrentServer.status
	}
	config := c.ConfigStorage.Config
	if c.CurrentServer != nil && (status == Starting || status == Stopping) {
		return
	}
	if c.CurrentServer != nil && status == Stopped {
		c.CurrentServer = nil
		c.CurrentServerId = ""
	}
	if c.CurrentServerId == c.getTargetServer() {
		return
	}
	if c.CurrentServerId == "" {
		for _, option := range config.ServerOptions {
			if option.Id != c.getTargetServer() {
				continue
			}
			var err error
			c.CurrentServer, err = StartServer(option.Cmd, option.Dir, c.ControllerProcess.Signal)
			if err != nil {
				fmt.Printf("Error starting server: %s\n", err.Error())
				break
			}
			fmt.Printf("Starting server: %s\n", option.Name)
			c.CurrentServerId = option.Id
			break
		}
	} else {
		err := c.CurrentServer.StopServer()
		if err != nil {
			fmt.Printf("Error stopping server: %s\n", err.Error())
		}
		fmt.Println("Stopping server")
	}
}

func (c *MinecraftController) update() {
	c.fetchRestartEvent()
	c.updateServerStatus()
	c.updateRestartEvent()
}

func NewMinecraftController(configStorage *ConfigStorage) *MinecraftController {
	res := &MinecraftController{
		ConfigStorage:     configStorage,
		RestartEventQueue: make(chan ServerRestartEvent, 10),
	}
	res.ControllerProcess = StartPeriodicProcess(res.update, 20*time.Second)
	return res
}
