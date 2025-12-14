package main

import (
	"sync"
	"time"
)

type PeriodicProcess struct {
	stopChan    chan struct{}
	stoppedChan chan struct{}
	signalChan  chan struct{}
	stopOnce    sync.Once
}

func (p *PeriodicProcess) updateForever(f func(), d time.Duration) {
	t := time.NewTicker(d)
	defer func() { p.stoppedChan <- struct{}{} }()
	defer t.Stop()
	for {
		select {
		case <-t.C:
			f()
		case <-p.signalChan:
			f()
		case <-p.stopChan:
			return
		}
	}
}

func StartPeriodicProcess(f func(), d time.Duration) *PeriodicProcess {
	res := &PeriodicProcess{
		stopChan:    make(chan struct{}, 1),
		stoppedChan: make(chan struct{}),
		signalChan:  make(chan struct{}, 1),
	}
	go res.updateForever(f, d)
	return res
}

func (p *PeriodicProcess) stopUnsafe() {
	p.stopChan <- struct{}{}
	<-p.stoppedChan
}

func (p *PeriodicProcess) Stop() {
	p.stopOnce.Do(p.stopUnsafe)
}

func (p *PeriodicProcess) Signal() {
	select {
	case p.signalChan <- struct{}{}:
		return
	default:
		return
	}
}
