package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/google/uuid"
	apiserver "github.com/ohaiibuzzle/clipboard/api_server"
	config "github.com/ohaiibuzzle/clipboard/models"
)

func loadConfig(path string) (*config.Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var cfg config.Config
	err = json.NewDecoder(file).Decode(&cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}

func saveConfig(path string, cfg *config.Config) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(cfg)
}

func main() {
	executablePath, err := os.Executable()
	if err != nil {
		fmt.Printf("Error getting executable path: %v\n", err)
		return
	}
	executableDir := filepath.Dir(executablePath)
	configPath := filepath.Join(executableDir, "config.json")

	cfg, err := loadConfig(configPath)
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		return
	}

	if cfg.SecretKey == "" {
		cfg.SecretKey = uuid.New().String()
		fmt.Printf("Generated secret key: %s\n", cfg.SecretKey)

		if err := saveConfig(configPath, cfg); err != nil {
			fmt.Printf("Error saving config: %v\n", err)
			return
		}
	}

	fmt.Println("Starting clipboard server on :" + strconv.Itoa(cfg.ServerPort))
	if err := apiserver.StartServer(cfg); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
