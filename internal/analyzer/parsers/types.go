package parsers

// Endpoint represents an API endpoint
type Endpoint struct {
	Path       string
	Method     string
	Parameters []Parameter
	Responses  map[int]Response
}

// Parameter represents an API parameter
type Parameter struct {
	Name     string
	In       string // "path", "query", "header", "cookie"
	Type     string
	Required bool
}

// Response represents an API response
type Response struct {
	StatusCode int
	Schema     string // JSON schema representation
}
