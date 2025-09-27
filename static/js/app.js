// Global variables
let ws = null;
let autoScroll = true;
let replayStatus = { running: false, paused: false };

// DOM elements
const elements = {
    // Status
    replayStatus: document.getElementById('replay-status'),
    replayPid: document.getElementById('replay-pid'),
    replayStartTime: document.getElementById('replay-start-time'),
    
    // Control buttons
    startBtn: document.getElementById('start-btn'),
    stopBtn: document.getElementById('stop-btn'),
    pauseBtn: document.getElementById('pause-btn'),
    
    // PCAP file selection
    pcapSelect: document.getElementById('pcap-select'),
    refreshPcaps: document.getElementById('refresh-pcaps'),
    pcapUpload: document.getElementById('pcap-upload'),
    uploadBtn: document.getElementById('upload-btn'),
    
    // Network interfaces
    interface1: document.getElementById('interface1'),
    interface2: document.getElementById('interface2'),
    
    // Speed controls
    speedModeRadios: document.querySelectorAll('input[name="speed-mode"]'),
    speedMbpsValue: document.getElementById('speed-mbps-value'),
    speedPpsValue: document.getElementById('speed-pps-value'),
    speedMultiplierValue: document.getElementById('speed-multiplier-value'),
    
    // Loop settings
    loopCount: document.getElementById('loop-count'),
    loopDelay: document.getElementById('loop-delay'),
    
    // Advanced options
    dualFile: document.getElementById('dual-file'),
    oneAtATime: document.getElementById('one-at-a-time'),
    verbose: document.getElementById('verbose'),
    preloadPcap: document.getElementById('preload-pcap'),
    packetLimit: document.getElementById('packet-limit'),
    durationLimit: document.getElementById('duration-limit'),
    statsInterval: document.getElementById('stats-interval'),
    
    // IP/MAC editing
    srcIpMap: document.getElementById('src-ip-map'),
    dstIpMap: document.getElementById('dst-ip-map'),
    srcMac: document.getElementById('src-mac'),
    dstMac: document.getElementById('dst-mac'),
    
    // Configuration management
    configName: document.getElementById('config-name'),
    saveConfig: document.getElementById('save-config'),
    loadConfig: document.getElementById('load-config'),
    refreshConfigs: document.getElementById('refresh-configs'),
    
    // Logs
    logOutput: document.getElementById('log-output'),
    clearLogs: document.getElementById('clear-logs'),
    autoScrollBtn: document.getElementById('auto-scroll')
};

// Initialize the application
document.addEventListener('DOMContentLoaded', function() {
    initializeWebSocket();
    loadNetworkInterfaces();
    loadPcapFiles();
    loadConfigurations();
    setupEventListeners();
    updateStatus();
});

// WebSocket connection
function initializeWebSocket() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${protocol}//${window.location.host}/ws`;
    
    ws = new WebSocket(wsUrl);
    
    ws.onopen = function() {
        addLogEntry('info', 'Connected to server');
    };
    
    ws.onmessage = function(event) {
        const data = JSON.parse(event.data);
        handleWebSocketMessage(data);
    };
    
    ws.onclose = function() {
        addLogEntry('info', 'Disconnected from server. Attempting to reconnect...');
        setTimeout(initializeWebSocket, 3000);
    };
    
    ws.onerror = function(error) {
        addLogEntry('stderr', 'WebSocket error: ' + error);
    };
}

function handleWebSocketMessage(data) {
    switch (data.type) {
        case 'log':
            addLogEntry(data.source, data.message, data.time);
            break;
        case 'status':
            if (data.status) {
                replayStatus = data.status;
                updateStatusDisplay();
            }
            if (data.message) {
                addLogEntry('info', data.message);
            }
            break;
    }
}

// Event listeners
function setupEventListeners() {
    // Control buttons
    elements.startBtn.addEventListener('click', startReplay);
    elements.stopBtn.addEventListener('click', stopReplay);
    elements.pauseBtn.addEventListener('click', pauseReplay);
    
    // File management
    elements.refreshPcaps.addEventListener('click', loadPcapFiles);
    elements.uploadBtn.addEventListener('click', () => elements.pcapUpload.click());
    elements.pcapUpload.addEventListener('change', uploadPcapFile);
    
    // Speed mode radio buttons
    elements.speedModeRadios.forEach(radio => {
        radio.addEventListener('change', updateSpeedInputs);
    });
    
    // Configuration management
    elements.saveConfig.addEventListener('click', saveConfiguration);
    elements.loadConfig.addEventListener('change', loadConfiguration);
    elements.refreshConfigs.addEventListener('click', loadConfigurations);
    
    // Log controls
    elements.clearLogs.addEventListener('click', clearLogs);
    elements.autoScrollBtn.addEventListener('click', toggleAutoScroll);
    
    // Dual file mode checkbox
    elements.dualFile.addEventListener('change', function() {
        elements.interface2.required = this.checked;
    });
}

