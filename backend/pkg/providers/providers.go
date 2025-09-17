package providers

import (
	"context"
	"crypto/rand"
	"fmt"
	"math"
	"math/big"
	"os"
	"strings"
	"sync/atomic"

	"pentagi/pkg/config"
	"pentagi/pkg/csum"
	"pentagi/pkg/database"
	"pentagi/pkg/docker"
	obs "pentagi/pkg/observability"
	"pentagi/pkg/providers/anthropic"
	"pentagi/pkg/providers/custom"
	"pentagi/pkg/providers/embeddings"
	"pentagi/pkg/providers/ollama"
	"pentagi/pkg/providers/openai"
	"pentagi/pkg/providers/provider"
	"pentagi/pkg/templates"
	"pentagi/pkg/tools"

	"github.com/sirupsen/logrus"
)

const deltaCallCounter = 10000
const debugOllamaProvider = true // Force rebuild flag

const pentestDockerImage = "vxcontrol/kali-linux"

type ProviderController interface {
	NewFlowProvider(
		ctx context.Context,
		db database.Querier,
		prvtype provider.ProviderType,
		prompter templates.Prompter,
		executor tools.FlowToolsExecutor,
		flowID int64,
		input string,
	) (FlowProvider, error)
	LoadFlowProvider(
		db database.Querier,
		prvtype provider.ProviderType,
		prompter templates.Prompter,
		executor tools.FlowToolsExecutor,
		flowID int64,
		image, language, title string,
	) (FlowProvider, error)
	NewAssistantProvider(
		ctx context.Context,
		db database.Querier,
		prvtype provider.ProviderType,
		prompter templates.Prompter,
		executor tools.FlowToolsExecutor,
		assistantID, flowID int64,
		image, input string,
		streamCb StreamMessageHandler,
	) (AssistantProvider, error)
	LoadAssistantProvider(
		db database.Querier,
		prvtype provider.ProviderType,
		prompter templates.Prompter,
		executor tools.FlowToolsExecutor,
		assistantID, flowID int64,
		image, language, title string,
		streamCb StreamMessageHandler,
	) (AssistantProvider, error)
	Get(ptype provider.ProviderType) (provider.Provider, error)
	Embedder() embeddings.Embedder
	List() provider.ProvidersList
	ListStrings() []string
}

type providerController struct {
	docker   docker.DockerClient
	publicIP string
	embedder embeddings.Embedder

	startCallNumber *atomic.Int64

	defaultDockerImageForPentest string

	summarizerAgent     csum.Summarizer
	summarizerAssistant csum.Summarizer

	provider.Providers
}

