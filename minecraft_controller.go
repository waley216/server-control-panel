package main

import (
	"fmt"
	"time"
)

type MinecraftController struct {
	TargetServerId    string
	CurrentServerId   string
	CurrentServer     *ServerProcess
	ControllerProcess *PeriodicProcess
	ConfigStorage     *ConfigStorage
}

func (c *MinecraftController) update() {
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
	if c.CurrentServerId == c.TargetServerId {
		return
	}
	if c.CurrentServerId == "" {
		for _, option := range config.ServerOptions {
			if option.Id != c.TargetServerId {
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

func NewMinecraftController(configStorage *ConfigStorage) *MinecraftController {
	res := &MinecraftController{
		ConfigStorage: configStorage,
	}
	res.ControllerProcess = StartPeriodicProcess(res.update, 20*time.Second)
	return res
}