// Load network interfaces
async function loadNetworkInterfaces() {
    try {
        const response = await fetch('/api/interfaces');
        const interfaces = await response.json();
        
        // Clear existing options
        elements.interface1.innerHTML = '<option value="">Select interface...</option>';
        elements.interface2.innerHTML = '<option value="">Select interface...</option>';
        
        // Add interfaces to both selects
        interfaces.forEach(iface => {
            const option1 = new Option(`${iface.name} (${iface.ip || 'No IP'})`, iface.name);
            const option2 = new Option(`${iface.name} (${iface.ip || 'No IP'})`, iface.name);
            elements.interface1.add(option1);
            elements.interface2.add(option2);
        });
        
        addLogEntry('info', `Loaded ${interfaces.length} network interfaces`);
    } catch (error) {
        addLogEntry('stderr', 'Failed to load network interfaces: ' + error.message);
    }
}

// Load PCAP files
async function loadPcapFiles() {
    try {
        const response = await fetch('/api/pcaps');
        const pcapFiles = await response.json();
        
        // Clear existing options
        elements.pcapSelect.innerHTML = '<option value="">Select a PCAP file...</option>';
        
        // Add PCAP files
        pcapFiles.forEach(file => {
            const sizeStr = formatFileSize(file.size);
            const dateStr = new Date(file.modified).toLocaleDateString();
            const option = new Option(`${file.name} (${sizeStr}, ${dateStr})`, file.path);
            elements.pcapSelect.add(option);
        });
        
        addLogEntry('info', `Loaded ${pcapFiles.length} PCAP files`);
    } catch (error) {
        addLogEntry('stderr', 'Failed to load PCAP files: ' + error.message);
    }
}

// Upload PCAP file
async function uploadPcapFile() {
    const file = elements.pcapUpload.files[0];
    if (!file) return;
    
    if (!file.name.toLowerCase().endsWith('.pcap')) {
        alert('Please select a .pcap file');
        return;
    }
    
    const formData = new FormData();
    formData.append('pcap', file);
    
    try {
        elements.uploadBtn.disabled = true;
        elements.uploadBtn.textContent = '📤 Uploading...';
        
        const response = await fetch('/api/pcaps/upload', {
            method: 'POST',
            body: formData
        });
        
        if (response.ok) {
            addLogEntry('info', `Uploaded ${file.name} successfully`);
            loadPcapFiles(); // Refresh the list
        } else {
            const error = await response.text();
            addLogEntry('stderr', `Upload failed: ${error}`);
        }
    } catch (error) {
        addLogEntry('stderr', 'Upload error: ' + error.message);
    } finally {
        elements.uploadBtn.disabled = false;
        elements.uploadBtn.textContent = '📤 Upload PCAP';
        elements.pcapUpload.value = '';
    }
}

// Update speed input fields based on selected mode
function updateSpeedInputs() {
    const selectedMode = document.querySelector('input[name="speed-mode"]:checked').value;
    
    // Disable all speed inputs
    elements.speedMbpsValue.disabled = true;
    elements.speedPpsValue.disabled = true;
    elements.speedMultiplierValue.disabled = true;
    
    // Enable the selected input
    switch (selectedMode) {
        case 'mbps':
            elements.speedMbpsValue.disabled = false;
            elements.speedMbpsValue.focus();
            break;
        case 'pps':
            elements.speedPpsValue.disabled = false;
            elements.speedPpsValue.focus();
            break;
        case 'multiplier':
            elements.speedMultiplierValue.disabled = false;
            elements.speedMultiplierValue.focus();
            break;
    }
}