func NewProviderController(cfg *config.Config, docker docker.DockerClient) (ProviderController, error) {
	// Write debug to file to bypass stdout issues
	if debugFile, err := os.Create("/tmp/pentagi_debug.log"); err == nil {
		debugFile.WriteString("=== DEBUG: NewProviderController called ===\n")
		debugFile.Close()
	}
	fmt.Println("=== DEBUG: NewProviderController function called ===")
	if cfg == nil {
		return nil, fmt.Errorf("config is required")
	}

	embedder, err := embeddings.New(cfg)
	if err != nil {
		logrus.WithError(err).Errorf("failed to create embedder '%s'", cfg.EmbeddingProvider)
	}

	providers := make(provider.Providers)

	if cfg.OpenAIKey != "" {
		provider, err := openai.New(cfg)
		if err != nil {
			return nil, fmt.Errorf("failed to create openai provider: %w", err)
		}

		providers[provider.Type()] = provider
	}

	if cfg.LLMServerURL != "" && (cfg.LLMServerModel != "" || cfg.LLMServerConfig != "") {
		provider, err := custom.New(cfg)
		if err != nil {
			return nil, fmt.Errorf("failed to create custom provider: %w", err)
		}

		providers[provider.Type()] = provider
	}

	if cfg.AnthropicAPIKey != "" {
		provider, err := anthropic.New(cfg)
		if err != nil {
			return nil, fmt.Errorf("failed to create anthropic provider: %w", err)
		}

		providers[provider.Type()] = provider
	}

	// Debug logging for Ollama provider registration
	fmt.Println("DEBUG: Starting provider registration")
	fmt.Printf("DEBUG: OLLAMA_SERVER_URL = '%s'\n", cfg.OllamaServerURL)
	logrus.WithField("ollama_url", cfg.OllamaServerURL).Info("Checking Ollama provider registration")
	if cfg.OllamaServerURL != "" {
		fmt.Println("DEBUG: OLLAMA_SERVER_URL is not empty, registering Ollama provider...")
		logrus.Info("Registering Ollama provider...")
		provider, err := ollama.New(cfg)
		if err != nil {
			fmt.Printf("DEBUG: Failed to create Ollama provider: %v\n", err)
			logrus.WithError(err).Error("Failed to create Ollama provider")
			// Don't return error - just skip registering Ollama provider
			fmt.Println("DEBUG: Continuing without Ollama provider due to error")
		} else {
			providers[provider.Type()] = provider
			fmt.Printf("DEBUG: Successfully registered Ollama provider with type: %s\n", provider.Type())
			logrus.Info("Successfully registered Ollama provider")
		}
	} else {
		fmt.Println("DEBUG: OLLAMA_SERVER_URL is empty, not registering Ollama provider")
		logrus.Warn("OLLAMA_SERVER_URL is empty, not registering Ollama provider")
	}

	summarizerAgent := csum.NewSummarizer(csum.SummarizerConfig{
		PreserveLast:   cfg.SummarizerPreserveLast,
		UseQA:          cfg.SummarizerUseQA,
		SummHumanInQA:  cfg.SummarizerSumHumanInQA,
		LastSecBytes:   cfg.SummarizerLastSecBytes,
		MaxBPBytes:     cfg.SummarizerMaxBPBytes,
		MaxQASections:  cfg.SummarizerMaxQASections,
		MaxQABytes:     cfg.SummarizerMaxQABytes,
		KeepQASections: cfg.SummarizerKeepQASections,
	})

	summarizerAssistant := csum.NewSummarizer(csum.SummarizerConfig{
		PreserveLast:   cfg.AssistantSummarizerPreserveLast,
		UseQA:          true,
		SummHumanInQA:  false,
		LastSecBytes:   cfg.AssistantSummarizerLastSecBytes,
		MaxBPBytes:     cfg.AssistantSummarizerMaxBPBytes,
		MaxQASections:  cfg.AssistantSummarizerMaxQASections,
		MaxQABytes:     cfg.AssistantSummarizerMaxQABytes,
		KeepQASections: cfg.AssistantSummarizerKeepQASections,
	})

	fmt.Printf("DEBUG: Final providers map contains %d providers:\n", len(providers))
	for providerType := range providers {
		fmt.Printf("DEBUG: - Provider: %s\n", providerType)
	}

	return &providerController{
		docker:   docker,
		publicIP: cfg.DockerPublicIP,
		embedder: embedder,

		startCallNumber: newAtomicInt64(0), // 0 means to make it random

		defaultDockerImageForPentest: cfg.DockerDefaultImageForPentest,

		summarizerAgent:     summarizerAgent,
		summarizerAssistant: summarizerAssistant,

		Providers: providers,
	}, nil
}

