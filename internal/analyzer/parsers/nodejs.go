package parsers

import (
	"regexp"
	"strconv"
	"strings"
)

type NodeJSParser struct{}

func NewNodeJSParser() *NodeJSParser {
	return &NodeJSParser{}
}

func (p *NodeJSParser) DetectFramework(files []string) bool {
	for _, file := range files {
		if strings.HasSuffix(file, ".js") || strings.HasSuffix(file, ".ts") || strings.HasSuffix(file, ".jsx") || strings.HasSuffix(file, ".tsx") {
			return true
		}
		if strings.HasSuffix(file, "package.json") {
			return true
		}
	}
	return false
}

var nodeStatusPatterns = []*regexp.Regexp{
	regexp.MustCompile(`\.(?:status|sendStatus)\s*\(\s*(\d+)`),
	regexp.MustCompile(`(?:res|reply)\.(?:code|status)\s*\(\s*(\d+)`),
}

func extractNodeStatusCodes(lines []string, fromIdx int, limit int) []int {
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
		for _, re := range nodeStatusPatterns {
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

func (p *NodeJSParser) ExtractEndpoints(files []string, diff string) ([]Endpoint, error) {
	var endpoints []Endpoint
	routePattern := regexp.MustCompile(`(app|router|fastify)\.(get|post|put|delete|patch|put)\(['"]([^'"]+)['"]`)
	paramPattern := regexp.MustCompile(`:(\w+)`)
	lines := strings.Split(diff, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "+") {
			matches := routePattern.FindStringSubmatch(line)
			if len(matches) >= 4 {
				method := strings.ToUpper(matches[2])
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
				for _, code := range extractNodeStatusCodes(lines, i, 25) {
					endpoint.Responses[code] = Response{StatusCode: code, Schema: "{}"}
				}
				endpoints = append(endpoints, endpoint)
			}
		}
	}
	return endpoints, nil
}