// Get current configuration from form
function getCurrentConfig() {
    const speedMode = document.querySelector('input[name="speed-mode"]:checked').value;
    let speedValue = '';
    
    switch (speedMode) {
        case 'mbps':
            speedValue = elements.speedMbpsValue.value;
            break;
        case 'pps':
            speedValue = elements.speedPpsValue.value;
            break;
        case 'multiplier':
            speedValue = elements.speedMultiplierValue.value;
            break;
    }
    
    return {
        name: elements.configName.value,
        description: '',
        pcap_file: elements.pcapSelect.value,
        interface1: elements.interface1.value,
        interface2: elements.interface2.value,
        speed_mode: speedMode,
        speed_value: speedValue,
        loop: parseInt(elements.loopCount.value) || 0,
        loop_delay_ms: parseInt(elements.loopDelay.value) || 0,
        dual_file: elements.dualFile.checked,
        one_at_a_time: elements.oneAtATime.checked,
        verbose: elements.verbose.checked,
        preload_pcap: elements.preloadPcap.checked,
        limit: parseInt(elements.packetLimit.value) || 0,
        duration: parseInt(elements.durationLimit.value) || 0,
        stats: parseInt(elements.statsInterval.value) || 0,
        src_ip_map: elements.srcIpMap.value,
        dst_ip_map: elements.dstIpMap.value,
        src_mac: elements.srcMac.value,
        dst_mac: elements.dstMac.value
    };
}

// Set form values from configuration
function setFormFromConfig(config) {
    elements.configName.value = config.name || '';
    elements.pcapSelect.value = config.pcap_file || '';
    elements.interface1.value = config.interface1 || '';
    elements.interface2.value = config.interface2 || '';
    elements.loopCount.value = config.loop || 1;
    elements.loopDelay.value = config.loop_delay_ms || 0;
    elements.dualFile.checked = config.dual_file || false;
    elements.oneAtATime.checked = config.one_at_a_time || false;
    elements.verbose.checked = config.verbose || false;
    elements.preloadPcap.checked = config.preload_pcap || false;
    elements.packetLimit.value = config.limit || '';
    elements.durationLimit.value = config.duration || '';
    elements.statsInterval.value = config.stats || 1;
    elements.srcIpMap.value = config.src_ip_map || '';
    elements.dstIpMap.value = config.dst_ip_map || '';
    elements.srcMac.value = config.src_mac || '';
    elements.dstMac.value = config.dst_mac || '';
    
    // Set speed mode
    const speedMode = config.speed_mode || '';
    document.querySelector(`input[name="speed-mode"][value="${speedMode}"]`).checked = true;
    
    // Set speed value
    switch (speedMode) {
        case 'mbps':
            elements.speedMbpsValue.value = config.speed_value || '';
            break;
        case 'pps':
            elements.speedPpsValue.value = config.speed_value || '';
            break;
        case 'multiplier':
            elements.speedMultiplierValue.value = config.speed_value || '';
            break;
    }
    
    updateSpeedInputs();
}

// Save configuration
async function saveConfiguration() {
    const config = getCurrentConfig();
    
    if (!config.name) {
        alert('Please enter a configuration name');
        return;
    }
    
    try {
        const response = await fetch('/api/config', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(config)
        });
        
        if (response.ok) {
            addLogEntry('info', `Configuration "${config.name}" saved successfully`);
            loadConfigurations(); // Refresh the list
        } else {
            const error = await response.text();
            addLogEntry('stderr', `Failed to save configuration: ${error}`);
        }
    } catch (error) {
        addLogEntry('stderr', 'Save configuration error: ' + error.message);
    }
}

// Load configurations list
async function loadConfigurations() {
    try {
        const response = await fetch('/api/configs');
        const configs = await response.json();
        
        // Clear existing options
        elements.loadConfig.innerHTML = '<option value="">Load saved config...</option>';
        
        // Add configurations
        configs.forEach(configName => {
            const option = new Option(configName, configName);
            elements.loadConfig.add(option);
        });
        
        addLogEntry('info', `Loaded ${configs.length} saved configurations`);
    } catch (error) {
        addLogEntry('stderr', 'Failed to load configurations: ' + error.message);
    }
}

// Load a specific configuration
async function loadConfiguration() {
    const configName = elements.loadConfig.value;
    if (!configName) return;
    
    try {
        const response = await fetch(`/api/config/${configName}`);
        if (response.ok) {
            const config = await response.json();
            setFormFromConfig(config);
            addLogEntry('info', `Loaded configuration "${configName}"`);
        } else {
            addLogEntry('stderr', `Failed to load configuration "${configName}"`);
        }
    } catch (error) {
        addLogEntry('stderr', 'Load configuration error: ' + error.message);
    }
}

