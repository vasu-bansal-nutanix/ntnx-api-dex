package diff

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/ntnx/apidex/internal/analyzer"
)

type CoverageScore struct {
	Score                  float64
	EndpointsTotal         int
	EndpointsDocumented    int
	ParametersTotal        int
	ParametersDocumented   int
}

func CalculateCoverage(codeEndpoints []analyzer.Endpoint, spec *openapi3.T) *CoverageScore {
	score := &CoverageScore{
		EndpointsTotal: len(codeEndpoints),
	}

	// Count documented endpoints
	specEndpoints := make(map[string]bool)
	if spec.Paths != nil {
		for path, pathItem := range spec.Paths.Map() {
			if pathItem != nil {
				if pathItem.Get != nil {
					specEndpoints[fmt.Sprintf("GET:%s", path)] = true
				}
				if pathItem.Post != nil {
					specEndpoints[fmt.Sprintf("POST:%s", path)] = true
				}
				if pathItem.Put != nil {
					specEndpoints[fmt.Sprintf("PUT:%s", path)] = true
				}
				if pathItem.Delete != nil {
					specEndpoints[fmt.Sprintf("DELETE:%s", path)] = true
				}
				if pathItem.Patch != nil {
					specEndpoints[fmt.Sprintf("PATCH:%s", path)] = true
				}
			}
		}
	}

	// Count documented endpoints and parameters
	for _, endpoint := range codeEndpoints {
		key := fmt.Sprintf("%s:%s", endpoint.Method, endpoint.Path)
		if specEndpoints[key] {
			score.EndpointsDocumented++
		}

		// Count parameters
		score.ParametersTotal += len(endpoint.Parameters)

		// Check if parameters are documented in spec
		if spec.Paths != nil {
			pathItem := spec.Paths.Value(endpoint.Path)
			if pathItem != nil {
				var operation *openapi3.Operation
				switch endpoint.Method {
				case "GET":
					operation = pathItem.Get
				case "POST":
					operation = pathItem.Post
				case "PUT":
					operation = pathItem.Put
				case "DELETE":
					operation = pathItem.Delete
				case "PATCH":
					operation = pathItem.Patch
				}

				if operation != nil && operation.Parameters != nil {
					specParams := make(map[string]bool)
					for _, param := range operation.Parameters {
						if param.Value != nil {
							specParams[param.Value.Name] = true
						}
					}

					for _, codeParam := range endpoint.Parameters {
						if specParams[codeParam.Name] {
							score.ParametersDocumented++
						}
					}
				}
			}
		}
	}

	// Calculate score
	if score.EndpointsTotal > 0 {
		endpointScore := float64(score.EndpointsDocumented) / float64(score.EndpointsTotal) * 100
		paramScore := float64(0)
		if score.ParametersTotal > 0 {
			paramScore = float64(score.ParametersDocumented) / float64(score.ParametersTotal) * 100
		}
		// Weighted average: 70% endpoints, 30% parameters
		score.Score = endpointScore*0.7 + paramScore*0.3
	}

	return score
}
