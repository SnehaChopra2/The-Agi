package ollama

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"pentagi/pkg/config"
	"pentagi/pkg/providers/provider"

	"github.com/vxcontrol/langchaingo/llms"
	"github.com/vxcontrol/langchaingo/llms/ollama"
	"github.com/vxcontrol/langchaingo/llms/streaming"
)

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Model configurations for different task types
const (
    // Primary model for general tasks with 128K context
    OllamaGeneralModel = "llama3.1:8b"
    
    // Code analysis model - using 8b instead of 13b for 8GB RAM systems
    OllamaCodeModel = "llama3.1:8b"
    
    // Quick tasks model for summarization and simple tasks
    OllamaQuickModel = "mistral:7b"
    
    // Complex analysis model - using 8b instead of 70b for 8GB RAM systems
    OllamaComplexModel = "llama3.1:8b"
    
    // Fallback model if specific model is not available
    OllamaFallbackModel = "llama3.1:8b"
)// TaskType represents different types of tasks for model selection
type TaskType string

const (
	TaskTypeGeneral   TaskType = "general"
	TaskTypeCode      TaskType = "code"
	TaskTypeQuick     TaskType = "quick"
	TaskTypeComplex   TaskType = "complex"
	TaskTypePentester TaskType = "pentester"
	TaskTypeAnalysis  TaskType = "analysis"
)

type ollamaProvider struct {
	llm     *ollama.LLM
	baseURL string
	options map[provider.ProviderOptionsType][]llms.CallOption
	
	// Model mapping for different task types
	modelMap map[TaskType]string
	
	// Health check configuration
	healthCheckInterval time.Duration
	lastHealthCheck     time.Time
	isHealthy           bool
}

func New(cfg *config.Config) (provider.Provider, error) {
	baseURL := cfg.OllamaServerURL
	if baseURL == "" {
		baseURL = "http://localhost:11434" // Default Ollama URL
	}

	httpClient := http.DefaultClient
	if cfg.ProxyURL != "" {
		httpClient = &http.Client{
			Transport: &http.Transport{
				Proxy: func(req *http.Request) (*url.URL, error) {
					return url.Parse(cfg.ProxyURL)
				},
			},
		}
	}

	client, err := ollama.New(
		ollama.WithServerURL(baseURL),
		ollama.WithModel(OllamaGeneralModel),
		ollama.WithHTTPClient(httpClient),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create Ollama client: %w", err)
	}

	// Initialize model mapping
	modelMap := map[TaskType]string{
		TaskTypeGeneral:   OllamaGeneralModel,
		TaskTypeCode:      OllamaCodeModel,
		TaskTypeQuick:     OllamaQuickModel,
		TaskTypeComplex:   OllamaComplexModel,
		TaskTypePentester: OllamaGeneralModel, // Use general model for pentesting
		TaskTypeAnalysis:  OllamaCodeModel,    // Use code model for analysis
	}

	// Override models from config if specified
	if cfg.OllamaGeneralModel != "" {
		modelMap[TaskTypeGeneral] = cfg.OllamaGeneralModel
	}
	if cfg.OllamaCodeModel != "" {
		modelMap[TaskTypeCode] = cfg.OllamaCodeModel
	}
	if cfg.OllamaQuickModel != "" {
		modelMap[TaskTypeQuick] = cfg.OllamaQuickModel
	}
	if cfg.OllamaComplexModel != "" {
		modelMap[TaskTypeComplex] = cfg.OllamaComplexModel
	}

	// Define call options for different provider option types
	options := make(map[provider.ProviderOptionsType][]llms.CallOption)

	// Simple tasks - use quick model with moderate creativity
	simpleOptions := []llms.CallOption{
		llms.WithTemperature(0.3),
		llms.WithTopP(0.8),
		llms.WithN(1),
		llms.WithMaxTokens(2048),
	}

	// Agent tasks - use general model with balanced settings
	agentOptions := []llms.CallOption{
		llms.WithTemperature(0.5),
		llms.WithTopP(0.9),
		llms.WithN(1),
		llms.WithMaxTokens(4096),
	}

	// Assistant tasks - use general model with higher token limit
	assistantOptions := []llms.CallOption{
		llms.WithTemperature(0.4),
		llms.WithTopP(0.9),
		llms.WithN(1),
		llms.WithMaxTokens(6144),
	}

	// Creative tasks - higher temperature for creativity
	creativeOptions := []llms.CallOption{
		llms.WithTemperature(0.7),
		llms.WithTopP(0.9),
		llms.WithN(1),
		llms.WithMaxTokens(4096),
	}

	// Deterministic tasks - low temperature for consistency
	deterministicOptions := []llms.CallOption{
		llms.WithTemperature(0.1),
		llms.WithTopP(0.5),
		llms.WithN(1),
		llms.WithMaxTokens(8192),
	}

	// Code analysis tasks - use code model with deterministic settings
	codeOptions := []llms.CallOption{
		llms.WithTemperature(0.2),
		llms.WithTopP(0.7),
		llms.WithN(1),
		llms.WithMaxTokens(8192),
	}

	// Map provider option types to call options and models
	options[provider.OptionsTypeSimple] = simpleOptions
	options[provider.OptionsTypeSimpleJSON] = append(simpleOptions, llms.WithJSONMode())
	options[provider.OptionsTypeAgent] = agentOptions
	options[provider.OptionsTypeAssistant] = assistantOptions
	options[provider.OptionsTypeGenerator] = creativeOptions
	options[provider.OptionsTypeRefiner] = assistantOptions
	options[provider.OptionsTypeAdviser] = assistantOptions
	options[provider.OptionsTypeReflector] = agentOptions
	options[provider.OptionsTypeSearcher] = simpleOptions
	options[provider.OptionsTypeEnricher] = creativeOptions
	options[provider.OptionsTypeCoder] = codeOptions
	options[provider.OptionsTypeInstaller] = codeOptions
	options[provider.OptionsTypePentester] = agentOptions

	return &ollamaProvider{
		llm:                 client,
		baseURL:             baseURL,
		options:             options,
		modelMap:            modelMap,
		healthCheckInterval: 5 * time.Minute,
		isHealthy:           true,
	}, nil
}

