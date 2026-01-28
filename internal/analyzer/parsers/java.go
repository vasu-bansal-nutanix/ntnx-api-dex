package parsers

import (
	"regexp"
	"strings"
)

type JavaParser struct{}

func NewJavaParser() *JavaParser {
	return &JavaParser{}
}

func (p *JavaParser) DetectFramework(files []string) bool {
	for _, file := range files {
		if strings.HasSuffix(file, ".java") {
			return true
		}
		if strings.HasSuffix(file, "pom.xml") || strings.HasSuffix(file, "build.gradle") || strings.HasSuffix(file, "build.gradle.kts") {
			return true
		}
	}
	return false
}

func (p *JavaParser) ExtractEndpoints(files []string, diff string) ([]Endpoint, error) {
	var endpoints []Endpoint

	// Spring Boot annotation patterns
	requestMappingPattern := regexp.MustCompile(`@(GetMapping|PostMapping|PutMapping|DeleteMapping|PatchMapping|RequestMapping)`)
	pathPattern := regexp.MustCompile(`(value|path)\s*=\s*['"]([^'"]+)['"]`)
	pathOnlyPattern := regexp.MustCompile(`@(GetMapping|PostMapping|PutMapping|DeleteMapping|PatchMapping|RequestMapping)\s*\(\s*['"]([^'"]+)['"]\s*\)`) // e.g. @GetMapping("/users")
	methodPattern := regexp.MustCompile(`method\s*=\s*RequestMethod\.(\w+)`)

	// JAX-RS (Jersey, RESTEasy) patterns: @GET / @POST etc. + @Path("/ping")
	jaxrsMethodPattern := regexp.MustCompile(`@(GET|POST|PUT|DELETE|PATCH)\b`)
	jaxrsPathPattern := regexp.MustCompile(`@Path\s*\(\s*(?:value\s*=\s*)?['"]([^'"]+)['"]\s*\)`)

	lines := strings.Split(diff, "\n")
	var currentPath string
	var currentMethod string
	var jaxrsPath string
	var jaxrsMethod string

	addEndpoint := func(path, method string) {
		if path == "" || method == "" {
			return
		}
		endpoints = append(endpoints, Endpoint{
			Path:        path,
			Method:      method,
			Parameters:  []Parameter{},
			Responses:   map[int]Response{200: {StatusCode: 200, Schema: "{}"}},
		})
	}

	for _, line := range lines {
		addedLine := strings.HasPrefix(line, "+")
		scan := line
		if addedLine && len(line) > 1 {
			scan = line[1:]
		}

		if addedLine {
			// --- Spring Boot ---
			if requestMappingPattern.MatchString(scan) {
				if strings.Contains(scan, "GetMapping") {
					currentMethod = "GET"
				} else if strings.Contains(scan, "PostMapping") {
					currentMethod = "POST"
				} else if strings.Contains(scan, "PutMapping") {
					currentMethod = "PUT"
				} else if strings.Contains(scan, "DeleteMapping") {
					currentMethod = "DELETE"
				} else if strings.Contains(scan, "PatchMapping") {
					currentMethod = "PATCH"
				}
				pathMatches := pathPattern.FindStringSubmatch(scan)
				if len(pathMatches) >= 3 {
					currentPath = pathMatches[2]
				}
				if currentPath == "" {
					pm := pathOnlyPattern.FindStringSubmatch(scan)
					if len(pm) >= 3 {
						currentPath = pm[2]
					}
				}
				methodMatches := methodPattern.FindStringSubmatch(scan)
				if len(methodMatches) >= 2 {
					currentMethod = strings.ToUpper(methodMatches[1])
				}
				if currentMethod == "" && strings.Contains(scan, "RequestMapping") {
					currentMethod = "GET"
				}
				addEndpoint(currentPath, currentMethod)
			}

			// --- JAX-RS (@GET / @POST + @Path) ---
			if jaxrsMethodPattern.MatchString(scan) {
				m := jaxrsMethodPattern.FindStringSubmatch(scan)
				if len(m) >= 2 {
					jaxrsMethod = strings.ToUpper(m[1])
					if jaxrsPath != "" {
						addEndpoint(jaxrsPath, jaxrsMethod)
						jaxrsPath = ""
						jaxrsMethod = ""
					}
				}
			}
			if jaxrsPathPattern.MatchString(scan) {
				pm := jaxrsPathPattern.FindStringSubmatch(scan)
				if len(pm) >= 2 {
					jaxrsPath = pm[1]
					if jaxrsMethod != "" {
						addEndpoint(jaxrsPath, jaxrsMethod)
						jaxrsPath = ""
						jaxrsMethod = ""
					}
				}
			}
		}
	}

	return endpoints, nil
}
