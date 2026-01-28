package parsers

import (
	"regexp"
	"strconv"
	"strings"
)

type PythonParser struct{}

func NewPythonParser() *PythonParser {
	return &PythonParser{}
}

func (p *PythonParser) DetectFramework(files []string) bool {
	for _, file := range files {
		if strings.HasSuffix(file, ".py") {
			return true
		}
	}
	return false
}

var pythonStatusPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?:status_code|status)\s*[=:]\s*(\d+)`),
	regexp.MustCompile(`HTTPException\s*\(\s*(\d+)`),
	regexp.MustCompile(`(?:abort|jsonify)\s*\(\s*(\d+)`),
}

func extractPythonStatusCodes(lines []string, fromIdx int, limit int) []int {
	seen := make(map[int]bool)
	var codes []int
	end := fromIdx + limit
	if end > len(lines) {
		end = len(lines)
	}
	for i := fromIdx; i < end; i++ {
		s := lines[i]
		if len(s) > 0 && s[0] == '-' && (len(s) == 1 || s[1] != '-') {
			continue
		}
		line := s
		if len(line) > 0 && line[0] == '+' {
			line = line[1:]
		}
		for _, re := range pythonStatusPatterns {
			m := re.FindStringSubmatch(line)
			if len(m) >= 2 {
				code, err := strconv.Atoi(m[1])
				if err == nil && code >= 100 && code < 600 && !seen[code] {
					seen[code] = true
					codes = append(codes, code)
				}
			}
		}
	}
	return codes
}

func (p *PythonParser) ExtractEndpoints(files []string, diff string) ([]Endpoint, error) {
	var endpoints []Endpoint
	flaskPattern := regexp.MustCompile(`@app\.route\(['"]([^'"]+)['"]\s*,\s*methods=\[['"]([^'"]+)['"]`)
	fastapiPattern := regexp.MustCompile(`@app\.(get|post|put|delete|patch)\(['"]([^'"]+)['"]`)
	paramPattern := regexp.MustCompile(`<(\w+):(\w+)>`)
	lines := strings.Split(diff, "\n")
	for i, line := range lines {
		if !strings.HasPrefix(line, "+") {
			continue
		}
		matches := flaskPattern.FindStringSubmatch(line)
		if len(matches) >= 3 {
			path := matches[1]
			method := strings.ToUpper(matches[2])
			endpoint := Endpoint{
				Path:       path,
				Method:     method,
				Parameters: []Parameter{},
				Responses:  make(map[int]Response),
			}
			for _, pm := range paramPattern.FindAllStringSubmatch(path, -1) {
				if len(pm) >= 3 {
					endpoint.Parameters = append(endpoint.Parameters, Parameter{
						Name: pm[1], In: "path", Type: pm[2], Required: true,
					})
				}
			}
			endpoint.Responses[200] = Response{StatusCode: 200, Schema: "{}"}
			for _, code := range extractPythonStatusCodes(lines, i, 25) {
				endpoint.Responses[code] = Response{StatusCode: code, Schema: "{}"}
			}
			endpoints = append(endpoints, endpoint)
			continue
		}
		matches = fastapiPattern.FindStringSubmatch(line)
		if len(matches) >= 3 {
			method := strings.ToUpper(matches[1])
			path := matches[2]
			endpoint := Endpoint{
				Path:       path,
				Method:     method,
				Parameters: []Parameter{},
				Responses:  make(map[int]Response),
			}
			endpoint.Responses[200] = Response{StatusCode: 200, Schema: "{}"}
			for _, code := range extractPythonStatusCodes(lines, i, 25) {
				endpoint.Responses[code] = Response{StatusCode: code, Schema: "{}"}
			}
			endpoints = append(endpoints, endpoint)
		}
	}
	return endpoints, nil
}
