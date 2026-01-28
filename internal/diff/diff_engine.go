package diff

import (
	"fmt"
	"strconv"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/ntnx/apidex/internal/analyzer"
)

type DiffResult struct {
	NewEndpoints    []EndpointDiff
	ModifiedEndpoints []EndpointDiff
	MissingEndpoints []EndpointDiff
}

type EndpointDiff struct {
	Path       string
	Method     string
	CodeEndpoints []analyzer.Endpoint
	SpecEndpoints []openapi3.PathItem
	Changes    []Change
}

type Change struct {
	Type        string // "parameter", "response", "path"
	Description string
	CodeValue   interface{}
	SpecValue   interface{}
}

type DiffEngine struct{}

func NewDiffEngine() *DiffEngine {
	return &DiffEngine{}
}

func (d *DiffEngine) Compare(codeEndpoints []analyzer.Endpoint, spec *openapi3.T) (*DiffResult, error) {
	result := &DiffResult{
		NewEndpoints:      []EndpointDiff{},
		ModifiedEndpoints: []EndpointDiff{},
		MissingEndpoints:  []EndpointDiff{},
	}

	// Build map of spec endpoints
	specEndpoints := make(map[string]*openapi3.PathItem)
	if spec.Paths != nil {
		for path, pathItem := range spec.Paths.Map() {
			if pathItem != nil {
				specEndpoints[path] = pathItem
			}
		}
	}

	// Check code endpoints against spec
	codeEndpointMap := make(map[string]analyzer.Endpoint)
	for _, endpoint := range codeEndpoints {
		key := fmt.Sprintf("%s:%s", endpoint.Method, endpoint.Path)
		codeEndpointMap[key] = endpoint

		// Check if endpoint exists in spec
		pathItem, exists := specEndpoints[endpoint.Path]
		if !exists {
			// New endpoint
			result.NewEndpoints = append(result.NewEndpoints, EndpointDiff{
				Path:         endpoint.Path,
				Method:       endpoint.Method,
				CodeEndpoints: []analyzer.Endpoint{endpoint},
				Changes: []Change{
					{
						Type:        "endpoint",
						Description: fmt.Sprintf("New endpoint %s %s not in spec", endpoint.Method, endpoint.Path),
					},
				},
			})
			continue
		}

		// Check if method exists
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

		if operation == nil {
			// New method for existing path
			result.NewEndpoints = append(result.NewEndpoints, EndpointDiff{
				Path:         endpoint.Path,
				Method:       endpoint.Method,
				CodeEndpoints: []analyzer.Endpoint{endpoint},
				Changes: []Change{
					{
						Type:        "method",
						Description: fmt.Sprintf("New method %s for path %s", endpoint.Method, endpoint.Path),
					},
				},
			})
			continue
		}

		// Compare parameters and responses
		changes := d.compareEndpoint(endpoint, operation)
		if len(changes) > 0 {
			result.ModifiedEndpoints = append(result.ModifiedEndpoints, EndpointDiff{
				Path:         endpoint.Path,
				Method:       endpoint.Method,
				CodeEndpoints: []analyzer.Endpoint{endpoint},
				Changes:      changes,
			})
		}
	}

	// Check for endpoints in spec but not in code (missing endpoints)
	for path, pathItem := range specEndpoints {
		operations := []struct {
			method string
			op     *openapi3.Operation
		}{
			{"GET", pathItem.Get},
			{"POST", pathItem.Post},
			{"PUT", pathItem.Put},
			{"DELETE", pathItem.Delete},
			{"PATCH", pathItem.Patch},
		}

		for _, op := range operations {
			if op.op != nil {
				key := fmt.Sprintf("%s:%s", op.method, path)
				if _, exists := codeEndpointMap[key]; !exists {
					result.MissingEndpoints = append(result.MissingEndpoints, EndpointDiff{
						Path: path,
						Method: op.method,
						Changes: []Change{
							{
								Type:        "endpoint",
								Description: fmt.Sprintf("Endpoint %s %s in spec but not in code", op.method, path),
							},
						},
					})
				}
			}
		}
	}

	return result, nil
}

func (d *DiffEngine) compareEndpoint(codeEndpoint analyzer.Endpoint, specOp *openapi3.Operation) []Change {
	var changes []Change

	// Build code param key set (name+in to avoid collisions)
	codeParamSet := make(map[string]analyzer.Parameter)
	for _, p := range codeEndpoint.Parameters {
		codeParamSet[p.Name+"@"+p.In] = p
	}

	// Compare parameters: new/changed in code, removed from code
	specParams := make(map[string]*openapi3.Parameter)
	if specOp.Parameters != nil {
		for _, param := range specOp.Parameters {
			if param.Value != nil {
				specParams[param.Value.Name+"@"+param.Value.In] = param.Value
			}
		}
	}

	for _, codeParam := range codeEndpoint.Parameters {
		key := codeParam.Name + "@" + codeParam.In
		specParam, exists := specParams[key]
		if !exists {
			changes = append(changes, Change{
				Type:        "parameter",
				Description: fmt.Sprintf("New parameter %s in %s", codeParam.Name, codeParam.In),
				CodeValue:   codeParam,
			})
		} else if specParam.Required != codeParam.Required {
			changes = append(changes, Change{
				Type:        "parameter",
				Description: fmt.Sprintf("Parameter %s (%s) required flag changed", codeParam.Name, codeParam.In),
				CodeValue:   codeParam,
				SpecValue:   specParam,
			})
		}
	}
	for key, specParam := range specParams {
		if _, inCode := codeParamSet[key]; !inCode && specParam != nil {
			changes = append(changes, Change{
				Type:        "removed_parameter",
				Description: fmt.Sprintf("Parameter %s (%s) removed in code", specParam.Name, specParam.In),
				SpecValue:   specParam,
			})
		}
	}

	// Request body: POST/PUT/PATCH often have body; flag if spec has none
	bodyMethods := map[string]bool{"POST": true, "PUT": true, "PATCH": true}
	specHasBody := specOp.RequestBody != nil && specOp.RequestBody.Value != nil
	if bodyMethods[codeEndpoint.Method] && !specHasBody {
		changes = append(changes, Change{
			Type:        "request_body",
			Description: "Request body missing in spec (method typically has body)",
		})
	}

	// Compare responses: new in code
	for statusCode, codeResp := range codeEndpoint.Responses {
		var specResp *openapi3.ResponseRef
		if specOp.Responses != nil {
			specResp = specOp.Responses.Value(strconv.Itoa(statusCode))
		}
		if specResp == nil {
			changes = append(changes, Change{
				Type:        "response",
				Description: fmt.Sprintf("New response status %d", statusCode),
				CodeValue:   codeResp,
			})
		}
	}
	// If spec is missing common error responses, add one change so AI adds them
	commonErrors := []int{400, 401, 403, 404, 409, 422, 500, 503}
	var missing []int
	if specOp.Responses != nil {
		for _, code := range commonErrors {
			if specOp.Responses.Value(strconv.Itoa(code)) == nil {
				missing = append(missing, code)
			}
		}
	}
	if len(missing) > 0 {
		changes = append(changes, Change{
			Type:        "response",
			Description: fmt.Sprintf("Document error responses for: %v", missing),
		})
	}

	return changes
}
