package github

import (
	"fmt"
	"strings"

	"github.com/ntnx/apidex/internal/analyzer"
)

type PRAnalyzer struct {
	client *Client
}

func NewPRAnalyzer(client *Client) *PRAnalyzer {
	return &PRAnalyzer{
		client: client,
	}
}

func (a *PRAnalyzer) AnalyzePR(owner, repo string, prNumber int) ([]string, string, error) {
	// Get PR diff
	diff, err := a.client.GetPRDiff(owner, repo, prNumber)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get PR diff: %w", err)
	}

	// Get changed files
	files, err := a.client.GetPRFiles(owner, repo, prNumber)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get PR files: %w", err)
	}

	var fileNames []string
	for _, file := range files {
		if file.Filename != nil {
			fileNames = append(fileNames, *file.Filename)
		}
	}

	return fileNames, diff, nil
}

func (a *PRAnalyzer) ExtractEndpoints(files []string, diff string) ([]analyzer.Endpoint, string, error) {
	detector := analyzer.NewDetector()

	// Extract changed files from diff if not provided
	if len(files) == 0 {
		files = detector.ExtractChangedFiles(diff)
	}

	endpoints, framework, err := detector.AnalyzePR(files, diff)
	if err != nil {
		return nil, "", fmt.Errorf("failed to analyze PR: %w", err)
	}

	return endpoints, framework, nil
}

// ExtractEndpointsFromFullFiles fetches the full content of changed source files from headRef
// and extracts endpoints from them, so endpoints that exist in the file but weren't in the diff
// are also detected. Merge the result with diff-based endpoints to get full coverage.
func (a *PRAnalyzer) ExtractEndpointsFromFullFiles(owner, repo, headRef string, files []string, framework string) ([]analyzer.Endpoint, error) {
	sourceFiles := analyzer.SourceFilesForFramework(files, framework)
	if len(sourceFiles) == 0 {
		return nil, nil
	}
	pathContent := make(map[string]string)
	for _, path := range sourceFiles {
		content, err := a.client.GetFileContent(owner, repo, path, headRef)
		if err != nil {
			continue
		}
		pathContent[path] = content
	}
	if len(pathContent) == 0 {
		return nil, nil
	}
	detector := analyzer.NewDetector()
	return detector.ExtractEndpointsFromContent(framework, pathContent)
}

func (a *PRAnalyzer) GetOpenAPISpec(owner, repo, path, ref string) (string, error) {
	content, err := a.client.GetFileContent(owner, repo, path, ref)
	if err != nil {
		// File might not exist, return empty spec
		if strings.Contains(err.Error(), "404") {
			return `{
  "openapi": "3.0.0",
  "info": {
    "title": "API",
    "version": "1.0.0"
  },
  "paths": {}
}`, nil
		}
		return "", err
	}

	return content, nil
}