func (p *ollamaProvider) Type() provider.ProviderType {
	return provider.ProviderOllama
}

// selectModelForTask determines the best model based on the task type
func (p *ollamaProvider) selectModelForTask(opt provider.ProviderOptionsType) string {
	var taskType TaskType

    // Map provider options to task types for intelligent model selection
    switch opt {
    case provider.OptionsTypeCoder, provider.OptionsTypeInstaller:
        taskType = TaskTypeCode        // Uses codellama:13b
    case provider.OptionsTypeSimple, provider.OptionsTypeSimpleJSON, 
         provider.OptionsTypeSearcher, provider.OptionsTypeEnricher:
        taskType = TaskTypeQuick       // Uses mistral:7b
    case provider.OptionsTypeGenerator, provider.OptionsTypeRefiner:
        taskType = TaskTypeComplex     // Uses llama3.1:8b
    case provider.OptionsTypePentester:
        taskType = TaskTypePentester   // Uses llama3.1:8b
    case provider.OptionsTypeAdviser, provider.OptionsTypeAssistant:
        taskType = TaskTypeGeneral     // Uses llama3.1:8b
    default:
        taskType = TaskTypeGeneral     // Uses llama3.1:8b
    }	model, exists := p.modelMap[taskType]
	if !exists {
		return OllamaFallbackModel
	}

	return model
}

func (p *ollamaProvider) Model(opt provider.ProviderOptionsType) string {
	return p.selectModelForTask(opt)
}

// healthCheck performs a simple health check against the Ollama server
func (p *ollamaProvider) healthCheck(ctx context.Context) error {
	if time.Since(p.lastHealthCheck) < p.healthCheckInterval && p.isHealthy {
		return nil
	}

	// Simple health check - try to call the model with a minimal prompt
	_, err := p.llm.Call(ctx, "ping", llms.WithModel(OllamaFallbackModel), llms.WithMaxTokens(10))
	p.lastHealthCheck = time.Now()
	p.isHealthy = err == nil

	if err != nil {
		return fmt.Errorf("Ollama health check failed: %w", err)
	}

	return nil
}

func (p *ollamaProvider) GetUsage(info map[string]any) (int64, int64) {
	// Ollama doesn't provide usage statistics in the same way as OpenAI
	// Return 0 for both input and output tokens since it's local/free
	return 0, 0
}

