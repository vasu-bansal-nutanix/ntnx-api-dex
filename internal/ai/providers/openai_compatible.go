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

type OpenAICompatibleProvider struct {
	baseURL string
	apiKey  string
	model   string
	client  *http.Client
}

func NewOpenAICompatibleProvider(baseURL, apiKey, model string) *OpenAICompatibleProvider {
	return &OpenAICompatibleProvider{
		baseURL: baseURL,
		apiKey:  apiKey,
		model:   model,
		client:  &http.Client{},
	}
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func (p *OpenAICompatibleProvider) GenerateOpenAPISpec(ctx context.Context, prompt string) (string, error) {
	systemPrompt := `You are an expert at generating OpenAPI 3.0 specifications. 
Given code changes and existing API documentation, generate accurate OpenAPI spec updates.
Return ONLY valid JSON following OpenAPI 3.0 schema. Do not include any markdown formatting or code blocks.`

	return p.callAPI(ctx, systemPrompt, prompt, 0.3)
}

func (p *OpenAICompatibleProvider) GenerateExamples(ctx context.Context, schema string) (string, error) {
	prompt := fmt.Sprintf(`Generate a realistic example JSON object that matches this JSON schema:
%s

Return ONLY the example JSON object, no explanation.`, schema)

	return p.callAPI(ctx, "", prompt, 0.7)
}

func (p *OpenAICompatibleProvider) EnhanceDescription(ctx context.Context, code string, currentDesc string) (string, error) {
	prompt := fmt.Sprintf(`Given this code:
%s

And current description: %s

Generate an improved, comprehensive description for the API endpoint. Be specific about parameters, responses, and behavior.`, code, currentDesc)

	return p.callAPI(ctx, "", prompt, 0.5)
}

func (p *OpenAICompatibleProvider) callAPI(ctx context.Context, systemPrompt, userPrompt string, temperature float64) (string, error) {
	messages := []chatMessage{}
	if systemPrompt != "" {
		messages = append(messages, chatMessage{
			Role:    "system",
			Content: systemPrompt,
		})
	}
	messages = append(messages, chatMessage{
		Role:    "user",
		Content: userPrompt,
	})

	reqBody := chatRequest{
		Model:       p.model,
		Messages:    messages,
		Temperature: temperature,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var chatResp chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no response from API")
	}

	content := strings.TrimSpace(chatResp.Choices[0].Message.Content)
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
