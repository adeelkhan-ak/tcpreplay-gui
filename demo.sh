#!/bin/bash

# TCPreplay GUI Demo Script
# This script demonstrates the tcpreplay GUI functionality

set -e

echo "🚀 TCPreplay GUI Demo Script"
echo "=============================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if running as root
if [[ $EUID -ne 0 ]]; then
   print_error "This script must be run as root for network interface access"
   echo "Please run: sudo $0"
   exit 1
fi

# Set PATH to include the new Go installation
export PATH=/usr/local/go/bin:$PATH

print_status "Checking Go version..."
go version

print_status "Checking tcpreplay installation..."
if ! command -v tcpreplay &> /dev/null; then
    print_error "tcpreplay is not installed. Please install it first:"
    echo "  Ubuntu/Debian: apt-get install tcpreplay"
    echo "  CentOS/RHEL: yum install tcpreplay"
    exit 1
fi

if ! command -v tcpreplay-edit &> /dev/null; then
    print_warning "tcpreplay-edit not found. Some advanced features may not work."
fi

print_success "tcpreplay found: $(which tcpreplay)"

# Create sample PCAP directory and files
print_status "Setting up PCAP directory..."
mkdir -p /var/pcaps
chmod 755 /var/pcaps

# Create a simple sample PCAP file using tcpdump if available
if command -v tcpdump &> /dev/null; then
    print_status "Creating sample PCAP file..."
    # Create a small sample PCAP by capturing loopback traffic
    timeout 2s tcpdump -i lo -w /var/pcaps/sample.pcap -c 10 2>/dev/null || true
    
    if [[ -f /var/pcaps/sample.pcap ]]; then
        print_success "Sample PCAP created: /var/pcaps/sample.pcap"
    else
        print_warning "Could not create sample PCAP file"
    fi
else
    print_warning "tcpdump not available - cannot create sample PCAP"
fi

# List available network interfaces
print_status "Available network interfaces:"
ip link show | grep -E '^[0-9]+:' | awk -F': ' '{print "  - " $2}' | sed 's/@.*//'

# Check if the application builds
print_status "Building tcpreplay-gui..."
if go build -o tcpreplay-gui; then
    print_success "Build successful!"
else
    print_error "Build failed!"
    exit 1
fi

# Create a sample configuration
print_status "Creating sample configuration..."
mkdir -p configs
cat > configs/demo.json << 'EOF'
{
  "name": "demo",
  "description": "Demo configuration for testing",
  "pcap_file": "sample.pcap",
  "interface1": "lo",
  "interface2": "",
  "speed_mode": "mbps",
  "speed_value": "1",
  "loop": 1,
  "loop_delay_ms": 0,
  "dual_file": false,
  "one_at_a_time": false,
  "verbose": true,
  "preload_pcap": false,
  "limit": 10,
  "duration": 0,
  "stats": 1,
  "src_ip_map": "",
  "dst_ip_map": "",
  "src_mac": "",
  "dst_mac": ""
}
EOF

print_success "Sample configuration created: configs/demo.json"

# Start the application in background
print_status "Starting tcpreplay-gui server..."
./tcpreplay-gui &
SERVER_PID=$!

# Wait for server to start
sleep 3

# Check if server is running
if kill -0 $SERVER_PID 2>/dev/null; then
    print_success "Server started successfully (PID: $SERVER_PID)"
    print_status "Server is running on http://localhost:8080"
    echo ""
    echo "🌐 Open your web browser and navigate to:"
    echo "   http://localhost:8080"
    echo ""
    echo "📋 Demo features to try:"
    echo "   1. Browse PCAP files in /var/pcaps"
    echo "   2. Select network interfaces"
    echo "   3. Configure replay speed and options"
    echo "   4. Load the demo configuration"
    echo "   5. Start a replay (use loopback interface for safety)"
    echo "   6. Monitor real-time logs"
    echo ""
    echo "⚠️  Safety Notes:"
    echo "   - Use loopback (lo) interface for testing"
    echo "   - Be careful with production network interfaces"
    echo "   - Monitor network traffic when replaying"
    echo ""
    echo "🛑 To stop the server:"
    echo "   Press Ctrl+C or run: kill $SERVER_PID"
    echo ""
    
    # Wait for user input or Ctrl+C
    echo "Press Ctrl+C to stop the server..."
    wait $SERVER_PID
else
    print_error "Failed to start server"
    exit 1
fi
