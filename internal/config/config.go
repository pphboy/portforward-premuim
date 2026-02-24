package config

import (
	"encoding/json"
	"os"
)

type PortMapping struct {
	ID         string `json:"id"`
	LocalPort  uint16 `json:"local_port"`
	RemoteHost string `json:"remote_host"`
	RemotePort uint16 `json:"remote_port"`
	Enabled    bool   `json:"enabled"`
}

type Config struct {
	Mappings []PortMapping `json:"mappings"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{Mappings: []PortMapping{}}, nil
		}
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func SaveConfig(path string, cfg *Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func (c *Config) AddMapping(m PortMapping) {
	c.Mappings = append(c.Mappings, m)
}

func (c *Config) RemoveMapping(id string) {
	for i, m := range c.Mappings {
		if m.ID == id {
			c.Mappings = append(c.Mappings[:i], c.Mappings[i+1:]...)
			return
		}
	}
}

func (c *Config) GetMapping(id string) *PortMapping {
	for i, m := range c.Mappings {
		if m.ID == id {
			return &c.Mappings[i]
		}
	}
	return nil
}

func (c *Config) GetEnabledMappings() []PortMapping {
	var enabled []PortMapping
	for _, m := range c.Mappings {
		if m.Enabled {
			enabled = append(enabled, m)
		}
	}
	return enabled
}
