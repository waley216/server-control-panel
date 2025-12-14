package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

type ServerStatus uint8

const (
	Starting ServerStatus = iota
	Running
	Stopping
	Stopped
)

type ServerProcess struct {
	cmd                  exec.Cmd
	stdin                io.WriteCloser
	stdout               io.ReadCloser
	stopping             bool
	poller               *PeriodicProcess
	status               ServerStatus
	playerCount          int
	statusChangeCallback func()
}

func (p *ServerProcess) pollServer() {
	status, err := PollServer()
	if err == nil {
		if p.status == Starting {
			p.updateStatus(Running)
		}
		p.playerCount = status.Players.Online
	}
}

func (p *ServerProcess) processStdoutForever() {
	buffer := make([]byte, 1024)

	for {
		n, err := p.stdout.Read(buffer)
		if n > 0 {
			os.Stdout.Write(buffer[:n])
		}

		if err != nil {
			if err != io.EOF {
				fmt.Fprintf(os.Stderr, "Error reading from stdout: %v\n", err)
			}
			break
		}
	}
}

func (p *ServerProcess) waitForServerStop() {
	err := p.cmd.Wait()
	if err != nil {
		fmt.Printf("Error waiting for server stop: %s", err.Error())
	}
	p.stopping = true
	p.poller.Stop()
	p.updateStatus(Stopped)
}

func StartServer(script, dir string, statusChangeCallback func()) (*ServerProcess, error) {
	res := &ServerProcess{
		cmd:                  *exec.Command(script),
		statusChangeCallback: statusChangeCallback,
	}
	res.cmd.Dir = dir
	var err error
	res.stdin, err = res.cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	res.stdout, err = res.cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	err = res.cmd.Start()
	if err != nil {
		return nil, err
	}
	res.poller = StartPeriodicProcess(res.pollServer, 2*time.Second)
	go res.waitForServerStop()
	go res.processStdoutForever()
	return res, nil
}

func (p *ServerProcess) updateStatus(status ServerStatus) {
	if p.status != status {
		p.status = status
		p.statusChangeCallback()
	}
}

func (p *ServerProcess) StopServer() error {
	if p.stopping {
		return nil
	}
	p.stopping = true
	p.poller.Stop()
	p.updateStatus(Stopping)
	_, err := p.stdin.Write([]byte("stop\n"))
	return err
}
