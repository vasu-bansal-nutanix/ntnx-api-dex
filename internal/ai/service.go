package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/ntnx/apidex/internal/ai/providers"
	"github.com/ntnx/apidex/internal/analyzer"
	"github.com/ntnx/apidex/internal/diff"
)

type AIService struct {
	provider providers.Provider
}

func NewAIService(provider providers.Provider) *AIService {
	return &AIService{
		provider: provider,
	}
}

type Suggestion struct {
	Type       string                 `json:"type"` // "endpoint", "parameter", "response", "example"
	Path       string                 `json:"path"`
	Method     string                 `json:"method"`
	Confidence string                 `json:"confidence"` // "high", "medium", "needs_review"
	Spec       map[string]interface{} `json:"spec"`
}

func (s *AIService) GenerateSuggestions(ctx context.Context, diffResult *diff.DiffResult, codeEndpoints []analyzer.Endpoint, existingSpec string) ([]Suggestion, error) {
	var suggestions []Suggestion

	// Generate suggestions for new endpoints
	for _, endpointDiff := range diffResult.NewEndpoints {
		if len(endpointDiff.CodeEndpoints) == 0 {
			continue
		}

		endpoint := endpointDiff.CodeEndpoints[0]
		prompt := s.buildPromptForEndpoint(endpoint, existingSpec)

		specJSON, err := s.provider.GenerateOpenAPISpec(ctx, prompt)
		if err != nil {
			log.Printf("[ai] GenerateOpenAPISpec failed for %s %s: %v", endpoint.Method, endpoint.Path, err)
			suggestions = append(suggestions, s.fallbackSuggestion(endpoint))
			continue
		}

		var spec map[string]interface{}
		if err := json.Unmarshal([]byte(specJSON), &spec); err != nil {
			log.Printf("[ai] invalid JSON for %s %s: %v (first 200 chars: %q)", endpoint.Method, endpoint.Path, err, truncate(specJSON, 200))
			suggestions = append(suggestions, s.fallbackSuggestion(endpoint))
			continue
		}

		confidence := s.calculateConfidence(endpoint, spec)

		suggestions = append(suggestions, Suggestion{
			Type:       "endpoint",
			Path:       endpoint.Path,
			Method:     endpoint.Method,
			Confidence: confidence,
			Spec:       spec,
		})
	}

	// Generate suggestions for modified endpoints
	for _, endpointDiff := range diffResult.ModifiedEndpoints {
		if len(endpointDiff.CodeEndpoints) == 0 {
			continue
		}

		endpoint := endpointDiff.CodeEndpoints[0]
		prompt := s.buildPromptForChanges(endpoint, endpointDiff.Changes, existingSpec)

		specJSON, err := s.provider.GenerateOpenAPISpec(ctx, prompt)
		if err != nil {
			log.Printf("[ai] GenerateOpenAPISpec failed for %s %s (modified): %v", endpoint.Method, endpoint.Path, err)
			suggestions = append(suggestions, s.fallbackSuggestion(endpoint))
			continue
		}

		var spec map[string]interface{}
		if err := json.Unmarshal([]byte(specJSON), &spec); err != nil {
			log.Printf("[ai] invalid JSON for %s %s (modified): %v (first 200 chars: %q)", endpoint.Method, endpoint.Path, err, truncate(specJSON, 200))
			suggestions = append(suggestions, s.fallbackSuggestion(endpoint))
			continue
		}

		confidence := s.calculateConfidence(endpoint, spec)

		suggestions = append(suggestions, Suggestion{
			Type:       "endpoint",
			Path:       endpoint.Path,
			Method:     endpoint.Method,
			Confidence: confidence,
			Spec:       spec,
		})
	}

	return suggestions, nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

func (s *AIService) fallbackSuggestion(endpoint analyzer.Endpoint) Suggestion {
	methodKey := strings.ToLower(endpoint.Method)
	op := map[string]interface{}{
		"operationId": operationIDFromEndpoint(endpoint.Method, endpoint.Path),
		"summary":     endpointSummary(endpoint.Method, endpoint.Path),
		"description": "Placeholder generated from code. Add description, parameters, and response schemas as needed.",
		"responses":   buildFallbackResponses(endpoint),
	}
	if len(endpoint.Parameters) > 0 {
		op["parameters"] = buildFallbackParameters(endpoint.Parameters)
	}
	if methodKey == "post" || methodKey == "put" || methodKey == "patch" {
		op["requestBody"] = map[string]interface{}{
			"description": "Request body",
			"content": map[string]interface{}{
				"application/json": map[string]interface{}{
					"schema": map[string]interface{}{"type": "object"},
				},
			},
		}
	}
	spec := map[string]interface{}{methodKey: op}
	return Suggestion{
		Type:       "endpoint",
		Path:       endpoint.Path,
		Method:     endpoint.Method,
		Confidence: "needs_review",
		Spec:       spec,
	}
}

func operationIDFromEndpoint(method, path string) string {
	base := strings.ToLower(method)
	path = strings.Trim(path, "/")
	if path == "" {
		return base
	}
	parts := strings.Split(path, "/")
	var name []string
	for _, p := range parts {
		p = strings.TrimPrefix(p, "{")
		p = strings.TrimSuffix(p, "}")
		if p == "" {
			continue
		}
		if len(p) > 0 {
			name = append(name, strings.ToUpper(p[:1])+strings.ToLower(p[1:]))
		}
	}
	if len(name) == 0 {
		return base
	}
	return base + strings.Join(name, "")
}

func endpointSummary(method, path string) string {
	return method + " " + path
}

func buildFallbackParameters(params []analyzer.Parameter) []interface{} {
	out := make([]interface{}, 0, len(params))
	for _, p := range params {
		in := p.In
		if in == "" {
			in = "query"
		}
		obj := map[string]interface{}{
			"name":        p.Name,
			"in":          in,
			"description": "",
			"schema":      map[string]interface{}{"type": stringOrDefault(p.Type, "string")},
		}
		if p.Required {
			obj["required"] = true
		}
		out = append(out, obj)
	}
	return out
}

func stringOrDefault(s, def string) string {
	if s != "" {
		return s
	}
	return def
}

func buildFallbackResponses(endpoint analyzer.Endpoint) map[string]interface{} {
	resp := make(map[string]interface{})
	if len(endpoint.Responses) > 0 {
		for code := range endpoint.Responses {
			key := fmt.Sprintf("%d", code)
			resp[key] = map[string]interface{}{
				"description": fmt.Sprintf("Status %d", code),
				"content": map[string]interface{}{
					"application/json": map[string]interface{}{
						"schema": map[string]interface{}{"type": "object"},
					},
				},
			}
		}
	}
	if _, has200 := resp["200"]; !has200 {
		resp["200"] = map[string]interface{}{"description": "OK"}
	}
	errorDescs := map[string]string{
		"400": "Bad request",
		"401": "Unauthorized",
		"403": "Forbidden",
		"404": "Not found",
		"409": "Conflict",
		"422": "Unprocessable entity",
		"500": "Internal server error",
		"503": "Service unavailable",
	}
	for code, desc := range errorDescs {
		if _, ok := resp[code]; !ok {
			resp[code] = map[string]interface{}{"description": desc}
		}
	}
	return resp
}

func (s *AIService) GenerateExample(ctx context.Context, schema string) (string, error) {
	return s.provider.GenerateExamples(ctx, schema)
}

func (s *AIService) EnhanceDescription(ctx context.Context, code string, currentDesc string) (string, error) {
	return s.provider.EnhanceDescription(ctx, code, currentDesc)
}

func (s *AIService) buildPromptForEndpoint(endpoint analyzer.Endpoint, existingSpec string) string {
	paramsJSON, _ := json.Marshal(endpoint.Parameters)
	responsesJSON, _ := json.Marshal(endpoint.Responses)
	return fmt.Sprintf(`Analyze this API endpoint and generate a complete OpenAPI 3.0 path item.

Method: %s
Path: %s
Parameters (from code; include path, query, header, cookie): %s
Responses (from code): %s

Existing OpenAPI spec (for reference):
%s

You MUST produce a path item that includes exhaustively:
1. operationId, summary, description
2. parameters: every path/query/header/cookie parameter with name, in, schema, required
3. requestBody: for POST/PUT/PATCH include content.application/json.schema; for GET/DELETE omit or mark not applicable
4. responses: success (200/201) and error responses 400, 401, 403, 404, 409, 422, 500, 503 with description and, where useful, content.application/json.schema
5. Do not omit error responses; document at least 400, 404, 422, 500

Return ONLY valid JSON: a single object with one key "%s" whose value is the operation object. No markdown or explanation.`, endpoint.Method, endpoint.Path, string(paramsJSON), string(responsesJSON), existingSpec, strings.ToLower(endpoint.Method))
}

func (s *AIService) buildPromptForChanges(endpoint analyzer.Endpoint, changes []diff.Change, existingSpec string) string {
	var b strings.Builder
	for _, change := range changes {
		b.WriteString(fmt.Sprintf("- %s: %s", change.Type, change.Description))
		if change.CodeValue != nil {
			if j, err := json.Marshal(change.CodeValue); err == nil {
				b.WriteString(" (code: " + string(j) + ")")
			}
		}
		if change.SpecValue != nil {
			if j, err := json.Marshal(change.SpecValue); err == nil {
				b.WriteString(" (spec: " + string(j) + ")")
			}
		}
		b.WriteString("\n")
	}
	changesDesc := strings.TrimSpace(b.String())

	return fmt.Sprintf(`Update the OpenAPI specification for this endpoint to reflect the following changes.

Method: %s
Path: %s

Changes detected:
%s

Existing OpenAPI spec:
%s

Apply every change exhaustively:
- parameter / removed_parameter: update the parameters array (path, query, header, cookie); remove any removed_parameter from spec
- request_body: add or update requestBody with content.application/json.schema for POST/PUT/PATCH
- response: add or update the given status code in responses; include schema/description for errors

Ensure the path item still includes: parameters (path/query/header), requestBody when applicable, and response codes 200/201 plus 400, 401, 403, 404, 409, 422, 500, 503.

Return ONLY valid JSON: a single object with one key "%s" whose value is the full operation object. No markdown or explanation.`, endpoint.Method, endpoint.Path, changesDesc, existingSpec, strings.ToLower(endpoint.Method))
}

func (s *AIService) calculateConfidence(endpoint analyzer.Endpoint, spec map[string]interface{}) string {
	methodKey := strings.ToLower(endpoint.Method)
	op, ok := spec[methodKey].(map[string]interface{})
	if !ok {
		return "needs_review"
	}
	score := 0
	if _, ok := op["summary"]; ok {
		score++
	}
	if _, ok := op["parameters"]; ok {
		score++
	}
	if resp, ok := op["responses"].(map[string]interface{}); ok && len(resp) > 0 {
		score++
		if _, hasErr := resp["400"]; hasErr {
			score++
		}
		if _, hasErr := resp["500"]; hasErr {
			score++
		}
	}
	bodyMethods := map[string]bool{"post": true, "put": true, "patch": true}
	if bodyMethods[methodKey] {
		if _, hasBody := op["requestBody"]; hasBody {
			score++
		}
	} else {
		score++ // GET/DELETE don't need body
	}
	if score >= 5 {
		return "high"
	}
	if score >= 3 {
		return "medium"
	}
	return "needs_review"
}