// Start replay
async function startReplay() {
    const config = getCurrentConfig();
    
    // Basic validation
    if (!config.pcap_file) {
        alert('Please select a PCAP file');
        return;
    }
    
    if (!config.interface1) {
        alert('Please select a primary network interface');
        return;
    }
    
    if (config.dual_file && !config.interface2) {
        alert('Please select a secondary interface for dual file mode');
        return;
    }
    
    if (config.speed_mode && ['mbps', 'pps', 'multiplier'].includes(config.speed_mode) && !config.speed_value) {
        alert('Please enter a speed value for the selected speed mode');
        return;
    }
    
    try {
        const response = await fetch('/api/replay/start', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(config)
        });
        
        if (response.ok) {
            const result = await response.json();
            addLogEntry('info', result.message);
        } else {
            const error = await response.text();
            addLogEntry('stderr', `Failed to start replay: ${error}`);
        }
    } catch (error) {
        addLogEntry('stderr', 'Start replay error: ' + error.message);
    }
}

// Stop replay
async function stopReplay() {
    try {
        const response = await fetch('/api/replay/stop', {
            method: 'POST'
        });
        
        if (response.ok) {
            const result = await response.json();
            addLogEntry('info', result.message);
        } else {
            const error = await response.text();
            addLogEntry('stderr', `Failed to stop replay: ${error}`);
        }
    } catch (error) {
        addLogEntry('stderr', 'Stop replay error: ' + error.message);
    }
}

// Pause replay
async function pauseReplay() {
    try {
        const response = await fetch('/api/replay/pause', {
            method: 'POST'
        });
        
        if (response.ok) {
            const result = await response.json();
            addLogEntry('info', result.message);
        } else {
            const error = await response.text();
            addLogEntry('stderr', `Failed to pause replay: ${error}`);
        }
    } catch (error) {
        addLogEntry('stderr', 'Pause replay error: ' + error.message);
    }
}

// Update status display
function updateStatusDisplay() {
    if (replayStatus.running) {
        elements.replayStatus.textContent = replayStatus.paused ? 'Paused' : 'Running';
        elements.replayStatus.className = 'status-value ' + (replayStatus.paused ? 'paused' : 'running');
        elements.startBtn.disabled = true;
        elements.stopBtn.disabled = false;
        elements.pauseBtn.disabled = false;
    } else {
        elements.replayStatus.textContent = 'Stopped';
        elements.replayStatus.className = 'status-value stopped';
        elements.startBtn.disabled = false;
        elements.stopBtn.disabled = true;
        elements.pauseBtn.disabled = true;
    }
    
    elements.replayPid.textContent = replayStatus.pid || '-';
    elements.replayStartTime.textContent = replayStatus.start_time ? 
        new Date(replayStatus.start_time).toLocaleString() : '-';
}

// Update status periodically
async function updateStatus() {
    try {
        const response = await fetch('/api/replay/status');
        if (response.ok) {
            replayStatus = await response.json();
            updateStatusDisplay();
        }
    } catch (error) {
        // Silently fail - WebSocket will handle status updates
    }
    
    setTimeout(updateStatus, 5000); // Update every 5 seconds
}

// Log management
function addLogEntry(type, message, timestamp) {
    const logEntry = document.createElement('div');
    logEntry.className = `log-entry ${type}`;
    
    const time = timestamp ? new Date(timestamp).toLocaleTimeString() : new Date().toLocaleTimeString();
    logEntry.innerHTML = `<span class="log-timestamp">[${time}]</span> ${escapeHtml(message)}`;
    
    elements.logOutput.appendChild(logEntry);
    
    // Auto-scroll if enabled
    if (autoScroll) {
        elements.logOutput.scrollTop = elements.logOutput.scrollHeight;
    }
    
    // Limit log entries to prevent memory issues
    const maxEntries = 1000;
    while (elements.logOutput.children.length > maxEntries) {
        elements.logOutput.removeChild(elements.logOutput.firstChild);
    }
}

function clearLogs() {
    elements.logOutput.innerHTML = '';
    addLogEntry('info', 'Logs cleared');
}

function toggleAutoScroll() {
    autoScroll = !autoScroll;
    elements.autoScrollBtn.classList.toggle('active', autoScroll);
    elements.autoScrollBtn.textContent = autoScroll ? '📜 Auto-scroll' : '📜 Manual scroll';
}

// Utility functions
function formatFileSize(bytes) {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
