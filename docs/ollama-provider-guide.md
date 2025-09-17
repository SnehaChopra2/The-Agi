# Ollama Provider for PentAGI

This document describes the custom Ollama LLM provider implementation for PentAGI, which enables local model execution with dynamic model selection based on task complexity.

## Overview

The Ollama provider supports multiple local models optimized for different penetration testing tasks:

- **Primary Model**: `llama3.1:8b-instruct` - General tasks, 128K context
- **Code Analysis**: `codellama:13b-instruct` - Security analysis, code review
- **Quick Tasks**: `mistral:7b-instruct` - Summarization, simple tasks
- **Complex Analysis**: `llama3.1:70b-instruct` - Deep reasoning (optional)

## Benefits

- ✅ **Zero API Costs** - No per-token charges after initial setup
- ✅ **No Rate Limits** - Process all 50+ subtasks simultaneously
- ✅ **High Context** - 128K token context with Llama 3.1
- ✅ **Privacy** - All data remains local
- ✅ **Flexibility** - Task-specific model selection
- ✅ **Scalability** - Support for 50+ concurrent users

## Architecture

### Dynamic Model Selection

The provider automatically selects the optimal model based on task type:

```go
// Task Type → Model Mapping
TaskTypeGeneral   → llama3.1:8b-instruct     // Subtask generation, refinement
TaskTypeCode      → codellama:13b-instruct   // Code analysis, security review
TaskTypeQuick     → mistral:7b-instruct      // Search, summarization
TaskTypeComplex   → llama3.1:70b-instruct    // Deep analysis (optional)
TaskTypePentester → llama3.1:8b-instruct     // Penetration testing tasks
```

### Provider Options Mapping

```go
// PentAGI Option Types → Task Types
OptionsTypeCoder      → TaskTypeCode      (codellama:13b)
OptionsTypeInstaller  → TaskTypeCode      (codellama:13b)
OptionsTypeSimple     → TaskTypeQuick     (mistral:7b)
OptionsTypeSearcher   → TaskTypeQuick     (mistral:7b)
OptionsTypeGenerator  → TaskTypeComplex   (llama3.1:70b)
OptionsTypeRefiner    → TaskTypeComplex   (llama3.1:70b)
OptionsTypePentester  → TaskTypePentester (llama3.1:8b)
// ... others default to TaskTypeGeneral (llama3.1:8b)
```

## Setup Instructions

### 1. Install Ollama

```bash
# Linux/macOS
curl -fsSL https://ollama.com/install.sh | sh

# Windows
# Download from https://ollama.com/download
```

### 2. Run Setup Script

```bash
./setup-ollama.sh
```

This script will:
- Check Ollama installation
- Start Ollama service
- Pull required models
- Test model functionality

### 3. Manual Model Installation

```bash
# Required models
ollama pull llama3.1:8b-instruct
ollama pull codellama:13b-instruct
ollama pull mistral:7b-instruct

# Optional (requires 64GB+ RAM)
ollama pull llama3.1:70b-instruct
```

### 4. Configuration

Add to your `.env` file:

```env
# Ollama Configuration
OLLAMA_SERVER_URL=http://localhost:11434
OLLAMA_GENERAL_MODEL=llama3.1:8b-instruct
OLLAMA_CODE_MODEL=codellama:13b-instruct
OLLAMA_QUICK_MODEL=mistral:7b-instruct
OLLAMA_COMPLEX_MODEL=llama3.1:70b-instruct
```

## Resource Requirements

| Model | RAM Required | Use Case | Speed |
|-------|-------------|----------|-------|
| llama3.1:8b-instruct | ~8GB | General tasks | Fast |
| codellama:13b-instruct | ~16GB | Code analysis | Medium |
| mistral:7b-instruct | ~8GB | Quick tasks | Fastest |
| llama3.1:70b-instruct | ~64GB | Complex analysis | Slow |

### Recommended System Specs

- **Minimum**: 16GB RAM (without 70B model)
- **Recommended**: 32GB RAM (with 70B model)
- **Optimal**: 64GB+ RAM (full capabilities)

## Usage

### In PentAGI

