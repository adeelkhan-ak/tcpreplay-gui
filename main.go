package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

// Configuration structures
type TcpreplayConfig struct {
	PcapFile     string            `json:"pcap_file"`
	Interface1   string            `json:"interface1"`
	Interface2   string            `json:"interface2,omitempty"`
	SpeedMode    string            `json:"speed_mode"` // mbps, pps, topspeed, multiplier
	SpeedValue   string            `json:"speed_value,omitempty"`
	Loop         int               `json:"loop"`
	LoopDelay    int               `json:"loop_delay_ms"`
	DualFile     bool              `json:"dual_file"`
	OneAtATime   bool              `json:"one_at_a_time"`
	Limit        int               `json:"limit,omitempty"`
	Duration     int               `json:"duration,omitempty"`
	Stats        int               `json:"stats"`
	Verbose      bool              `json:"verbose"`
	PreloadPcap  bool              `json:"preload_pcap"`
	// Advanced editing options
	SrcIPMap     string            `json:"src_ip_map,omitempty"`
	DstIPMap     string            `json:"dst_ip_map,omitempty"`
	SrcMAC       string            `json:"src_mac,omitempty"`
	DstMAC       string            `json:"dst_mac,omitempty"`
	Name         string            `json:"name,omitempty"`
	Description  string            `json:"description,omitempty"`
}

type NetworkInterface struct {
	Name string `json:"name"`
	IP   string `json:"ip,omitempty"`
}

