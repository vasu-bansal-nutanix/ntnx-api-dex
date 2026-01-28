package parsers

import (
	"regexp"
	"strconv"
	"strings"
)

type GoParser struct{}

func NewGoParser() *GoParser {
	return &GoParser{}
}

func (p *GoParser) DetectFramework(files []string) bool {
	for _, file := range files {
		if strings.HasSuffix(file, ".go") {
			return true
		}
	}
	return false
}

var (
	goStatusPatterns = []*regexp.Regexp{
		regexp.MustCompile(`c\.JSON\s*\(\s*(\d+)`),           // gin
		regexp.MustCompile(`c\.AbortWithStatus\s*\(\s*(\d+)`),
		regexp.MustCompile(`ctx\.JSON\s*\(\s*(\d+)`),         // echo
		regexp.MustCompile(`context\.(JSON|String)\s*\(\s*(\d+)`),
		regexp.MustCompile(`(w\.WriteHeader|http\.Error)\s*\(\s*(\d+)`),
	}
)

func extractGoStatusCodes(lines []string, fromIdx int, limit int) []int {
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
		for _, re := range goStatusPatterns {
			m := re.FindStringSubmatch(line)
			if len(m) >= 2 {
				digitStr := m[1]
				if len(m) > 2 {
					digitStr = m[2]
				}
				code, err := strconv.Atoi(digitStr)
				if err == nil && code >= 100 && code < 600 && !seen[code] {
					seen[code] = true
					codes = append(codes, code)
				}
			}
		}
	}
	return codes
}

func (p *GoParser) ExtractEndpoints(files []string, diff string) ([]Endpoint, error) {
	var endpoints []Endpoint
	ginPattern := regexp.MustCompile(`(router|r|e)\.(GET|POST|PUT|DELETE|PATCH|PUT)\(['"]([^'"]+)['"]`)
	paramPattern := regexp.MustCompile(`:(\w+)`)
	lines := strings.Split(diff, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "+") {
			matches := ginPattern.FindStringSubmatch(line)
			if len(matches) >= 4 {
				method := matches[2]
				path := matches[3]
				endpoint := Endpoint{
					Path:       path,
					Method:     method,
					Parameters: []Parameter{},
					Responses:  make(map[int]Response),
				}
				paramMatches := paramPattern.FindAllStringSubmatch(path, -1)
				for _, pm := range paramMatches {
					if len(pm) >= 2 {
						endpoint.Parameters = append(endpoint.Parameters, Parameter{
							Name:     pm[1],
							In:       "path",
							Type:     "string",
							Required: true,
						})
					}
				}
				endpoint.Responses[200] = Response{StatusCode: 200, Schema: "{}"}
				for _, code := range extractGoStatusCodes(lines, i, 25) {
					endpoint.Responses[code] = Response{StatusCode: code, Schema: "{}"}
				}
				endpoints = append(endpoints, endpoint)
			}
		}
	}
	return endpoints, nil
}