1. Start Ollama service: `ollama serve`
2. Configure environment variables
3. Select "ollama" as provider in PentAGI
4. The provider automatically selects appropriate models

### Model Switching

Models are loaded dynamically based on task requirements:

- **Switching Time**: 10-30 seconds
- **Memory**: Only one model loaded at a time
- **Fallback**: Automatic fallback to llama3.1:8b if model fails

## Implementation Details

### Health Checks

The provider includes automatic health monitoring:

```go
// Health check every 5 minutes
healthCheckInterval: 5 * time.Minute
```

### Error Handling

- **Model Failure**: Automatic fallback to llama3.1:8b-instruct
- **Connection Issues**: Health check retry logic
- **Resource Constraints**: Graceful degradation

### Performance Optimizations

- **Connection Pooling**: Reuse HTTP connections
- **Model Caching**: Keep last used model in memory
- **Resource Monitoring**: Track model loading status

## Monitoring

### Health Status

```bash
# Check Ollama status
curl http://localhost:11434/api/tags

# List loaded models
ollama list
```

### Performance Metrics

Monitor system resources during operation:

```bash
# CPU/Memory usage
htop

# GPU usage (if applicable)
nvidia-smi
```

## Troubleshooting

### Common Issues

1. **Model Not Found**
   ```bash
   ollama pull llama3.1:8b-instruct
   ```

2. **Out of Memory**
   - Remove 70B model: `ollama rm llama3.1:70b-instruct`
   - Use only 7B/8B models

3. **Connection Refused**
   ```bash
   ollama serve
   ```

4. **Slow Performance**
   - Check available RAM
   - Consider using only smaller models
   - Monitor swap usage

### Logs

Check Ollama logs for debugging:

```bash
# Ollama service logs
journalctl -u ollama

# PentAGI logs
tail -f /path/to/pentagi/logs
```

## Migration from OpenAI

### Configuration Changes

1. **Backup Current Config**
   ```bash
   cp .env .env.backup
   ```

2. **Update Provider**
   ```env
   # Change from openai to ollama
   DEFAULT_PROVIDER=ollama
   ```

3. **Fallback Option**
   ```env
   # Keep OpenAI as fallback
   OPEN_AI_KEY=your_key
   FALLBACK_PROVIDER=openai
   ```

### Performance Comparison

| Metric | OpenAI | Ollama |
|--------|---------|---------|
| Cost/1M tokens | $0.15-$60 | $0 |
| Rate Limits | Yes | No |
| Latency | 1-3s | 2-10s |
| Context | 128K max | 128K |
| Privacy | External | Local |

## Advanced Configuration

### Custom Model Configuration

Create custom model mappings:

```go
// In ollama.go
modelMap := map[TaskType]string{
    TaskTypeGeneral: "custom-general-model",
    TaskTypeCode:    "custom-code-model",
    // ...
}
```

### Load Balancing

For high-concurrency scenarios:

```yaml
# docker-compose-ollama.yml
version: '3.8'
services:
  ollama-1:
    image: ollama/ollama
    ports: ["11434:11434"]
  ollama-2:
    image: ollama/ollama
    ports: ["11435:11434"]
```

## Security Considerations

- **Local Processing**: All data stays on your infrastructure
- **No External APIs**: Eliminates data exfiltration risks
- **Network Security**: Configure firewall rules for Ollama port
- **Access Control**: Restrict Ollama API access

## Contributing

### Adding New Models

1. Update model constants in `ollama.go`
2. Add configuration variables in `config.go`
3. Update model mapping logic
4. Test with representative tasks

### Provider Extensions

The provider interface supports:
- Custom model selection algorithms
- Resource usage optimization
- Advanced caching strategies
- Multi-instance load balancing

## Support

For issues and questions:

1. Check troubleshooting section
2. Review Ollama documentation
3. Submit GitHub issues with:
   - System specifications
   - Error logs
   - Reproduction steps

## Conclusion

The Ollama provider enables cost-effective, private, and scalable LLM operations for PentAGI while maintaining high performance and flexibility. The intelligent model selection ensures optimal resource utilization across different penetration testing tasks.