type PcapFile struct {
	Name     string    `json:"name"`
	Path     string    `json:"path"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
}

type ReplayStatus struct {
	Running   bool   `json:"running"`
	Paused    bool   `json:"paused"`
	PID       int    `json:"pid,omitempty"`
	StartTime string `json:"start_time,omitempty"`
}

// Global variables
var (
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // Allow connections from any origin in development
		},
	}
	
	replayProcess *exec.Cmd
	replayMutex   sync.RWMutex
	replayStatus  ReplayStatus
	wsClients     = make(map[*websocket.Conn]bool)
	wsMutex       sync.RWMutex
	
	pcapDirectory = "/var/pcaps" // Default PCAP directory
)

func main() {
	// Create pcap directory if it doesn't exist
	if err := os.MkdirAll(pcapDirectory, 0755); err != nil {
		log.Printf("Warning: Could not create pcap directory %s: %v", pcapDirectory, err)
	}

	r := mux.NewRouter()
	
	// Static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./static/"))))
	
	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/interfaces", getNetworkInterfaces).Methods("GET")
	api.HandleFunc("/pcaps", getPcapFiles).Methods("GET")
	api.HandleFunc("/pcaps/upload", uploadPcapFile).Methods("POST")
	api.HandleFunc("/config", saveConfig).Methods("POST")
	api.HandleFunc("/config/{name}", loadConfig).Methods("GET")
	api.HandleFunc("/configs", listConfigs).Methods("GET")
	api.HandleFunc("/replay/start", startReplay).Methods("POST")
	api.HandleFunc("/replay/stop", stopReplay).Methods("POST")
	api.HandleFunc("/replay/pause", pauseReplay).Methods("POST")
	api.HandleFunc("/replay/resume", resumeReplay).Methods("POST")
	api.HandleFunc("/replay/status", getReplayStatus).Methods("GET")
	
	// WebSocket endpoint for real-time logs
	r.HandleFunc("/ws", handleWebSocket)
	
	// Serve main page
	r.HandleFunc("/", serveIndex).Methods("GET")
	
	log.Println("Starting tcpreplay GUI server on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./static/index.html")
}

func getNetworkInterfaces(w http.ResponseWriter, r *http.Request) {
	interfaces, err := net.Interfaces()
	if err != nil {
		http.Error(w, "Failed to get network interfaces", http.StatusInternalServerError)
		return
	}
	
	var result []NetworkInterface
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue // Skip down or loopback interfaces
		}
		
		netIface := NetworkInterface{Name: iface.Name}
		
		// Get IP address if available
		addrs, err := iface.Addrs()
		if err == nil && len(addrs) > 0 {
			for _, addr := range addrs {
				if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
					if ipnet.IP.To4() != nil {
						netIface.IP = ipnet.IP.String()
						break
					}
				}
			}
		}
		
		result = append(result, netIface)
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func getPcapFiles(w http.ResponseWriter, r *http.Request) {
	var pcapFiles []PcapFile
	
	err := filepath.WalkDir(pcapDirectory, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // Skip files with errors
		}
		
		if !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".pcap") {
			info, err := d.Info()
			if err != nil {
				return nil
			}
			
			relPath, _ := filepath.Rel(pcapDirectory, path)
			pcapFiles = append(pcapFiles, PcapFile{
				Name:     d.Name(),
				Path:     relPath,
				Size:     info.Size(),
				Modified: info.ModTime(),
			})
		}
		return nil
	})
	
	if err != nil {
		http.Error(w, "Failed to read pcap directory", http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pcapFiles)
}

func uploadPcapFile(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form
	err := r.ParseMultipartForm(100 << 20) // 100MB max
	if err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}
	
	file, header, err := r.FormFile("pcap")
	if err != nil {
		http.Error(w, "Failed to get file from form", http.StatusBadRequest)
		return
	}
	defer file.Close()
	
	// Validate file extension
	if !strings.HasSuffix(strings.ToLower(header.Filename), ".pcap") {
		http.Error(w, "Only .pcap files are allowed", http.StatusBadRequest)
		return
	}
	
	// Create destination file
	destPath := filepath.Join(pcapDirectory, header.Filename)
	destFile, err := os.Create(destPath)
	if err != nil {
		http.Error(w, "Failed to create destination file", http.StatusInternalServerError)
		return
	}
	defer destFile.Close()
	
	// Copy file content
	_, err = destFile.ReadFrom(file)
	if err != nil {
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "File uploaded successfully"})
}

func saveConfig(w http.ResponseWriter, r *http.Request) {
	var config TcpreplayConfig
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	
	if config.Name == "" {
		http.Error(w, "Configuration name is required", http.StatusBadRequest)
		return
	}
	
	// Validate configuration
	if err := validateConfig(&config); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	configPath := filepath.Join("configs", config.Name+".json")
	file, err := os.Create(configPath)
	if err != nil {
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}
	defer file.Close()
	
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(config); err != nil {
		http.Error(w, "Failed to encode configuration", http.StatusInternalServerError)
		return
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Configuration saved successfully"})
}

func loadConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]
	
	configPath := filepath.Join("configs", name+".json")
	file, err := os.Open(configPath)
	if err != nil {
		http.Error(w, "Configuration not found", http.StatusNotFound)
		return
	}
	defer file.Close()
	
	var config TcpreplayConfig
	if err := json.NewDecoder(file).Decode(&config); err != nil {
		http.Error(w, "Failed to decode configuration", http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}

func listConfigs(w http.ResponseWriter, r *http.Request) {
	var configs []string
	
	files, err := os.ReadDir("configs")
	if err != nil {
		// If configs directory doesn't exist, return empty list
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(configs)
		return
	}
	
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".json") {
			name := strings.TrimSuffix(file.Name(), ".json")
			configs = append(configs, name)
		}
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(configs)
}

func startReplay(w http.ResponseWriter, r *http.Request) {
	var config TcpreplayConfig
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	
	replayMutex.Lock()
	defer replayMutex.Unlock()
	
	if replayProcess != nil && replayProcess.Process != nil {
		http.Error(w, "Replay is already running", http.StatusConflict)
		return
	}
	
	// Validate configuration
	if err := validateConfig(&config); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	// Build tcpreplay command
	args, err := buildTcpreplayCommand(&config)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	// Determine which command to use
	cmdName := "tcpreplay"
	if config.SrcIPMap != "" || config.DstIPMap != "" || config.SrcMAC != "" || config.DstMAC != "" {
		cmdName = "tcpreplay-edit"
	}
	
	// Start the process
	replayProcess = exec.Command(cmdName, args...)
	
	// Create pipes for stdout and stderr
	stdout, err := replayProcess.StdoutPipe()
	if err != nil {
		http.Error(w, "Failed to create stdout pipe", http.StatusInternalServerError)
		return
	}
	
	stderr, err := replayProcess.StderrPipe()
	if err != nil {
		http.Error(w, "Failed to create stderr pipe", http.StatusInternalServerError)
		return
	}
	
	if err := replayProcess.Start(); err != nil {
		http.Error(w, fmt.Sprintf("Failed to start tcpreplay: %v", err), http.StatusInternalServerError)
		return
	}
	
	// Update status
	replayStatus = ReplayStatus{
		Running:   true,
		Paused:    false,
		PID:       replayProcess.Process.Pid,
		StartTime: time.Now().Format(time.RFC3339),
	}
	
	// Start goroutines to read output
	go streamOutput(stdout, "stdout")
	go streamOutput(stderr, "stderr")
	
	// Monitor process completion
	go func() {
		replayProcess.Wait()
		replayMutex.Lock()
		replayStatus.Running = false
		replayStatus.Paused = false
		replayStatus.PID = 0
		replayProcess = nil
		replayMutex.Unlock()
		
		broadcastMessage(map[string]interface{}{
			"type":    "status",
			"message": "Replay completed",
			"status":  replayStatus,
		})
	}()
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Replay started successfully",
		"status":  replayStatus,
	})
}

func stopReplay(w http.ResponseWriter, r *http.Request) {
	replayMutex.Lock()
	defer replayMutex.Unlock()
	
	if replayProcess == nil || replayProcess.Process == nil {
		http.Error(w, "No replay process running", http.StatusConflict)
		return
	}
	
	if err := replayProcess.Process.Kill(); err != nil {
		http.Error(w, fmt.Sprintf("Failed to stop replay: %v", err), http.StatusInternalServerError)
		return
	}
	
	replayStatus.Running = false
	replayStatus.Paused = false
	replayStatus.PID = 0
	replayProcess = nil
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Replay stopped successfully",
		"status":  replayStatus,
	})
}

func pauseReplay(w http.ResponseWriter, r *http.Request) {
	replayMutex.Lock()
	defer replayMutex.Unlock()
	
	if replayProcess == nil || replayProcess.Process == nil {
		http.Error(w, "No replay process running", http.StatusConflict)
		return
	}
	
	if err := replayProcess.Process.Signal(os.Interrupt); err != nil {
		http.Error(w, fmt.Sprintf("Failed to pause replay: %v", err), http.StatusInternalServerError)
		return
	}
	
	replayStatus.Paused = true
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Replay paused successfully",
		"status":  replayStatus,
	})
}

func resumeReplay(w http.ResponseWriter, r *http.Request) {
	// Note: tcpreplay doesn't support resume after pause, so this would need to restart
	http.Error(w, "Resume not supported by tcpreplay - use stop and start instead", http.StatusNotImplemented)
}

func getReplayStatus(w http.ResponseWriter, r *http.Request) {
	replayMutex.RLock()
	defer replayMutex.RUnlock()
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(replayStatus)
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()
	
	wsMutex.Lock()
	wsClients[conn] = true
	wsMutex.Unlock()
	
	defer func() {
		wsMutex.Lock()
		delete(wsClients, conn)
		wsMutex.Unlock()
	}()
	
	// Send current status
	replayMutex.RLock()
	status := replayStatus
	replayMutex.RUnlock()
	
	conn.WriteJSON(map[string]interface{}{
		"type":   "status",
		"status": status,
	})
	
	// Keep connection alive
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func streamOutput(pipe *os.File, source string) {
	scanner := bufio.NewScanner(pipe)
	for scanner.Scan() {
		line := scanner.Text()
		broadcastMessage(map[string]interface{}{
			"type":    "log",
			"source":  source,
			"message": line,
			"time":    time.Now().Format(time.RFC3339),
		})
	}
}

func broadcastMessage(message map[string]interface{}) {
	wsMutex.RLock()
	defer wsMutex.RUnlock()
	
	for client := range wsClients {
		err := client.WriteJSON(message)
		if err != nil {
			client.Close()
			delete(wsClients, client)
		}
	}
}

func validateConfig(config *TcpreplayConfig) error {
	// Check if pcap file exists
	pcapPath := filepath.Join(pcapDirectory, config.PcapFile)
	if _, err := os.Stat(pcapPath); os.IsNotExist(err) {
		return fmt.Errorf("PCAP file not found: %s", config.PcapFile)
	}
	
	// Validate interface
	if config.Interface1 == "" {
		return fmt.Errorf("Primary interface is required")
	}
	
	// Validate speed settings
	if config.SpeedMode != "" {
		switch config.SpeedMode {
		case "mbps", "pps", "multiplier":
			if config.SpeedValue == "" {
				return fmt.Errorf("Speed value is required for %s mode", config.SpeedMode)
			}
		case "topspeed":
			// No value needed
		default:
			return fmt.Errorf("Invalid speed mode: %s", config.SpeedMode)
		}
	}
	
	// Validate dual file requirements
	if config.DualFile && config.Interface2 == "" {
		return fmt.Errorf("Second interface is required for dual file mode")
	}
	
	return nil
}

func buildTcpreplayCommand(config *TcpreplayConfig) ([]string, error) {
	var args []string
	
	// Interface settings
	args = append(args, "-i", config.Interface1)
	if config.Interface2 != "" {
		args = append(args, "-I", config.Interface2)
	}
	
	// Speed settings
	switch config.SpeedMode {
	case "mbps":
		args = append(args, "-M", config.SpeedValue)
	case "pps":
		args = append(args, "-p", config.SpeedValue)
	case "multiplier":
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
	
	// Add pcap file path
	pcapPath := filepath.Join(pcapDirectory, config.PcapFile)
	args = append(args, pcapPath)
	
	return args, nil
}
