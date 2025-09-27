package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ConfigManager handles configuration operations
type ConfigManager struct {
	configDir string
}

// NewConfigManager creates a new configuration manager
func NewConfigManager(configDir string) *ConfigManager {
	return &ConfigManager{
		configDir: configDir,
	}
}

// Save saves a configuration to disk
func (cm *ConfigManager) Save(config *TcpreplayConfig) error {
	if config.Name == "" {
		return fmt.Errorf("configuration name is required")
	}

	// Ensure config directory exists
	if err := os.MkdirAll(cm.configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Validate configuration
	if err := cm.validateConfig(config); err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	configPath := filepath.Join(cm.configDir, config.Name+".json")
	file, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(config); err != nil {
		return fmt.Errorf("failed to encode configuration: %w", err)
	}

	return nil
}

// Load loads a configuration from disk
func (cm *ConfigManager) Load(name string) (*TcpreplayConfig, error) {
	if name == "" {
		return nil, fmt.Errorf("configuration name is required")
	}

	configPath := filepath.Join(cm.configDir, name+".json")
	file, err := os.Open(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var config TcpreplayConfig
	if err := json.NewDecoder(file).Decode(&config); err != nil {
		return nil, fmt.Errorf("failed to decode configuration: %w", err)
	}

	return &config, nil
}

// List returns a list of all saved configuration names
func (cm *ConfigManager) List() ([]string, error) {
	var configs []string

	files, err := os.ReadDir(cm.configDir)
	if err != nil {
		// If configs directory doesn't exist, return empty list
		return configs, nil
	}

	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".json") {
			name := strings.TrimSuffix(file.Name(), ".json")
			configs = append(configs, name)
		}
	}

	return configs, nil
}

// Delete removes a configuration from disk
func (cm *ConfigManager) Delete(name string) error {
	if name == "" {
		return fmt.Errorf("configuration name is required")
	}

	configPath := filepath.Join(cm.configDir, name+".json")
	if err := os.Remove(configPath); err != nil {
		return fmt.Errorf("failed to delete config file: %w", err)
	}

	return nil
}

// validateConfig validates a tcpreplay configuration
func (cm *ConfigManager) validateConfig(config *TcpreplayConfig) error {
	// Check if pcap file exists
	if config.PcapFile != "" {
		pcapPath := filepath.Join(pcapDirectory, config.PcapFile)
		if _, err := os.Stat(pcapPath); os.IsNotExist(err) {
			return fmt.Errorf("PCAP file not found: %s", config.PcapFile)
		}
	}

	// Validate interface
	if config.Interface1 == "" {
		return fmt.Errorf("primary interface is required")
	}

	// Validate speed settings
	if config.SpeedMode != "" {
		switch config.SpeedMode {
		case "mbps", "pps", "multiplier":
			if config.SpeedValue == "" {
				return fmt.Errorf("speed value is required for %s mode", config.SpeedMode)
			}
		case "topspeed":
			// No value needed
		default:
			return fmt.Errorf("invalid speed mode: %s", config.SpeedMode)
		}
	}

	// Validate dual file requirements
	if config.DualFile && config.Interface2 == "" {
		return fmt.Errorf("second interface is required for dual file mode")
	}

	// Validate MAC address format if provided
	if config.SrcMAC != "" && !isValidMACAddress(config.SrcMAC) {
		return fmt.Errorf("invalid source MAC address format: %s", config.SrcMAC)
	}

	if config.DstMAC != "" && !isValidMACAddress(config.DstMAC) {
		return fmt.Errorf("invalid destination MAC address format: %s", config.DstMAC)
	}

	return nil
}

// isValidMACAddress checks if a MAC address is in valid format
func isValidMACAddress(mac string) bool {
	// Simple MAC address validation (XX:XX:XX:XX:XX:XX format)
	if len(mac) != 17 {
		return false
	}

	parts := strings.Split(mac, ":")
	if len(parts) != 6 {
		return false
	}

	for _, part := range parts {
		if len(part) != 2 {
			return false
		}
		for _, char := range part {
			if !((char >= '0' && char <= '9') || (char >= 'A' && char <= 'F') || (char >= 'a' && char <= 'f')) {
				return false
			}
		}
	}

	return true
}
