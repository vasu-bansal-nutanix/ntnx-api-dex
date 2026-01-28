package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type AnthropicProvider struct {
	apiKey string
	model  string
	client *http.Client
}

func NewAnthropicProvider(apiKey, model string) *AnthropicProvider {
	return &AnthropicProvider{
		apiKey: apiKey,
		model:  model,
		client: &http.Client{},
	}
}

func (p *AnthropicProvider) GenerateOpenAPISpec(ctx context.Context, prompt string) (string, error) {
	systemPrompt := `You are an expert at generating OpenAPI 3.0 specifications. 
Given code changes and existing API documentation, generate accurate OpenAPI spec updates.
Return ONLY valid JSON following OpenAPI 3.0 schema. Do not include any markdown formatting or code blocks.`

	return p.callAPI(ctx, systemPrompt, prompt, 4096)
}

func (p *AnthropicProvider) GenerateExamples(ctx context.Context, schema string) (string, error) {
	prompt := fmt.Sprintf(`Generate a realistic example JSON object that matches this JSON schema:
%s

Return ONLY the example JSON object, no explanation.`, schema)

	return p.callAPI(ctx, "", prompt, 2048)
}

func (p *AnthropicProvider) EnhanceDescription(ctx context.Context, code string, currentDesc string) (string, error) {
	prompt := fmt.Sprintf(`Given this code:
%s

And current description: %s

Generate an improved, comprehensive description for the API endpoint. Be specific about parameters, responses, and behavior.`, code, currentDesc)

	return p.callAPI(ctx, "", prompt, 2048)
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	System    string             `json:"system,omitempty"`
	Messages  []anthropicMessage `json:"messages"`
}

type anthropicResponse struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

func (p *AnthropicProvider) callAPI(ctx context.Context, systemPrompt, userPrompt string, maxTokens int) (string, error) {
	messages := []anthropicMessage{
		{Role: "user", Content: userPrompt},
	}

	reqBody := anthropicRequest{
		Model:     p.model,
		MaxTokens: maxTokens,
		Messages:  messages,
	}
	if systemPrompt != "" {
		reqBody.System = systemPrompt
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var apiResp anthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if len(apiResp.Content) == 0 {
		return "", fmt.Errorf("no response from API")
	}

	content := strings.TrimSpace(apiResp.Content[0].Text)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	// Validate JSON for spec generation
	if systemPrompt != "" {
		var jsonData interface{}
		if err := json.Unmarshal([]byte(content), &jsonData); err != nil {
			return "", fmt.Errorf("invalid JSON response: %w", err)
		}
	}

	return content, nil
}
