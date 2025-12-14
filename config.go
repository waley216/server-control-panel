package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"time"
)

type ServerOption struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Cmd  string `json:"cmd"`
	Dir  string `json:"dir"`
}

type Config struct {
	EnableCache                  bool           `json:"enable_cache"`
	ServerOptions                []ServerOption `json:"server_options"`
	Password                     string         `json:"password"`
	PasswordCookieExpirationTime int            `json:"password_cookie_expiration_time"`
}

func createDefault() *Config {
	return &Config{
		EnableCache: true,
	}
}

func tryRead() (*Config, error) {
	contents, err := os.ReadFile("config.json")
	if err != nil {
		return nil, err
	}
	res := createDefault()
	err = json.Unmarshal(contents, res)
	if err != nil {
		return nil, err
	}
	return res, nil
}

type ConfigStorage struct {
	Config *Config
}

func (storage *ConfigStorage) UpdateConfig() {
	cfg, err := tryRead()
	if err == nil {
		if storage.Config == nil || !reflect.DeepEqual(*storage.Config, *cfg) {
			fmt.Printf("Config changed\n")
			storage.Config = cfg
		}
	} else {
		fmt.Printf("Error reading config: %v\n", err)
	}
}

func (storage *ConfigStorage) MakeUpdateConfigForever(ctx context.Context) {
	storage.UpdateConfig()
	t := time.NewTicker(20 * time.Second)
	go func() {
		defer t.Stop()
		for {
			select {
			case <-t.C:
				storage.UpdateConfig()
			case <-ctx.Done():
				return
			}
		}
	}()
}

type ConfigContextKey struct{}

var configContextKey = &ConfigContextKey{}

func ConfigFromContext(ctx context.Context) *Config {
	res := ctx.Value(configContextKey)
	switch resTyped := res.(type) {
	case nil:
		return createDefault()
	case *Config:
		return resTyped
	default:
		return createDefault()
	}
}

func (storage *ConfigStorage) ContextWithConfig(ctx context.Context) context.Context {
	return context.WithValue(ctx, configContextKey, storage.Config)
}
