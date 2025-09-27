package main

import (
	"fmt"
	"path/filepath"
	"strconv"
)

// TcpreplayCommandBuilder builds tcpreplay commands with validation
type TcpreplayCommandBuilder struct{}

// NewTcpreplayCommandBuilder creates a new command builder
func NewTcpreplayCommandBuilder() *TcpreplayCommandBuilder {
	return &TcpreplayCommandBuilder{}
}

// BuildCommand builds a tcpreplay command from configuration
func (tcb *TcpreplayCommandBuilder) BuildCommand(config *TcpreplayConfig) (string, []string, error) {
	var args []string

	// Interface settings
	args = append(args, "-i", config.Interface1)
	if config.Interface2 != "" {
		args = append(args, "-I", config.Interface2)
	}

	// Speed settings
	switch config.SpeedMode {
	case "mbps":
		if config.SpeedValue == "" {
			return "", nil, fmt.Errorf("speed value is required for mbps mode")
		}
		args = append(args, "-M", config.SpeedValue)
	case "pps":
		if config.SpeedValue == "" {
			return "", nil, fmt.Errorf("speed value is required for pps mode")
		}
		args = append(args, "-p", config.SpeedValue)
	case "multiplier":
		if config.SpeedValue == "" {
			return "", nil, fmt.Errorf("speed value is required for multiplier mode")
		}
		args = append(args, "-x", config.SpeedValue)
	case "topspeed":
		args = append(args, "-t")
	}

	// Loop settings
	if config.Loop > 0 {
		args = append(args, "-l", strconv.Itoa(config.Loop))
		if config.LoopDelay > 0 {
			args = append(args, "--loopdelay-ms", strconv.Itoa(config.LoopDelay))
		}
	}

	// Other options
	if config.DualFile {
		args = append(args, "--dualfile")
	}
	if config.OneAtATime {
		args = append(args, "--oneatatime")
	}
	if config.Limit > 0 {
		args = append(args, "-L", strconv.Itoa(config.Limit))
	}
	if config.Duration > 0 {
		args = append(args, "--duration", strconv.Itoa(config.Duration))
	}
	if config.Stats > 0 {
		args = append(args, "--stats", strconv.Itoa(config.Stats))
	}
	if config.Verbose {
		args = append(args, "-v")
	}
	if config.PreloadPcap {
		args = append(args, "-K")
	}

	// Determine which command to use
	cmdName := "tcpreplay"
	needsEdit := config.SrcIPMap != "" || config.DstIPMap != "" || 
		config.SrcMAC != "" || config.DstMAC != ""

	if needsEdit {
		cmdName = "tcpreplay-edit"
		
		// Advanced editing options (only for tcpreplay-edit)
		if config.SrcIPMap != "" {
			args = append(args, "--srcipmap", config.SrcIPMap)
		}
		if config.DstIPMap != "" {
			args = append(args, "--dstipmap", config.DstIPMap)
		}
		if config.SrcMAC != "" {
			args = append(args, "--enet-smac", config.SrcMAC)
		}
		if config.DstMAC != "" {
			args = append(args, "--enet-dmac", config.DstMAC)
		}
	}

	// Add pcap file path
	if config.PcapFile == "" {
		return "", nil, fmt.Errorf("PCAP file is required")
	}
	
	pcapPath := filepath.Join(pcapDirectory, config.PcapFile)
	args = append(args, pcapPath)

	return cmdName, args, nil
}

// ValidateCommand validates that a command can be executed
func (tcb *TcpreplayCommandBuilder) ValidateCommand(cmdName string, args []string) error {
	// Check if the command exists
	// This is a basic validation - in production you might want to check PATH
	if cmdName != "tcpreplay" && cmdName != "tcpreplay-edit" {
		return fmt.Errorf("invalid command: %s", cmdName)
	}

	// Validate that we have at least the minimum required arguments
	if len(args) < 3 { // At minimum: -i interface pcapfile
		return fmt.Errorf("insufficient arguments for tcpreplay command")
	}

	return nil
}

// GetCommandDescription returns a human-readable description of the command
func (tcb *TcpreplayCommandBuilder) GetCommandDescription(cmdName string, args []string) string {
	description := fmt.Sprintf("Command: %s", cmdName)
	
	// Extract key information from arguments
	var interface1, interface2, pcapFile, speedMode, speedValue string
	var loop, stats int
	
	for i, arg := range args {
		switch arg {
		case "-i":
			if i+1 < len(args) {
				interface1 = args[i+1]
			}
		case "-I":
			if i+1 < len(args) {
				interface2 = args[i+1]
			}
		case "-M":
			speedMode = "mbps"
			if i+1 < len(args) {
				speedValue = args[i+1]
			}
		case "-p":
			speedMode = "pps"
			if i+1 < len(args) {
				speedValue = args[i+1]
			}
		case "-x":
			speedMode = "multiplier"
			if i+1 < len(args) {
				speedValue = args[i+1]
			}
		case "-t":
			speedMode = "topspeed"
		case "-l":
			if i+1 < len(args) {
				if val, err := strconv.Atoi(args[i+1]); err == nil {
					loop = val
				}
			}
		case "--stats":
			if i+1 < len(args) {
				if val, err := strconv.Atoi(args[i+1]); err == nil {
					stats = val
				}
			}
		}
	}
	
	// Get the PCAP file (should be the last argument)
	if len(args) > 0 {
		pcapFile = filepath.Base(args[len(args)-1])
	}
	
	description += fmt.Sprintf("\nPCAP: %s", pcapFile)
	description += fmt.Sprintf("\nInterface: %s", interface1)
	if interface2 != "" {
		description += fmt.Sprintf(" + %s", interface2)
	}
	if speedMode != "" {
		if speedValue != "" {
			description += fmt.Sprintf("\nSpeed: %s %s", speedValue, speedMode)
		} else {
			description += fmt.Sprintf("\nSpeed: %s", speedMode)
		}
	}
	if loop > 0 {
		description += fmt.Sprintf("\nLoop: %d times", loop)
	}
	if stats > 0 {
		description += fmt.Sprintf("\nStats: every %d seconds", stats)
	}
	
	return description
}
