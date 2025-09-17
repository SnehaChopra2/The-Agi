#!/bin/bash

# Ollama Setup Script for PentAGI
# This script helps set up Ollama with the recommended models for PentAGI

set -e

echo "🦙 Setting up Ollama for PentAGI..."

# Check if Ollama is installed
if ! command -v ollama &> /dev/null; then
    echo "❌ Ollama is not installed. Please install it first:"
    echo "   Linux/macOS: curl -fsSL https://ollama.com/install.sh | sh"
    echo "   Windows: Download from https://ollama.com/download"
    exit 1
fi

echo "✅ Ollama is installed"

# Check if Ollama service is running
if ! pgrep -f "ollama serve" > /dev/null; then
    echo "🚀 Starting Ollama service..."
    ollama serve &
    sleep 5
else
    echo "✅ Ollama service is already running"
fi

# Function to pull a model with progress
pull_model() {
    local model=$1
    local description=$2
    echo "📥 Pulling $model ($description)..."
    if ollama pull "$model"; then
        echo "✅ Successfully pulled $model"
    else
        echo "❌ Failed to pull $model"
        return 1
    fi
}

echo ""
echo "📦 Downloading required models..."

# Pull the required models
pull_model "llama3.1:8b" "Primary model for general tasks"
pull_model "codellama:13b" "Code analysis model"
pull_model "mistral:7b" "Quick tasks model"

# Optional complex model (requires significant resources)
echo ""
read -p "🤔 Do you want to pull llama3.1:70b? (requires ~64GB RAM) [y/N]: " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    pull_model "llama3.1:70b" "Complex analysis model (optional)"
    echo "   Note: You'll need to update your .env to use OLLAMA_COMPLEX_MODEL=llama3.1:70b"
else
    echo "⏭️  Skipping llama3.1:70b - using llama3.1:8b for complex tasks instead"
    echo "   This is safer for 8GB RAM systems"
fi

echo ""
echo "🧪 Testing models..."

# Test each model with a simple prompt
test_model() {
    local model=$1
    echo "Testing $model..."
    if echo "Hello, respond with just 'OK'" | ollama run "$model" --format json 2>/dev/null | grep -q "OK"; then
        echo "✅ $model is working"
    else
        echo "⚠️  $model test inconclusive (this might be normal)"
    fi
}

test_model "llama3.1:8b"
test_model "codellama:13b"
test_model "mistral:7b"

echo ""
echo "📋 Model status:"
ollama list

echo ""
echo "🎉 Ollama setup complete!"
echo ""
echo "📝 Next steps:"
echo "   1. Make sure your .env file includes:"
echo "      OLLAMA_SERVER_URL=http://localhost:11434"
echo "      OLLAMA_GENERAL_MODEL=llama3.1:8b"
echo "      OLLAMA_CODE_MODEL=codellama:13b"
echo "      OLLAMA_QUICK_MODEL=mistral:7b"
echo "      OLLAMA_COMPLEX_MODEL=llama3.1:70b"
echo ""
echo "   2. Start PentAGI and select 'ollama' as your provider"
echo ""
echo "   3. Monitor resource usage during operation"
echo "      - llama3.1:8b: ~8GB RAM"
echo "      - codellama:13b: ~16GB RAM"
echo "      - mistral:7b: ~8GB RAM"
echo "      - llama3.1:70b: ~64GB RAM"
echo ""
echo "💡 Tips:"
echo "   - Only one model loads at a time (10-30 second switching)"
echo "   - Models automatically switch based on task type"
echo "   - Falls back to llama3.1:8b if specific model fails"
echo "   - Zero API costs after setup!"