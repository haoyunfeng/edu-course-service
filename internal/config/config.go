package config

import (
	"fmt"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Service struct {
		Name    string `yaml:"name"`
		Version string `yaml:"version"`
		Port    int    `yaml:"port"`
	} `yaml:"service"`
	Consul struct {
		Address string `yaml:"address"`
	} `yaml:"consul"`
	PostgreSQL struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Database string `yaml:"database"`
		SSLMode  string `yaml:"sslmode"`
	} `yaml:"postgresql"`
	Redis struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		Password string `yaml:"password"`
		DB       int    `yaml:"db"`
	} `yaml:"redis"`
}

var AppConfig *Config

func init() {
	configFile := "configs/config.yaml"
	if configPath := os.Getenv("CONFIG_FILE"); configPath != "" {
		configFile = configPath
	}
	// 如果配置文件不存在，尝试根目录的 config.yml（向后兼容）
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		if _, err := os.Stat("config.yml"); err == nil {
			configFile = "config.yml"
		}
	}

	AppConfig = &Config{}
	if err := loadConfig(configFile); err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Println("Configuration loaded successfully from", configFile)
}

func loadConfig(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("failed to read config file %s: %w", filename, err)
	}

	if err := yaml.Unmarshal(data, AppConfig); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	return nil
}
