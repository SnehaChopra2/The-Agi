#!/bin/bash

# PentAGI + Ollama Setup Script
# Run this script on your target system

set -e

echo "🚀 PentAGI + Ollama Setup Script"
echo "================================"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if running as root
if [[ $EUID -eq 0 ]]; then
   print_error "This script should not be run as root"
   exit 1
fi

# Detect OS
if [[ "$OSTYPE" == "linux-gnu"* ]]; then
    OS="linux"
elif [[ "$OSTYPE" == "darwin"* ]]; then
    OS="macos"
else
    print_error "Unsupported operating system: $OSTYPE"
    exit 1
fi

print_status "Detected OS: $OS"

# Check system requirements
print_status "Checking system requirements..."

# Check memory
TOTAL_MEM=$(free -g | awk '/^Mem:/{print $2}' 2>/dev/null || sysctl -n hw.memsize | awk '{print int($1/1024/1024/1024)}' 2>/dev/null || echo "0")
if [[ $TOTAL_MEM -lt 16 ]]; then
    print_warning "System has ${TOTAL_MEM}GB RAM. 16GB+ recommended for optimal performance."
else
    print_status "Memory check passed: ${TOTAL_MEM}GB RAM"
fi

# Check Docker
if ! command -v docker &> /dev/null; then
    print_error "Docker is not installed. Please install Docker first:"
    echo "  Linux: curl -fsSL https://get.docker.com -o get-docker.sh && sudo sh get-docker.sh"
    echo "  macOS: Install Docker Desktop from https://docker.com"
    exit 1
fi

if ! docker compose version &> /dev/null; then
    print_error "Docker Compose is not available. Please install Docker Compose."
    exit 1
fi

print_status "Docker check passed"

# Check Ollama
if ! command -v ollama &> /dev/null; then
    print_status "Installing Ollama..."
    if [[ "$OS" == "linux" ]]; then
        curl -fsSL https://ollama.com/install.sh | sh
    else
        print_error "Please install Ollama manually from https://ollama.com"
        exit 1
    fi
else
    print_status "Ollama already installed"
fi

# Configure Ollama for network access
print_status "Configuring Ollama for network access..."
if [[ "$OS" == "linux" ]]; then
    if systemctl is-active --quiet ollama 2>/dev/null; then
        print_status "Configuring Ollama systemd service..."
        sudo mkdir -p /etc/systemd/system/ollama.service.d/
        echo -e "[Service]\nEnvironment=\"OLLAMA_HOST=0.0.0.0:11434\"" | sudo tee /etc/systemd/system/ollama.service.d/override.conf > /dev/null
        sudo systemctl daemon-reload
        sudo systemctl restart ollama
    else
        print_warning "Ollama not running as systemd service. You may need to configure OLLAMA_HOST=0.0.0.0:11434 manually."
    fi
else
    print_warning "On macOS, make sure Ollama is configured to listen on 0.0.0.0:11434"
fi

# Pull required models
print_status "Pulling required Ollama models..."
print_status "This may take a while depending on your internet connection..."

ollama pull llama3.1:8b || {
    print_error "Failed to pull llama3.1:8b model"
    exit 1
}

ollama pull mistral:7b || {
    print_error "Failed to pull mistral:7b model"
    exit 1
}

print_status "Models pulled successfully"

# Get system IP
if [[ "$OS" == "linux" ]]; then
    SYSTEM_IP=$(ip route get 1.1.1.1 | awk '{print $7; exit}' 2>/dev/null || echo "127.0.0.1")
else
    SYSTEM_IP=$(route get default | grep interface | awk '{print $2}' | xargs ifconfig | grep "inet " | grep -v 127.0.0.1 | awk '{print $2}' | head -n1 || echo "127.0.0.1")
fi

print_status "Detected system IP: $SYSTEM_IP"

# Update .env file
if [[ -f ".env" ]]; then
    print_status "Updating .env file with system IP..."
    sed -i.backup "s|OLLAMA_SERVER_URL=.*|OLLAMA_SERVER_URL=http://$SYSTEM_IP:11434|" .env
    print_status "Updated OLLAMA_SERVER_URL to http://$SYSTEM_IP:11434"
else
    print_error ".env file not found. Make sure you're in the pentagi-master directory."
    exit 1
fi

# Test Ollama connectivity
print_status "Testing Ollama connectivity..."
if curl -s "http://$SYSTEM_IP:11434/api/tags" > /dev/null; then
    print_status "Ollama is accessible at http://$SYSTEM_IP:11434"
else
    print_error "Cannot connect to Ollama at http://$SYSTEM_IP:11434"
    print_error "Please check Ollama configuration and firewall settings"
    exit 1
fi

# Build and start containers
print_status "Building Docker containers (this may take several minutes)..."
docker compose down -v 2>/dev/null || true
docker compose build --no-cache

print_status "Starting services..."
docker compose up -d

# Wait for services to start
print_status "Waiting for services to start..."
sleep 10

# Test container connectivity to Ollama
print_status "Testing container connectivity to Ollama..."
if docker exec pentagi wget -qO- "http://$SYSTEM_IP:11434/api/tags" > /dev/null 2>&1; then
    print_status "Container can connect to Ollama successfully!"
else
    print_error "Container cannot connect to Ollama"
    print_error "Check Docker networking and Ollama configuration"
fi

# Show status
print_status "Checking service status..."
docker compose ps

print_status "Setup completed successfully! 🎉"
echo ""
echo "Next steps:"
echo "1. Open your browser to https://localhost:8443"
echo "2. Login with your credentials"
echo "3. Select 'Ollama' as your provider"
echo "4. Create a test pentesting task"
echo ""
echo "To check logs: docker compose logs -f pentagi"
echo "To stop services: docker compose down"
echo ""
echo "Available models:"
echo "  - llama3.1:8b (general tasks, pentesting)"
echo "  - mistral:7b (quick tasks)"