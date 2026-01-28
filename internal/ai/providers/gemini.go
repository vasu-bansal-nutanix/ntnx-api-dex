package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const geminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"

// GeminiModelInfo describes a Gemini model returned by the list API.
type GeminiModelInfo struct {
	Name                        string   `json:"name"`                          // e.g. "models/gemini-1.5-flash-001"
	BaseModelID                 string   `json:"base_model_id"`                  // e.g. "gemini-1.5-flash"
	Version                     string   `json:"version,omitempty"`              // e.g. "1.5"
	DisplayName                 string   `json:"display_name,omitempty"`         // e.g. "Gemini 1.5 Flash"
	Description                 string   `json:"description,omitempty"`          // short description
	InputTokenLimit             int64    `json:"input_token_limit,omitempty"`    // max input tokens
	OutputTokenLimit            int64    `json:"output_token_limit,omitempty"`   // max output tokens
	SupportedGenerationMethods  []string `json:"supported_generation_methods,omitempty"` // e.g. ["generateContent"]
}

type geminiListModelsResponse struct {
	Models        []geminiModelRaw `json:"models"`
	NextPageToken string           `json:"nextPageToken,omitempty"`
}

type geminiModelRaw struct {
	Name                       string   `json:"name"`
	BaseModelID                string   `json:"baseModelId"`
	Version                    string   `json:"version"`
	DisplayName                string   `json:"displayName"`
	Description                string   `json:"description"`
	InputTokenLimit            int64    `json:"inputTokenLimit"`
	OutputTokenLimit           int64    `json:"outputTokenLimit"`
	SupportedGenerationMethods []string `json:"supportedGenerationMethods"`
}

// ListGeminiModels calls the Gemini API models.list endpoint and returns model metadata.
// apiKey is the Gemini API key. pageSize limits results (max 1000); pageToken is for pagination.
func ListGeminiModels(ctx context.Context, apiKey string, pageSize int, pageToken string) ([]GeminiModelInfo, string, error) {
	if apiKey == "" {
		return nil, "", fmt.Errorf("gemini: API key required to list models")
	}
	u := geminiBaseURL + "/models?key=" + url.QueryEscape(apiKey)
	if pageSize > 0 {
		u += "&pageSize=" + url.QueryEscape(fmt.Sprintf("%d", pageSize))
	}
	if pageToken != "" {
		u += "&pageToken=" + url.QueryEscape(pageToken)
	}
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, "", fmt.Errorf("gemini: list models request: %w", err)
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("gemini: list models: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("gemini: list models returned %d: %s", resp.StatusCode, string(body))
	}
	var list geminiListModelsResponse
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, "", fmt.Errorf("gemini: list models decode: %w", err)
	}
	out := make([]GeminiModelInfo, 0, len(list.Models))
	for _, m := range list.Models {
		out = append(out, GeminiModelInfo{
			Name:                       m.Name,
			BaseModelID:                m.BaseModelID,
			Version:                    m.Version,
			DisplayName:                m.DisplayName,
			Description:                m.Description,
			InputTokenLimit:            m.InputTokenLimit,
			OutputTokenLimit:           m.OutputTokenLimit,
			SupportedGenerationMethods: m.SupportedGenerationMethods,
		})
	}
	return out, list.NextPageToken, nil
}

type GeminiProvider struct {
	apiKey string
	model  string
	client *http.Client
}

func NewGeminiProvider(apiKey, model string) *GeminiProvider {
	return &GeminiProvider{
		apiKey: apiKey,
		model:  model,
		client: &http.Client{},
	}
}

func (p *GeminiProvider) GenerateOpenAPISpec(ctx context.Context, prompt string) (string, error) {
	systemPrompt := `You are an expert at generating OpenAPI 3.0 specifications. 
Given code changes and existing API documentation, generate accurate OpenAPI spec updates.
Return ONLY valid JSON following OpenAPI 3.0 schema. Do not include any markdown formatting or code blocks.`
	return p.callAPI(ctx, systemPrompt, prompt, 0.3)
}

func (p *GeminiProvider) GenerateExamples(ctx context.Context, schema string) (string, error) {
	prompt := fmt.Sprintf(`Generate a realistic example JSON object that matches this JSON schema:
%s

Return ONLY the example JSON object, no explanation.`, schema)
	return p.callAPI(ctx, "", prompt, 0.7)
}

func (p *GeminiProvider) EnhanceDescription(ctx context.Context, code string, currentDesc string) (string, error) {
	prompt := fmt.Sprintf(`Given this code:
%s

And current description: %s

Generate an improved, comprehensive description for the API endpoint. Be specific about parameters, responses, and behavior.`, code, currentDesc)
	return p.callAPI(ctx, "", prompt, 0.5)
}

type geminiRequest struct {
	Contents         []geminiContent     `json:"contents"`
	SystemInstruction *geminiContent     `json:"systemInstruction,omitempty"`
	GenerationConfig *geminiGenConfig   `json:"generationConfig,omitempty"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiGenConfig struct {
	Temperature     float64 `json:"temperature,omitempty"`
	MaxOutputTokens int     `json:"maxOutputTokens,omitempty"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func (p *GeminiProvider) callAPI(ctx context.Context, systemPrompt, userPrompt string, temperature float64) (string, error) {
	reqBody := geminiRequest{
		Contents: []geminiContent{
			{Parts: []geminiPart{{Text: userPrompt}}},
		},
		GenerationConfig: &geminiGenConfig{
			Temperature:     temperature,
			MaxOutputTokens: 8192,
		},
	}
	if systemPrompt != "" {
		reqBody.SystemInstruction = &geminiContent{
			Parts: []geminiPart{{Text: systemPrompt}},
		}
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("gemini: marshal request: %w", err)
	}

	u := geminiBaseURL + "/models/" + url.PathEscape(p.model) + ":generateContent?key=" + url.QueryEscape(p.apiKey)
	req, err := http.NewRequestWithContext(ctx, "POST", u, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("gemini: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("gemini: request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("gemini: API returned status %d: %s", resp.StatusCode, string(body))
	}

	var apiResp geminiResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return "", fmt.Errorf("gemini: decode response: %w", err)
	}
	if len(apiResp.Candidates) == 0 || len(apiResp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("gemini: no content in response")
	}

	content := strings.TrimSpace(apiResp.Candidates[0].Content.Parts[0].Text)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	if systemPrompt != "" {
		var js interface{}
		if err := json.Unmarshal([]byte(content), &js); err != nil {
			return "", fmt.Errorf("gemini: invalid JSON in response: %w", err)
		}
	}
	return content, nil
}
