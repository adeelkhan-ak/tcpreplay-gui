# TCPreplay GUI

A modern, web-based graphical user interface for tcpreplay, making network traffic replay easier and more accessible.

## Features

### Core Functionality
- 📁 **PCAP File Management**: Browse, select, and upload PCAP files from the server
- 🌐 **Network Interface Selection**: Automatically detect and select network interfaces
- 🚄 **Speed Control**: Configure replay speed (Mbps, PPS, multiplier, or top speed)
- 🔄 **Loop Control**: Set loop count and delay between loops
- ▶️ **Replay Control**: Start, stop, and pause replay operations

### Advanced Features
- 🔧 **Advanced Options**: Dual file mode, packet limits, duration limits
- 🔄 **IP/MAC Editing**: Modify source/destination IPs and MAC addresses using tcpreplay-edit
- 💾 **Configuration Management**: Save and load replay configurations
- 📝 **Real-time Logging**: Live streaming of tcpreplay output via WebSockets
- 📊 **Status Monitoring**: Real-time status updates and process monitoring

### Security Features
- 🔒 **Restricted File Access**: PCAP files restricted to `/var/pcaps` directory
- ✅ **Input Validation**: Comprehensive validation of all user inputs
- 🛡️ **Safe Execution**: Secure command execution with parameter validation

## Installation

### Prerequisites
- Go 1.21.3 or later
- tcpreplay and tcpreplay-edit installed on the system
- Network interfaces available for traffic replay
- Root privileges for network interface access

### Quick Start
1. Clone or download the project
2. Run the demo script (recommended):
   ```bash
   sudo ./demo.sh
   ```
   This will automatically set up everything and start the server.

### Manual Setup
1. Install Go dependencies:
   ```bash
   go mod tidy
   ```
2. Create the PCAP directory:
   ```bash
   sudo mkdir -p /var/pcaps
   sudo chmod 755 /var/pcaps
   ```
3. Build and run the application:
   ```bash
   go build -o tcpreplay-gui
   sudo ./tcpreplay-gui
   ```

The application will start on port 8080. Access it via http://localhost:8080

### Modern Go Features
This application uses the latest Go 1.21.3 features:
- **Embedded Static Files**: All frontend assets are embedded in the binary using `go:embed`
- **Context-based Process Management**: Proper cancellation and timeout handling
- **Modern Error Handling**: Wrapped errors with detailed context
- **Modular Architecture**: Separate modules for configuration and command building
- **Enhanced Validation**: Comprehensive input validation with detailed error messages

## Usage

### Basic Workflow
1. **Upload or Select PCAP**: Use the file browser or upload a new PCAP file
2. **Choose Interface**: Select the network interface for traffic replay
3. **Configure Speed**: Set the desired replay speed (optional)
4. **Set Loop Options**: Configure loop count and delay (optional)
5. **Start Replay**: Click the start button to begin traffic replay
6. **Monitor Progress**: Watch real-time logs and status updates

### Advanced Configuration
- **Dual File Mode**: Enable for replaying traffic on two interfaces simultaneously
- **IP/MAC Editing**: Modify packet headers during replay
- **Packet Limits**: Set maximum number of packets or duration
- **Configuration Presets**: Save frequently used configurations

### Configuration Management
- Save configurations with descriptive names
- Load saved configurations for quick setup
- Export/import configurations (via JSON files in `configs/` directory)

## API Endpoints

### File Management
- `GET /api/pcaps` - List available PCAP files
- `POST /api/pcaps/upload` - Upload a new PCAP file

### Network Interfaces
- `GET /api/interfaces` - List available network interfaces

### Configuration
- `POST /api/config` - Save a configuration
- `GET /api/config/{name}` - Load a specific configuration
- `GET /api/configs` - List all saved configurations

### Replay Control
- `POST /api/replay/start` - Start replay with configuration
- `POST /api/replay/stop` - Stop current replay
- `POST /api/replay/pause` - Pause current replay
- `GET /api/replay/status` - Get current replay status

### Real-time Updates
- `WebSocket /ws` - Real-time logs and status updates

## Directory Structure

```
tcpreplay-gui/
├── main.go              # Main Go application with embedded static files
├── config.go            # Configuration management module
├── tcpreplay.go         # TCPreplay command builder module
├── go.mod               # Go module definition
├── go.sum               # Go module checksums
├── demo.sh              # Demo script for quick setup
├── static/              # Frontend assets (embedded in binary)
│   ├── index.html       # Main HTML interface
│   ├── css/
│   │   └── style.css    # Modern responsive stylesheet
│   └── js/
│       └── app.js       # JavaScript application with WebSocket support
├── configs/             # Saved configurations (created at runtime)
├── pcaps/               # Local PCAP files (optional)
└── README.md           # This file
```

## Configuration File Format

Configurations are saved as JSON files in the `configs/` directory:

```json
{
  "name": "Example Config",
  "description": "Example configuration",
  "pcap_file": "example.pcap",
  "interface1": "eth0",
  "interface2": "",
  "speed_mode": "mbps",
  "speed_value": "10",
  "loop": 1,
  "loop_delay_ms": 0,
  "dual_file": false,
  "one_at_a_time": false,
  "verbose": true,
  "preload_pcap": false,
  "limit": 0,
  "duration": 0,
  "stats": 1,
  "src_ip_map": "",
  "dst_ip_map": "",
  "src_mac": "",
  "dst_mac": ""
}
```

## Security Considerations

- The application requires root privileges to access network interfaces
- PCAP files are restricted to the `/var/pcaps` directory
- All user inputs are validated before execution
- WebSocket connections are limited to prevent abuse
- File uploads are restricted to `.pcap` files only

## Troubleshooting

### Common Issues
1. **Permission Denied**: Run with sudo for network interface access
2. **Interface Not Found**: Ensure network interfaces are up and available
3. **PCAP File Not Found**: Check file exists in `/var/pcaps` directory
4. **WebSocket Connection Failed**: Check firewall settings and port availability

### Logs
- Application logs are displayed in the web interface
- Server logs are printed to console
- tcpreplay output is streamed in real-time

## Development

### Building from Source
```bash
git clone <repository>
cd tcpreplay-gui
go mod tidy
go build
```

### Running in Development Mode
```bash
go run main.go
```

### Contributing
1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

This project is open source. Please check the license file for details.

## Support

For issues and questions:
1. Check the troubleshooting section
2. Review the logs for error messages
3. Ensure tcpreplay is properly installed
4. Verify network interface permissions