func (pc *providerController) NewFlowProvider(
	ctx context.Context,
	db database.Querier,
	prvtype provider.ProviderType,
	prompter templates.Prompter,
	executor tools.FlowToolsExecutor,
	flowID int64,
	input string,
) (FlowProvider, error) {
	ctx, span := obs.Observer.NewSpan(ctx, obs.SpanKindInternal, "providers.NewFlowProvider")
	defer span.End()

	prv, err := pc.Get(prvtype)
	if err != nil {
		return nil, fmt.Errorf("failed to get provider: %w", err)
	}

	imageTmpl, err := prompter.RenderTemplate(templates.PromptTypeImageChooser, map[string]any{
		"DefaultImage":           pc.docker.GetDefaultImage(),
		"DefaultImageForPentest": pc.defaultDockerImageForPentest,
		"Input":                  input,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get primary docker image template: %w", err)
	}

	image, err := prv.Call(ctx, provider.OptionsTypeSimple, imageTmpl)
	if err != nil {
		return nil, fmt.Errorf("failed to get primary docker image: %w", err)
	}
	image = strings.ToLower(strings.TrimSpace(image))

	languageTmpl, err := prompter.RenderTemplate(templates.PromptTypeLanguageChooser, map[string]any{
		"Input": input,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get language template: %w", err)
	}

	language, err := prv.Call(ctx, provider.OptionsTypeSimple, languageTmpl)
	if err != nil {
		return nil, fmt.Errorf("failed to get language: %w", err)
	}
	language = strings.TrimSpace(language)

	titleTmpl, err := prompter.RenderTemplate(templates.PromptTypeFlowDescriptor, map[string]any{
		"Input":       input,
		"Lang":        language,
		"CurrentTime": getCurrentTime(),
		"N":           20,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get flow title template: %w", err)
	}

	title, err := prv.Call(ctx, provider.OptionsTypeSimple, titleTmpl)
	if err != nil {
		return nil, fmt.Errorf("failed to get flow title: %w", err)
	}
	title = strings.TrimSpace(title)

	fp := &flowProvider{
		db:          db,
		embedder:    pc.embedder,
		flowID:      flowID,
		publicIP:    pc.publicIP,
		callCounter: newAtomicInt64(pc.startCallNumber.Add(deltaCallCounter)),
		image:       image,
		title:       title,
		language:    language,
		prompter:    prompter,
		executor:    executor,
		summarizer:  pc.summarizerAgent,
		Provider:    prv,
	}

	return fp, nil
}

func (pc *providerController) LoadFlowProvider(
	db database.Querier,
	prvtype provider.ProviderType,
	prompter templates.Prompter,
	executor tools.FlowToolsExecutor,
	flowID int64,
	image, language, title string,
) (FlowProvider, error) {
	prv, err := pc.Get(prvtype)
	if err != nil {
		return nil, fmt.Errorf("failed to get provider: %w", err)
	}

	fp := &flowProvider{
		db:          db,
		embedder:    pc.embedder,
		flowID:      flowID,
		publicIP:    pc.publicIP,
		callCounter: newAtomicInt64(pc.startCallNumber.Add(deltaCallCounter)),
		image:       image,
		title:       title,
		language:    language,
		prompter:    prompter,
		executor:    executor,
		summarizer:  pc.summarizerAgent,
		Provider:    prv,
	}

	return fp, nil
}

func (pc *providerController) Embedder() embeddings.Embedder {
	return pc.embedder
}

func (pc *providerController) NewAssistantProvider(
	ctx context.Context,
	db database.Querier,
	prvtype provider.ProviderType,
	prompter templates.Prompter,
	executor tools.FlowToolsExecutor,
	assistantID, flowID int64,
	image, input string,
	streamCb StreamMessageHandler,
) (AssistantProvider, error) {
	ctx, span := obs.Observer.NewSpan(ctx, obs.SpanKindInternal, "providers.NewAssistantProvider")
	defer span.End()

	prv, err := pc.Get(prvtype)
	if err != nil {
		return nil, fmt.Errorf("failed to get provider: %w", err)
	}

	languageTmpl, err := prompter.RenderTemplate(templates.PromptTypeLanguageChooser, map[string]any{
		"Input": input,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get language template: %w", err)
	}

	language, err := prv.Call(ctx, provider.OptionsTypeSimple, languageTmpl)
	if err != nil {
		return nil, fmt.Errorf("failed to get language: %w", err)
	}
	language = strings.TrimSpace(language)

	titleTmpl, err := prompter.RenderTemplate(templates.PromptTypeFlowDescriptor, map[string]any{
		"Input":       input,
		"Lang":        language,
		"CurrentTime": getCurrentTime(),
		"N":           20,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get flow title template: %w", err)
	}

	title, err := prv.Call(ctx, provider.OptionsTypeSimple, titleTmpl)
	if err != nil {
		return nil, fmt.Errorf("failed to get flow title: %w", err)
	}
	title = strings.TrimSpace(title)

	ap := &assistantProvider{
		id:         assistantID,
		summarizer: pc.summarizerAssistant,
		fp: flowProvider{
			db:          db,
			embedder:    pc.embedder,
			flowID:      flowID,
			publicIP:    pc.publicIP,
			callCounter: newAtomicInt64(pc.startCallNumber.Add(deltaCallCounter)),
			image:       image,
			title:       title,
			language:    language,
			prompter:    prompter,
			executor:    executor,
			streamCb:    streamCb,
			summarizer:  pc.summarizerAgent,
			Provider:    prv,
		},
	}

	return ap, nil
}

func (pc *providerController) LoadAssistantProvider(
	db database.Querier,
	prvtype provider.ProviderType,
	prompter templates.Prompter,
	executor tools.FlowToolsExecutor,
	assistantID, flowID int64,
	image, language, title string,
	streamCb StreamMessageHandler,
) (AssistantProvider, error) {
	prv, err := pc.Get(prvtype)
	if err != nil {
		return nil, fmt.Errorf("failed to get provider: %w", err)
	}

	ap := &assistantProvider{
		id:         assistantID,
		summarizer: pc.summarizerAssistant,
		fp: flowProvider{
			db:          db,
			embedder:    pc.embedder,
			flowID:      flowID,
			publicIP:    pc.publicIP,
			callCounter: newAtomicInt64(pc.startCallNumber.Add(deltaCallCounter)),
			image:       image,
			title:       title,
			language:    language,
			prompter:    prompter,
			executor:    executor,
			streamCb:    streamCb,
			summarizer:  pc.summarizerAgent,
			Provider:    prv,
		},
	}

	return ap, nil
}

func newAtomicInt64(seed int64) *atomic.Int64 {
	var number atomic.Int64

	if seed == 0 {
		bigID, err := rand.Int(rand.Reader, big.NewInt(math.MaxInt64))
		if err != nil {
			return &number
		}
		seed = bigID.Int64()
	}

	number.Store(seed)
	return &number
}
