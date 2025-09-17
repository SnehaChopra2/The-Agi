# PentAGI + Ollama Deployment Guide

## System Requirements

### Minimum Requirements:
- **RAM**: 16GB (8GB for Ollama models + 8GB for PentAGI)
- **Storage**: 50GB free space
- **CPU**: 4+ cores (8+ recommended)
- **OS**: Linux (Ubuntu 22.04+ recommended), Windows with WSL2, or macOS

### Recommended Requirements:
- **RAM**: 32GB+ (for larger models)
- **Storage**: 100GB+ SSD
- **CPU**: 8+ cores
- **GPU**: Optional but helpful for faster inference

## Pre-Installation Steps

### 1. Install Docker
```bash
# Ubuntu/Debian
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker $USER
# Logout and login again

# Verify installation
docker --version
docker compose version
```

### 2. Install Ollama
```bash
# Linux/macOS
curl -fsSL https://ollama.com/install.sh | sh

# Or manual download from https://ollama.com/download
```

### 3. Pull Required Models
```bash
# Pull the models we configured
ollama pull llama3.1:8b
ollama pull mistral:7b

# Verify models are available
ollama list
```

## Deployment Steps

### 1. Transfer Project Files
Copy the entire `pentagi-master` folder to your target system.

### 2. Configure Environment
Edit the `.env` file and update the Ollama URL:

```bash
# Find your system's IP address
ip addr show | grep "inet " | grep -v 127.0.0.1

# Update .env file
OLLAMA_SERVER_URL=http://YOUR_SYSTEM_IP:11434
```

### 3. Configure Ollama for Network Access
```bash
# Make Ollama accessible from Docker containers
sudo systemctl edit ollama

# Add these lines:
[Service]
Environment="OLLAMA_HOST=0.0.0.0:11434"

# Restart Ollama
sudo systemctl restart ollama

# Verify it's listening on all interfaces
netstat -tlnp | grep 11434
```

### 4. Build and Run
```bash
cd pentagi-master

# Build containers
docker compose build --no-cache

# Start services
docker compose up -d

# Check logs
docker compose logs -f pentagi
```

### 5. Verify Setup
```bash
# Test Ollama connectivity from container
docker exec pentagi wget -qO- "http://YOUR_SYSTEM_IP:11434/api/tags"

# Access PentAGI web interface
https://localhost:8443
```

## Configuration Files Summary

### Key Files Modified:
1. **`.env`** - Environment variables including Ollama URL
2. **`backend/pkg/providers/ollama/ollama.go`** - Custom Ollama provider
3. **`backend/pkg/providers/providers.go`** - Provider registration
4. **`backend/pkg/templates/prompts/image_chooser.tmpl`** - Fixed prompt template

### Models Configured:
- **llama3.1:8b** - General tasks, pentesting, complex analysis
- **mistral:7b** - Quick tasks, simple queries

### Provider Options Mapping:
- Simple tasks → mistral:7b
- Code analysis → llama3.1:8b  
- Pentesting → llama3.1:8b
- Complex tasks → llama3.1:8b

## Troubleshooting

### Common Issues:

1. **"Connection refused" to Ollama**
   ```bash
   # Check Ollama is running
   sudo systemctl status ollama
   
   # Check it's listening on correct port
   netstat -tlnp | grep 11434
   
   # Test direct connection
   curl http://localhost:11434/api/tags
   ```

2. **Docker permission denied**
   ```bash
   sudo usermod -aG docker $USER
   # Logout and login again
   ```

3. **Model not found errors**
   ```bash
   # Verify models are installed
   ollama list
   
   # Pull missing models
   ollama pull llama3.1:8b
   ollama pull mistral:7b
   ```

4. **Container build fails**
   ```bash
   # Clean Docker cache
   docker system prune -af
   
   # Rebuild
   docker compose build --no-cache
   ```

## Performance Optimization

### For Better Performance:
1. **Use SSD storage** for Docker and Ollama
2. **Increase Docker memory** limit if needed
3. **Use GPU acceleration** if available:
   ```bash
   # Install NVIDIA Container Toolkit for GPU support
   # Update docker-compose.yml to use GPU
   ```

### Memory Management:
- Monitor with `docker stats`
- Adjust model selection in code if needed
- Consider using smaller models for quick tasks

## Security Notes

1. **Change default passwords** in `.env`
2. **Use HTTPS** in production
3. **Configure firewall** appropriately
4. **Keep Ollama internal** (don't expose to internet)

## Next Steps After Deployment

1. Test basic functionality
2. Create a simple pentesting task
3. Verify both models are working
4. Monitor resource usage
5. Scale resources if needed