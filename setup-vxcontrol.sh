#!/bin/bash

# PentAGI vxcontrol Docker Image Setup Script
# This script sets up the vxcontrol/kali-linux image as the default for penetration testing

set -e

echo "🚀 PentAGI vxcontrol Docker Image Setup"
echo "========================================"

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

# Check if Docker is installed and running
print_status "Checking Docker installation..."
if ! command -v docker &> /dev/null; then
    print_error "Docker is not installed. Please install Docker first."
    exit 1
fi

if ! docker info &> /dev/null; then
    print_error "Docker is not running. Please start Docker first."
    exit 1
fi

print_success "Docker is installed and running"

# Check if .env file exists
if [ ! -f ".env" ]; then
    print_error ".env file not found. Please run this script from the PentAGI root directory."
    exit 1
fi

print_success "Found .env file"

# Backup .env file
print_status "Creating backup of .env file..."
cp .env .env.backup.$(date +%Y%m%d_%H%M%S)
print_success "Backup created"

# Update .env file with vxcontrol image settings
print_status "Updating .env file with vxcontrol image settings..."

# Update DOCKER_DEFAULT_IMAGE
if grep -q "^DOCKER_DEFAULT_IMAGE=" .env; then
    sed -i 's/^DOCKER_DEFAULT_IMAGE=.*/DOCKER_DEFAULT_IMAGE=vxcontrol\/kali-linux:latest/' .env
else
    echo "DOCKER_DEFAULT_IMAGE=vxcontrol/kali-linux:latest" >> .env
fi

# Update DOCKER_DEFAULT_IMAGE_FOR_PENTEST
if grep -q "^DOCKER_DEFAULT_IMAGE_FOR_PENTEST=" .env; then
    sed -i 's/^DOCKER_DEFAULT_IMAGE_FOR_PENTEST=.*/DOCKER_DEFAULT_IMAGE_FOR_PENTEST=vxcontrol\/kali-linux:latest/' .env
else
    echo "DOCKER_DEFAULT_IMAGE_FOR_PENTEST=vxcontrol/kali-linux:latest" >> .env
fi

print_success ".env file updated"

# Pull the vxcontrol/kali-linux image
print_status "Pulling vxcontrol/kali-linux Docker image..."
print_warning "This may take several minutes depending on your internet connection..."

if docker pull vxcontrol/kali-linux:latest; then
    print_success "Successfully pulled vxcontrol/kali-linux:latest"
else
    print_warning "Failed to pull vxcontrol/kali-linux:latest"
    print_status "Trying alternative: kalilinux/kali-rolling:latest"
    
    if docker pull kalilinux/kali-rolling:latest; then
        print_warning "Using kalilinux/kali-rolling:latest instead"
        print_warning "Note: You may need to install tools manually in this image"
        
        # Update .env to use the alternative image
        sed -i 's/vxcontrol\/kali-linux:latest/kalilinux\/kali-rolling:latest/g' .env
        
    else
        print_error "Failed to pull any suitable penetration testing image"
        print_error "Please check your internet connection and try again"
        exit 1
    fi
fi

# Test the image
print_status "Testing the Docker image..."

# Test basic functionality
if docker run --rm vxcontrol/kali-linux:latest echo "Container test successful" &> /dev/null; then
    print_success "Container runs successfully"
else
    print_error "Container test failed"
    exit 1
fi

# Test ZAP CLI availability
print_status "Testing ZAP CLI availability..."
if docker run --rm vxcontrol/kali-linux:latest which zap-cli &> /dev/null; then
    print_success "ZAP CLI is available in the image"
    ZAP_VERSION=$(docker run --rm vxcontrol/kali-linux:latest zap-cli --version 2>/dev/null || echo "Version check failed")
    print_status "ZAP Version: $ZAP_VERSION"
else
    print_warning "ZAP CLI not found in image (may require manual installation)"
fi

# Test other common tools
print_status "Testing other security tools..."
TOOLS=("nmap" "sqlmap" "nikto" "gobuster")
for tool in "${TOOLS[@]}"; do
    if docker run --rm vxcontrol/kali-linux:latest which "$tool" &> /dev/null; then
        print_success "$tool is available"
    else
        print_warning "$tool not found"
    fi
done

# Check if docker-compose is available
if command -v docker-compose &> /dev/null; then
    print_status "Docker Compose detected"
    
    # Ask user if they want to restart services
    echo ""
    read -p "Do you want to restart PentAGI services with the new configuration? (y/N): " -n 1 -r
    echo
    
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        print_status "Stopping current services..."
        docker-compose down
        
        print_status "Starting services with new configuration..."
        docker-compose up -d
        
        print_status "Checking service status..."
        sleep 5
        docker-compose ps
        
        print_success "Services restarted successfully"
    else
        print_warning "Services not restarted. Run 'docker-compose down && docker-compose up -d' to apply changes."
    fi
else
    print_warning "Docker Compose not found. Please restart PentAGI manually to apply changes."
fi

# Summary
echo ""
echo "🎉 Setup Complete!"
echo "=================="
echo ""
print_success "vxcontrol Docker image is now configured as default"
print_success "ZAP CLI and other security tools should now work reliably"
print_success "Your enhanced reports will include better reconnaissance data"
echo ""
print_status "Configuration applied:"
echo "  DOCKER_DEFAULT_IMAGE=vxcontrol/kali-linux:latest"
echo "  DOCKER_DEFAULT_IMAGE_FOR_PENTEST=vxcontrol/kali-linux:latest"
echo ""
print_status "Next steps:"
echo "  1. Test a penetration testing flow to verify ZAP CLI works"
echo "  2. Check that your reports now include comprehensive scan results"
echo "  3. Monitor for any remaining tool-related issues"
echo ""
print_status "If you encounter issues, check the troubleshooting guide in:"
echo "  docs/vxcontrol-docker-setup.md"
echo ""
print_success "Happy penetration testing! 🔐"
