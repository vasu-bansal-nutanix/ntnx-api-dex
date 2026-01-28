package analyzer

import (
	"fmt"
	"strings"

	"github.com/ntnx/apidex/internal/analyzer/parsers"
)

// sourceExtensionsByFramework lists file extensions that contain route definitions per framework.
var sourceExtensionsByFramework = map[string][]string{
	"go":     {".go"},
	"java":   {".java"},
	"python": {".py"},
	"nodejs": {".js", ".ts", ".jsx", ".tsx"},
}

// Re-export types from parsers for convenience
type Endpoint = parsers.Endpoint
type Parameter = parsers.Parameter
type Response = parsers.Response

type Detector struct {
	parsers map[string]Parser
}

type Parser interface {
	DetectFramework(files []string) bool
	ExtractEndpoints(files []string, diff string) ([]parsers.Endpoint, error)
}

func NewDetector() *Detector {
	return &Detector{
		parsers: map[string]Parser{
			"nodejs": parsers.NewNodeJSParser(),
			"python": parsers.NewPythonParser(),
			"java":   parsers.NewJavaParser(),
			"go":     parsers.NewGoParser(),
		},
	}
}

func (d *Detector) AnalyzePR(files []string, diff string) ([]parsers.Endpoint, string, error) {
	// Detect framework from filenames first, then from diff content if needed
	framework := d.detectFramework(files)
	if framework == "" {
		framework = d.detectFrameworkFromDiff(diff)
	}
	// No recognizable API framework (e.g. only CI/config/docs changed): treat as no API changes
	if framework == "" {
		return nil, "", nil
	}

	// Get appropriate parser
	parser, ok := d.parsers[framework]
	if !ok {
		return nil, "", fmt.Errorf("no parser available for framework: %s", framework)
	}

	// Extract endpoints
	endpoints, err := parser.ExtractEndpoints(files, diff)
	if err != nil {
		return nil, "", fmt.Errorf("failed to extract endpoints: %w", err)
	}

	return endpoints, framework, nil
}

// ExtractEndpointsFromContent runs the parser on full file contents (not just diff),
// so endpoints that exist in the file but were not in the diff are also found.
// pathContent maps file path -> full file content. Only paths with extensions
// in sourceExtensionsByFramework[framework] should be passed.
func (d *Detector) ExtractEndpointsFromContent(framework string, pathContent map[string]string) ([]parsers.Endpoint, error) {
	parser, ok := d.parsers[framework]
	if !ok {
		return nil, fmt.Errorf("no parser available for framework: %s", framework)
	}
	var all []parsers.Endpoint
	for path, content := range pathContent {
		// Build a synthetic diff so the same parser logic works: treat every line as added.
		lines := strings.Split(content, "\n")
		var b strings.Builder
		for _, line := range lines {
			b.WriteString("+")
			b.WriteString(line)
			b.WriteString("\n")
		}
		syntheticDiff := b.String()
		eps, err := parser.ExtractEndpoints([]string{path}, syntheticDiff)
		if err != nil {
			continue
		}
		all = append(all, eps...)
	}
	return all, nil
}

// SourceFilesForFramework returns the subset of files that are route-bearing for the framework.
func SourceFilesForFramework(files []string, framework string) []string {
	exts := sourceExtensionsByFramework[framework]
	if len(exts) == 0 {
		return nil
	}
	var out []string
	for _, f := range files {
		for _, ext := range exts {
			if strings.HasSuffix(f, ext) {
				out = append(out, f)
				break
			}
		}
	}
	return out
}

func (d *Detector) detectFramework(files []string) string {
	for _, parserName := range []string{"nodejs", "python", "java", "go"} {
		parser := d.parsers[parserName]
		if parser.DetectFramework(files) {
			return parserName
		}
	}
	return ""
}

// FrameworkFromFiles returns the detected framework name from a list of file paths, or "" if none.
func (d *Detector) FrameworkFromFiles(files []string) string {
	return d.detectFramework(files)
}

// detectFrameworkFromDiff infers framework from diff content when file-based detection fails
// (e.g. empty file list or only non-source files). Scans added/context lines for framework signatures.
func (d *Detector) detectFrameworkFromDiff(diff string) string {
	lower := strings.ToLower(diff)
	// Go (Gin/Echo/Fiber): router.GET(, r.POST(, gin.Context
	if strings.Contains(diff, "router.GET(") || strings.Contains(diff, "r.GET(") || strings.Contains(diff, "router.POST(") ||
		strings.Contains(diff, "gin.Context") || strings.Contains(diff, "echo.") {
		return "go"
	}
	// Java (Spring or JAX-RS): @GetMapping, @Path, @GET, etc.
	if strings.Contains(diff, "@GetMapping") || strings.Contains(diff, "@PostMapping") ||
		strings.Contains(diff, "@RequestMapping") || strings.Contains(diff, "@RestController") {
		return "java"
	}
	if strings.Contains(diff, "@Path(") && (strings.Contains(diff, "@GET") || strings.Contains(diff, "@POST") ||
		strings.Contains(diff, "@PUT") || strings.Contains(diff, "@DELETE")) {
		return "java"
	}
	// Python: @app.route(, @app.get(, fastapi, Flask
	if strings.Contains(diff, "@app.route(") || strings.Contains(diff, "@app.get(") ||
		strings.Contains(lower, "fastapi") || strings.Contains(lower, "flask") {
		return "python"
	}
	// Node (Express/Fastify): app.get(, router.get(, fastify.get(
	if strings.Contains(lower, "app.get(") || strings.Contains(lower, "router.get(") ||
		strings.Contains(lower, "fastify.get(") || strings.Contains(lower, "app.post(") {
		return "nodejs"
	}
	return ""
}

func (d *Detector) ExtractChangedFiles(diff string) []string {
	var files []string
	seen := make(map[string]bool)

	lines := strings.Split(diff, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "diff --git") {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				file := strings.TrimPrefix(parts[2], "a/")
				if !seen[file] {
					files = append(files, file)
					seen[file] = true
				}
			}
		}
	}

	return files
}
