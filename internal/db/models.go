package db

import (
	"database/sql"
	"time"
)

type User struct {
	ID        int64     `json:"id"`
	GitHubID  int64     `json:"github_id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	AvatarURL string    `json:"avatar_url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Repository struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Owner       string    `json:"owner"`
	Name        string    `json:"name"`
	FullName    string    `json:"full_name"`
	InstallationID int64  `json:"installation_id"`
	OpenAPIPath string    `json:"openapi_path"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PullRequest struct {
	ID           int64          `json:"id"`
	RepositoryID int64          `json:"repository_id"`
	Number       int            `json:"number"`
	Title        string         `json:"title"`
	State        string         `json:"state"`
	HeadSHA      string         `json:"head_sha"`
	BaseSHA      string         `json:"base_sha"`
	HeadRef      string         `json:"head_ref"`
	BaseRef      string         `json:"base_ref"`
	AnalyzedAt   sql.NullTime   `json:"analyzed_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

type Suggestion struct {
	ID           int64     `json:"id"`
	PullRequestID int64    `json:"pull_request_id"`
	Type         string    `json:"type"` // "endpoint", "parameter", "response", "example"
	Path         string    `json:"path"` // OpenAPI path
	Method       string    `json:"method"`
	Confidence   string    `json:"confidence"` // "high", "medium", "needs_review"
	OriginalSpec string    `json:"original_spec"` // JSON
	SuggestedSpec string   `json:"suggested_spec"` // JSON
	EditedSpec   sql.NullString `json:"edited_spec"` // JSON, user edits
	Status       string    `json:"status"` // "pending", "approved", "rejected"
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type OpenAPISpec struct {
	ID           int64     `json:"id"`
	RepositoryID int64     `json:"repository_id"`
	Version      string    `json:"version"`
	Content      string    `json:"content"` // JSON
	CommitSHA    string    `json:"commit_sha"`
	CreatedAt    time.Time `json:"created_at"`
}

type CoverageScore struct {
	ID           int64     `json:"id"`
	RepositoryID int64     `json:"repository_id"`
	PullRequestID sql.NullInt64 `json:"pull_request_id"`
	Score        float64   `json:"score"` // 0-100
	EndpointsTotal int     `json:"endpoints_total"`
	EndpointsDocumented int `json:"endpoints_documented"`
	ParametersTotal int    `json:"parameters_total"`
	ParametersDocumented int `json:"parameters_documented"`
	CreatedAt    time.Time `json:"created_at"`
}
