package main

import (
	"encoding/json"
	"time"

	"github.com/Tnze/go-mc/bot"
	"github.com/Tnze/go-mc/chat"
	"github.com/google/uuid"
)

type Status struct {
	Description chat.Message
	Players     struct {
		Max    int
		Online int
		Sample []struct {
			ID   uuid.UUID
			Name string
		}
	}
	Version struct {
		Name     string
		Protocol int
	}
	Favicon Icon
	Delay   time.Duration
}
type Icon string

func PollServer() (*Status, error) {
	resp, _, err := bot.PingAndList("127.0.0.1")
	if err != nil {
		return nil, err
	}
	st := &Status{}
	json.Unmarshal(resp, st)
	return st, nil
}
