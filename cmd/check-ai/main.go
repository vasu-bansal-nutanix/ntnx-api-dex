// Command check-ai loads app config and verifies AI provider token and model
// by running a minimal GenerateOpenAPISpec call. Use it to debug AI suggestion failures.
//
//	go run ./cmd/check-ai
//	go run ./cmd/check-ai --list-models   # list Gemini models (requires GEMINI_API_KEY)
//
// Ensures .env exists in the project root (or set OPENAI_API_KEY, ANTHROPIC_API_KEY, or GEMINI_API_KEY and model env vars).
// When OPENAI_BASE_URL is set to a valid http(s) URL, the script uses that endpoint (OpenAI-compatible).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/ntnx/apidex/config"
	"github.com/ntnx/apidex/internal/ai/providers"
)

const minimalPrompt = "Return a minimal OpenAPI 3.0 path for GET /health as a single JSON object with key \"paths\"."

func main() {
	listModels := flag.Bool("list-models", false, "list available Gemini models (requires GEMINI_API_KEY)")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config load failed: %v\n", err)
		os.Exit(1)
	}

	if *listModels {
		runListGeminiModels(cfg)
		return
	}

	fmt.Println("=== AI config check ===")

	var provider providers.Provider
	var providerName, model, endpoint string
	var token string

	if cfg != nil && cfg.AI.OpenAIAPIKey != "" {
		token = cfg.AI.OpenAIAPIKey
		model = cfg.AI.OpenAIModel
		if model == "" {
			model = "gpt-4o"
		}
		baseURL := strings.TrimSpace(cfg.AI.OpenAIBaseURL)
		baseURL = strings.TrimSuffix(baseURL, "/")
		if baseURL != "" && !strings.Contains(baseURL, "#") &&
			(strings.HasPrefix(baseURL, "http://") || strings.HasPrefix(baseURL, "https://")) {
			providerName = "OpenAI-compatible"
			endpoint = baseURL
			provider = providers.NewOpenAICompatibleProvider(baseURL, cfg.AI.OpenAIAPIKey, model)
		} else {
			providerName = "OpenAI"
			endpoint = "https://api.openai.com/v1"
			if baseURL != "" && (strings.Contains(baseURL, "#") || !strings.HasPrefix(baseURL, "http")) {
				fmt.Printf("WARNING: OPENAI_BASE_URL looks invalid or like a comment (%q). Using official API.\n", baseURL)
			}
			provider = providers.NewOpenAIProvider(cfg.AI.OpenAIAPIKey, model)
		}
	} else if cfg != nil && cfg.AI.AnthropicAPIKey != "" {
		providerName = "Anthropic"
		token = cfg.AI.AnthropicAPIKey
		model = cfg.AI.AnthropicModel
		if model == "" {
			model = "claude-3-5-sonnet-20241022"
		}
		endpoint = "https://api.anthropic.com"
		provider = providers.NewAnthropicProvider(cfg.AI.AnthropicAPIKey, model)
	} else if cfg != nil && cfg.AI.GeminiAPIKey != "" {
		providerName = "Gemini"
		token = cfg.AI.GeminiAPIKey
		model = cfg.AI.GeminiModel
		if model == "" {
			model = "gemini-1.5-flash"
		}
		endpoint = "https://generativelanguage.googleapis.com/v1beta"
		provider = providers.NewGeminiProvider(cfg.AI.GeminiAPIKey, model)
	}

	if provider == nil {
		fmt.Println("Token: NOT SET")
		fmt.Println("Model: (none – no provider chosen)")
		fmt.Println()
		fmt.Println("Set OPENAI_API_KEY, ANTHROPIC_API_KEY, or GEMINI_API_KEY in .env (or environment) to run analysis.")
		os.Exit(1)
	}

	fmt.Printf("Provider: %s\n", providerName)
	fmt.Printf("Endpoint: %s\n", endpoint)
	fmt.Printf("Token:    %s (length %d)\n", maskToken(token), len(token))
	fmt.Printf("Model:    %s\n", model)
	fmt.Println()

	ctx := context.Background()
	out, err := provider.GenerateOpenAPISpec(ctx, minimalPrompt)
	if err != nil {
		fmt.Println("Test request: FAILED")
		fmt.Printf("Error: %v\n", err)
		fmt.Println()

		// When using official OpenAI, try known-good models to distinguish "wrong model" from "token/network"
		if providerName == "OpenAI" && cfg != nil && cfg.AI.OpenAIAPIKey != "" {
			tryFallbackModels(ctx, cfg.AI.OpenAIAPIKey, model)
		}
		if providerName == "OpenAI-compatible" {
			fmt.Println("If this endpoint uses different model ids, set OPENAI_MODEL to one your provider supports.")
			fmt.Println("Ensure the base URL is the API root (e.g. https://api.openai.com) without /v1.")
		}
		if strings.Contains(err.Error(), "429") || strings.Contains(err.Error(), "quota") {
			fmt.Println("429 = quota/billing: check plan and billing at https://platform.openai.com/account/billing")
		}
		fmt.Println("Common causes: invalid/expired key, quota/billing (429), wrong or deprecated model id, rate limit, network error.")
		os.Exit(1)
	}

	if out == "" {
		fmt.Println("Test request: FAILED (empty response)")
		os.Exit(1)
	}
	fmt.Println("Test request: OK")
	if len(out) <= 200 {
		fmt.Printf("Response snippet: %s\n", out)
	} else {
		fmt.Printf("Response length: %d bytes\n", len(out))
	}
}

func tryFallbackModels(ctx context.Context, apiKey, configuredModel string) {
	fmt.Println("Trying known-good models (official API):")
	for _, m := range []string{"gpt-4o", "gpt-4o-mini", "gpt-4-turbo"} {
		if m == configuredModel {
			continue
		}
		p := providers.NewOpenAIProvider(apiKey, m)
		_, err := p.GenerateOpenAPISpec(ctx, minimalPrompt)
		if err != nil {
			fmt.Printf("  %s: FAIL - %v\n", m, err)
		} else {
			fmt.Printf("  %s: OK (set OPENAI_MODEL=%s to use it)\n", m, m)
		}
	}
}

func maskToken(s string) string {
	if len(s) <= 8 {
		return "***"
	}
	return s[:4] + "…" + s[len(s)-4:]
}

func runListGeminiModels(cfg *config.Config) {
	if cfg == nil || cfg.AI.GeminiAPIKey == "" {
		fmt.Fprintf(os.Stderr, "GEMINI_API_KEY must be set to list Gemini models. Add it to .env or set it in the environment.\n")
		os.Exit(1)
	}
	ctx := context.Background()
	models, nextToken, err := providers.ListGeminiModels(ctx, cfg.AI.GeminiAPIKey, 100, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "list Gemini models: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("=== Gemini models (generateContent-capable) ===")
	for _, m := range models {
		ok := false
		for _, a := range m.SupportedGenerationMethods {
			if a == "generateContent" {
				ok = true
				break
			}
		}
		if !ok {
			continue
		}
		fmt.Printf("  %-40s %s  (in: %d, out: %d)\n", m.BaseModelID, m.DisplayName, m.InputTokenLimit, m.OutputTokenLimit)
	}
	if nextToken != "" {
		fmt.Println("  ... more pages (use API GET /api/v1/ai/gemini/models?page_token=...)")
	}
}