func (p *ollamaProvider) Call(
	ctx context.Context,
	opt provider.ProviderOptionsType,
	prompt string,
) (string, error) {
	// Perform health check
	if err := p.healthCheck(ctx); err != nil {
		return "", err
	}

	// Select appropriate model for the task
	model := p.selectModelForTask(opt)
	
	// Debug logging
	fmt.Printf("DEBUG: Using model %s for option type %v\n", model, opt)
	fmt.Printf("DEBUG: Prompt: %s\n", prompt[:min(200, len(prompt))])
	
	// Get call options
	callOptions, exists := p.options[opt]
	if !exists {
		callOptions = p.options[provider.OptionsTypeAgent] // Default fallback
	}

	// Add model selection to call options
	finalOptions := append(callOptions, llms.WithModel(model))

	response, err := p.llm.Call(ctx, prompt, finalOptions...)
	if err != nil {
		// If the selected model fails, try with fallback model
		if model != OllamaFallbackModel {
			fallbackOptions := append(callOptions, llms.WithModel(OllamaFallbackModel))
			response, err = p.llm.Call(ctx, prompt, fallbackOptions...)
			if err == nil {
				fmt.Printf("DEBUG: Fell back to model %s\n", OllamaFallbackModel)
			}
		}
	}
	
	fmt.Printf("DEBUG: Response: %s\n", response[:min(100, len(response))])
	return response, err
}

func (p *ollamaProvider) CallEx(
	ctx context.Context,
	opt provider.ProviderOptionsType,
	chain []llms.MessageContent,
	streamCb streaming.Callback,
) (*llms.ContentResponse, error) {
	// Perform health check
	if err := p.healthCheck(ctx); err != nil {
		return nil, err
	}

	// Select appropriate model for the task
	model := p.selectModelForTask(opt)
	
	// Get call options
	callOptions, exists := p.options[opt]
	if !exists {
		callOptions = p.options[provider.OptionsTypeAgent] // Default fallback
	}

	// Add model selection to call options
	finalOptions := append(callOptions, llms.WithModel(model))
	if streamCb != nil {
		finalOptions = append(finalOptions, llms.WithStreamingFunc(streamCb))
	}

	response, err := p.llm.GenerateContent(ctx, chain, finalOptions...)
	if err != nil {
		// If the selected model fails, try with fallback model
		if model != OllamaFallbackModel {
			fallbackOptions := append(callOptions, llms.WithModel(OllamaFallbackModel))
			if streamCb != nil {
				fallbackOptions = append(fallbackOptions, llms.WithStreamingFunc(streamCb))
			}
			response, err = p.llm.GenerateContent(ctx, chain, fallbackOptions...)
		}
	}

	return response, err
}

func (p *ollamaProvider) CallWithTools(
	ctx context.Context,
	opt provider.ProviderOptionsType,
	chain []llms.MessageContent,
	tools []llms.Tool,
	streamCb streaming.Callback,
) (*llms.ContentResponse, error) {
	// Perform health check
	if err := p.healthCheck(ctx); err != nil {
		return nil, err
	}

	// Select appropriate model for the task
	model := p.selectModelForTask(opt)
	
	// Get call options
	callOptions, exists := p.options[opt]
	if !exists {
		callOptions = p.options[provider.OptionsTypeAgent] // Default fallback
	}

	// Add model selection and tools to call options
	finalOptions := append(callOptions, llms.WithModel(model), llms.WithTools(tools))
	if streamCb != nil {
		finalOptions = append(finalOptions, llms.WithStreamingFunc(streamCb))
	}

	response, err := p.llm.GenerateContent(ctx, chain, finalOptions...)
	if err != nil {
		// If the selected model fails, try with fallback model
		if model != OllamaFallbackModel {
			fallbackOptions := append(callOptions, 
				llms.WithModel(OllamaFallbackModel), 
				llms.WithTools(tools))
			if streamCb != nil {
				fallbackOptions = append(fallbackOptions, llms.WithStreamingFunc(streamCb))
			}
			response, err = p.llm.GenerateContent(ctx, chain, fallbackOptions...)
		}
	}

	return response, err
}

// GetAvailableModels returns a list of available models from the Ollama server
func (p *ollamaProvider) GetAvailableModels(ctx context.Context) ([]string, error) {
	// This would need to be implemented based on Ollama's API
	// For now, return the configured models
	models := make([]string, 0, len(p.modelMap))
	for _, model := range p.modelMap {
		models = append(models, model)
	}
	return models, nil
}

// SwitchModel dynamically switches to a different model for a specific task type
func (p *ollamaProvider) SwitchModel(taskType TaskType, newModel string) {
	p.modelMap[taskType] = newModel
}