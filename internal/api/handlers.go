package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ntnx/apidex/config"
	"github.com/ntnx/apidex/internal/ai"
	"github.com/ntnx/apidex/internal/ai/providers"
	"github.com/ntnx/apidex/internal/analyzer"
	"github.com/ntnx/apidex/internal/db"
	"github.com/ntnx/apidex/internal/diff"
	"github.com/ntnx/apidex/internal/github"
	"github.com/ntnx/apidex/internal/webhooks"
	"github.com/getkin/kin-openapi/openapi3"
)

type Handler struct {
	repo           *db.DBRepository
	webhookHandler *webhooks.WebhookHandler
	webhookSecret  string
	githubToken    string
	cfg            *config.Config
}

// suggestionResponse is the API shape for a suggestion. edited_spec is JSON null or a string, not a Go sql.NullString object.
type suggestionResponse struct {
	ID             int64     `json:"id"`
	PullRequestID  int64     `json:"pull_request_id"`
	Type           string    `json:"type"`
	Path           string    `json:"path"`
	Method         string    `json:"method"`
	Confidence     string    `json:"confidence"`
	OriginalSpec   string    `json:"original_spec"`
	SuggestedSpec  string    `json:"suggested_spec"`
	EditedSpec     *string   `json:"edited_spec"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func suggestionToResponse(s *db.Suggestion) suggestionResponse {
	var edited *string
	if s.EditedSpec.Valid {
		edited = &s.EditedSpec.String
	}
	return suggestionResponse{
		ID:            s.ID,
		PullRequestID: s.PullRequestID,
		Type:          s.Type,
		Path:          s.Path,
		Method:        s.Method,
		Confidence:    s.Confidence,
		OriginalSpec:  s.OriginalSpec,
		SuggestedSpec: s.SuggestedSpec,
		EditedSpec:    edited,
		Status:        s.Status,
		CreatedAt:     s.CreatedAt,
		UpdatedAt:     s.UpdatedAt,
	}
}

func NewHandler(repo *db.DBRepository, webhookSecret, githubToken string, cfg *config.Config) *Handler {
	return &Handler{
		repo:           repo,
		webhookHandler: webhooks.NewWebhookHandler(repo),
		webhookSecret:  webhookSecret,
		githubToken:    githubToken,
		cfg:            cfg,
	}
}

// Health check
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Get user repositories
func (h *Handler) GetRepositories(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	repos, err := h.repo.ListRepositoriesByUserID(userID.(int64))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if repos == nil {
		repos = []*db.Repository{}
	}
	c.JSON(http.StatusOK, repos)
}

// GetRepository returns a single repository by id (must belong to current user).
func (h *Handler) GetRepository(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	repoIDStr := c.Param("repo_id")
	repoID, err := strconv.ParseInt(repoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
		return
	}
	repo, err := h.repo.GetRepositoryByID(repoID)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "repository not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if repo.UserID != userID.(int64) {
		c.JSON(http.StatusNotFound, gin.H{"error": "repository not found"})
		return
	}
	c.JSON(http.StatusOK, repo)
}

// CreateRepository adds a new repository to the system
func (h *Handler) CreateRepository(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req struct {
		Owner          string `json:"owner" binding:"required"`
		Name           string `json:"name" binding:"required"`
		OpenAPIPath    string `json:"openapi_path"`
		InstallationID int64  `json:"installation_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set default OpenAPI path if not provided
	if req.OpenAPIPath == "" {
		req.OpenAPIPath = "openapi.yaml"
	}

	// Check if repository already exists
	fullName := req.Owner + "/" + req.Name
	existingRepo, err := h.repo.GetRepositoryByFullName(req.Owner, req.Name)
	if err == nil && existingRepo != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "repository already exists"})
		return
	}
	// If error is not "not found", it's a real error
	if err != nil && err != sql.ErrNoRows {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create repository
	repo := &db.Repository{
		UserID:         userID.(int64),
		Owner:          req.Owner,
		Name:           req.Name,
		FullName:       fullName,
		InstallationID: req.InstallationID,
		OpenAPIPath:    req.OpenAPIPath,
	}

	if err := h.repo.CreateRepository(repo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, repo)
}

// Get pull request details
func (h *Handler) GetPullRequest(c *gin.Context) {
	prIDStr := c.Param("id")
	prID, err := strconv.ParseInt(prIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pull request id"})
		return
	}

	pr, err := h.repo.GetPullRequestByID(prID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "pull request not found"})
		return
	}

	c.JSON(http.StatusOK, pr)
}

// ListPullRequests returns pull requests for a repository (from DB).
func (h *Handler) ListPullRequests(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	repoIDStr := c.Param("repo_id")
	repoID, err := strconv.ParseInt(repoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
		return
	}
	repo, err := h.repo.GetRepositoryByID(repoID)
	if err != nil || repo == nil || repo.UserID != userID.(int64) {
		c.JSON(http.StatusNotFound, gin.H{"error": "repository not found"})
		return
	}
	prs, err := h.repo.ListPullRequestsByRepositoryID(repoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if prs == nil {
		prs = []*db.PullRequest{}
	}
	c.JSON(http.StatusOK, prs)
}

// OpenPRSummary is a minimal view of a PR for the "choose from open PRs" UI.
type OpenPRSummary struct {
	Number   int    `json:"number"`
	Title    string `json:"title"`
	State    string `json:"state"`
	HTMLURL  string `json:"html_url"`
	HeadRef  string `json:"head_ref"`
	UserLogin string `json:"user_login"`
}

// ListOpenPullRequestsFromGitHub returns open PRs from GitHub for the repository.
func (h *Handler) ListOpenPullRequestsFromGitHub(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	repoIDStr := c.Param("repo_id")
	repoID, err := strconv.ParseInt(repoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
		return
	}
	repo, err := h.repo.GetRepositoryByID(repoID)
	if err != nil || repo == nil || repo.UserID != userID.(int64) {
		c.JSON(http.StatusNotFound, gin.H{"error": "repository not found"})
		return
	}
	if h.githubToken == "" {
		c.JSON(http.StatusOK, []OpenPRSummary{}) // empty when no token; frontend can show hint
		return
	}
	gh := github.NewClient(h.githubToken)
	prs, err := gh.ListOpenPullRequests(repo.Owner, repo.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to list open PRs: " + err.Error()})
		return
	}
	out := make([]OpenPRSummary, 0, len(prs))
	for _, pr := range prs {
		s := OpenPRSummary{Number: pr.GetNumber(), Title: pr.GetTitle(), State: pr.GetState()}
		if pr.HTMLURL != nil {
			s.HTMLURL = *pr.HTMLURL
		}
		if pr.Head != nil && pr.Head.Ref != nil {
			s.HeadRef = *pr.Head.Ref
		}
		if pr.User != nil && pr.User.Login != nil {
			s.UserLogin = *pr.User.Login
		}
		out = append(out, s)
	}
	c.JSON(http.StatusOK, out)
}

// FetchPullRequestFromGitHub fetches a PR by number from GitHub, stores it, and returns it.
func (h *Handler) FetchPullRequestFromGitHub(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	repoIDStr := c.Param("repo_id")
	repoID, err := strconv.ParseInt(repoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
		return
	}
	repo, err := h.repo.GetRepositoryByID(repoID)
	if err != nil || repo == nil || repo.UserID != userID.(int64) {
		c.JSON(http.StatusNotFound, gin.H{"error": "repository not found"})
		return
	}
	if h.githubToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "GITHUB_TOKEN is not configured; set it in .env to fetch PRs from GitHub"})
		return
	}
	var req struct {
		PRNumber int `json:"pr_number" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pr_number is required"})
		return
	}
	gh := github.NewClient(h.githubToken)
	pr, err := gh.GetPR(repo.Owner, repo.Name, req.PRNumber)
	if err != nil {
		msg := "failed to fetch PR from GitHub: " + err.Error()
		if strings.Contains(err.Error(), "404") {
			msg = "PR #" + strconv.Itoa(req.PRNumber) + " not found. Check the number at https://github.com/" + repo.Owner + "/" + repo.Name + "/pulls — use the GitHub PR # (e.g. 1, 2, 42), not a database ID."
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	headSHA, baseSHA := "", ""
	if pr.Head != nil && pr.Head.SHA != nil {
		headSHA = *pr.Head.SHA
	}
	if pr.Base != nil && pr.Base.SHA != nil {
		baseSHA = *pr.Base.SHA
	}
	headRef, baseRef := "", ""
	if pr.Head != nil && pr.Head.Ref != nil {
		headRef = *pr.Head.Ref
	}
	if pr.Base != nil && pr.Base.Ref != nil {
		baseRef = *pr.Base.Ref
	}
	title, state := "", "open"
	if pr.Title != nil {
		title = *pr.Title
	}
	if pr.State != nil {
		state = *pr.State
	}
	dbPR := &db.PullRequest{
		RepositoryID: repoID,
		Number:       req.PRNumber,
		Title:        title,
		State:        state,
		HeadSHA:      headSHA,
		BaseSHA:      baseSHA,
		HeadRef:      headRef,
		BaseRef:      baseRef,
	}
	if err := h.repo.CreatePullRequest(dbPR); err != nil {
		// May already exist (e.g. from webhook); try to find and return it
		prs, _ := h.repo.ListPullRequestsByRepositoryID(repoID)
		for _, p := range prs {
			if p.Number == req.PRNumber {
				c.JSON(http.StatusOK, p)
				return
			}
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, dbPR)
}

// GetPRDiff returns the raw Git diff for a pull request (used for the "View diff" UI).
func (h *Handler) GetPRDiff(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	repoIDStr := c.Param("repo_id")
	prIDStr := c.Param("pr_id")
	repoID, err := strconv.ParseInt(repoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
		return
	}
	prID, err := strconv.ParseInt(prIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pull request id"})
		return
	}
	repo, err := h.repo.GetRepositoryByID(repoID)
	if err != nil || repo == nil || repo.UserID != userID.(int64) {
		c.JSON(http.StatusNotFound, gin.H{"error": "repository not found"})
		return
	}
	pr, err := h.repo.GetPullRequestByID(prID)
	if err != nil || pr == nil || pr.RepositoryID != repoID {
		c.JSON(http.StatusNotFound, gin.H{"error": "pull request not found"})
		return
	}
	if h.githubToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "GITHUB_TOKEN required to fetch diff"})
		return
	}
	gh := github.NewClient(h.githubToken)
	diff, err := gh.GetPRDiff(repo.Owner, repo.Name, pr.Number)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to fetch PR diff: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"diff": diff})
}

// AnalyzePullRequest runs drift analysis on a PR: fetches diff, extracts endpoints, compares with spec, generates AI suggestions, stores them.
func (h *Handler) AnalyzePullRequest(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	repoIDStr := c.Param("repo_id")
	prIDStr := c.Param("pr_id")
	repoID, err := strconv.ParseInt(repoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
		return
	}
	prID, err := strconv.ParseInt(prIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pull request id"})
		return
	}
	repo, err := h.repo.GetRepositoryByID(repoID)
	if err != nil || repo == nil || repo.UserID != userID.(int64) {
		c.JSON(http.StatusNotFound, gin.H{"error": "repository not found"})
		return
	}
	pr, err := h.repo.GetPullRequestByID(prID)
	if err != nil || pr == nil || pr.RepositoryID != repoID {
		c.JSON(http.StatusNotFound, gin.H{"error": "pull request not found"})
		return
	}
	if h.githubToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "GITHUB_TOKEN required to analyze PRs"})
		return
	}
	// Resolve existing OpenAPI spec
	existingSpecJSON := `{"openapi":"3.0.0","info":{"title":"API","version":"1.0.0"},"paths":{}}`
	if spec, _ := h.repo.GetLatestOpenAPISpec(repoID); spec != nil && spec.Content != "" {
		existingSpecJSON = spec.Content
	}
	var doc openapi3.T
	if err := json.Unmarshal([]byte(existingSpecJSON), &doc); err != nil {
		doc = openapi3.T{OpenAPI: "3.0.0", Info: &openapi3.Info{Title: "API", Version: "1.0.0"}, Paths: openapi3.NewPaths()}
	}
	if doc.Paths == nil {
		doc.Paths = openapi3.NewPaths()
	}

	gh := github.NewClient(h.githubToken)
	prAnalyzer := github.NewPRAnalyzer(gh)
	fileNames, diffText, err := prAnalyzer.AnalyzePR(repo.Owner, repo.Name, pr.Number)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to get PR diff: " + err.Error()})
		return
	}
	endpoints, framework, err := prAnalyzer.ExtractEndpoints(fileNames, diffText)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to extract endpoints: " + err.Error()})
		return
	}
	// Also extract from full file content so we detect endpoints that exist in changed files
	// but weren't in the diff (e.g. unchanged lines in a modified file).
	if framework != "" && pr.HeadRef != "" {
		fullEndpoints, _ := prAnalyzer.ExtractEndpointsFromFullFiles(repo.Owner, repo.Name, pr.HeadRef, fileNames, framework)
		seen := make(map[string]bool)
		for _, e := range endpoints {
			seen[e.Method+":"+e.Path] = true
		}
		for _, e := range fullEndpoints {
			if !seen[e.Method+":"+e.Path] {
				endpoints = append(endpoints, e)
				seen[e.Method+":"+e.Path] = true
			}
		}
	}
	engine := diff.NewDiffEngine()
	diffResult, err := engine.Compare(endpoints, &doc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "diff failed: " + err.Error()})
		return
	}
	// Persist coverage for this repo/PR so GET /repositories/:id/coverage returns it
	if cov := diff.CalculateCoverage(endpoints, &doc); cov != nil {
		_ = h.repo.CreateCoverageScore(&db.CoverageScore{
			RepositoryID:          repoID,
			PullRequestID:         sql.NullInt64{Int64: prID, Valid: true},
			Score:                 cov.Score,
			EndpointsTotal:        cov.EndpointsTotal,
			EndpointsDocumented:   cov.EndpointsDocumented,
			ParametersTotal:       cov.ParametersTotal,
			ParametersDocumented:  cov.ParametersDocumented,
		})
	}
	// Skip AI if no changes to suggest
	if len(diffResult.NewEndpoints) == 0 && len(diffResult.ModifiedEndpoints) == 0 {
		_ = h.repo.UpdatePullRequestAnalyzedAt(prID)
		var msg string
		switch {
		case len(endpoints) == 0:
			msg = "no API routes found in the PR diff — parser may not match this code style, or the PR only changes non-route files"
		default:
			msg = "no API changes detected — " + strconv.Itoa(len(endpoints)) + " route(s) in diff already match the spec"
		}
		c.JSON(http.StatusOK, gin.H{
			"message":             msg,
			"suggestions_count":   0,
			"endpoints_from_diff": len(endpoints),
			"new_count":           0,
			"modified_count":      0,
		})
		return
	}
	// Build AI provider from config (order: OpenAI, Anthropic, Gemini)
	var provider providers.Provider
	if h.cfg != nil && h.cfg.AI.OpenAIAPIKey != "" {
		model := h.cfg.AI.OpenAIModel
		if model == "" {
			model = "gpt-4o"
		}
		provider = providers.NewOpenAIProvider(h.cfg.AI.OpenAIAPIKey, model)
	} else if h.cfg != nil && h.cfg.AI.AnthropicAPIKey != "" {
		model := h.cfg.AI.AnthropicModel
		if model == "" {
			model = "claude-3-5-sonnet-20241022"
		}
		provider = providers.NewAnthropicProvider(h.cfg.AI.AnthropicAPIKey, model)
	} else if h.cfg != nil && h.cfg.AI.GeminiAPIKey != "" {
		model := h.cfg.AI.GeminiModel
		if model == "" {
			model = "gemini-1.5-flash"
		}
		provider = providers.NewGeminiProvider(h.cfg.AI.GeminiAPIKey, model)
	}
	if provider == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "set OPENAI_API_KEY, ANTHROPIC_API_KEY, or GEMINI_API_KEY in .env to run analysis"})
		return
	}
	aiSvc := ai.NewAIService(provider)
	ctx := context.Background()
	aiSuggestions, err := aiSvc.GenerateSuggestions(ctx, diffResult, endpoints, existingSpecJSON)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI suggestions failed: " + err.Error()})
		return
	}
	var createdList []*db.Suggestion
	for _, s := range aiSuggestions {
		specJSON := "{}"
		if s.Spec != nil {
			if b, err := json.Marshal(s.Spec); err == nil {
				specJSON = string(b)
			}
		}
		dbSugg := &db.Suggestion{
			PullRequestID: prID,
			Type:          s.Type,
			Path:          s.Path,
			Method:        s.Method,
			Confidence:    s.Confidence,
			OriginalSpec:  "{}",
			SuggestedSpec: specJSON,
			Status:        "pending",
		}
		if err := h.repo.CreateSuggestion(dbSugg); err != nil {
			continue
		}
		createdList = append(createdList, dbSugg)
	}
	if len(aiSuggestions) > 0 && len(createdList) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "analysis produced suggestions but none could be saved; check backend logs and database"})
		return
	}
	_ = h.repo.UpdatePullRequestAnalyzedAt(prID)
	// Prefer re-load from DB for full shape (timestamps, etc.); if that fails, use createdList so we never drop suggestions
	outSuggestions := createdList
	if len(createdList) > 0 {
		loaded, err := h.repo.GetSuggestionsByPullRequestID(prID)
		if err == nil && len(loaded) > 0 {
			outSuggestions = loaded
		}
	}
	resp := gin.H{
		"message":             "analysis complete",
		"suggestions_count":   len(outSuggestions),
		"endpoints_from_diff": len(endpoints),
		"new_count":           len(diffResult.NewEndpoints),
		"modified_count":      len(diffResult.ModifiedEndpoints),
	}
	if len(outSuggestions) > 0 {
		out := make([]suggestionResponse, len(outSuggestions))
		for i, s := range outSuggestions {
			out[i] = suggestionToResponse(s)
		}
		resp["suggestions"] = out
	}
	c.JSON(http.StatusOK, resp)
}

// Get suggestions for a pull request
func (h *Handler) GetSuggestions(c *gin.Context) {
	prIDStr := c.Param("id")
	prID, err := strconv.ParseInt(prIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pull request id"})
		return
	}

	suggestions, err := h.repo.GetSuggestionsByPullRequestID(prID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if suggestions == nil {
		suggestions = []*db.Suggestion{}
	}
	out := make([]suggestionResponse, len(suggestions))
	for i, s := range suggestions {
		out[i] = suggestionToResponse(s)
	}
	c.JSON(http.StatusOK, out)
}

// Update suggestion
func (h *Handler) UpdateSuggestion(c *gin.Context) {
	suggestionIDStr := c.Param("id")
	suggestionID, err := strconv.ParseInt(suggestionIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid suggestion id"})
		return
	}

	var req struct {
		EditedSpec string `json:"edited_spec"`
		Status     string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	suggestion, err := h.repo.GetSuggestionByID(suggestionID)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "suggestion not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if suggestion == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "suggestion not found"})
		return
	}

	suggestion.EditedSpec.Valid = true
	suggestion.EditedSpec.String = req.EditedSpec
	suggestion.Status = req.Status

	if err := h.repo.UpdateSuggestion(suggestion); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, suggestionToResponse(suggestion))
}

// DeleteSuggestion deletes a suggestion by ID.
func (h *Handler) DeleteSuggestion(c *gin.Context) {
	suggestionIDStr := c.Param("id")
	suggestionID, err := strconv.ParseInt(suggestionIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid suggestion id"})
		return
	}
	if _, err := h.repo.GetSuggestionByID(suggestionID); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "suggestion not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := h.repo.DeleteSuggestion(suggestionID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// ListGeminiModels returns available Gemini models from the Google AI API.
// Query params: page_size (default 50), page_token (optional).
func (h *Handler) ListGeminiModels(c *gin.Context) {
	if h.cfg == nil || h.cfg.AI.GeminiAPIKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "GEMINI_API_KEY must be set to list Gemini models"})
		return
	}
	pageSize := 50
	if ps := c.Query("page_size"); ps != "" {
		if n, err := strconv.Atoi(ps); err == nil && n > 0 {
			if n > 1000 {
				n = 1000
			}
			pageSize = n
		}
	}
	pageToken := c.Query("page_token")
	ctx := c.Request.Context()
	models, nextToken, err := providers.ListGeminiModels(ctx, h.cfg.AI.GeminiAPIKey, pageSize, pageToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	resp := gin.H{"models": models}
	if nextToken != "" {
		resp["next_page_token"] = nextToken
	}
	c.JSON(http.StatusOK, resp)
}

// Get coverage score
func (h *Handler) GetCoverageScore(c *gin.Context) {
	repoIDStr := c.Param("repo_id")
	repoID, err := strconv.ParseInt(repoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
		return
	}

	score, err := h.repo.GetLatestCoverageScore(repoID)
	if err != nil {
		if err != sql.ErrNoRows {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		// No stored coverage: try to compute from default branch if we have token and repo access
		userID, ok := c.Get("user_id")
		if !ok {
			c.JSON(http.StatusOK, nil)
			return
		}
		repo, err := h.repo.GetRepositoryByID(repoID)
		if err != nil || repo == nil || repo.UserID != userID.(int64) {
			c.JSON(http.StatusOK, nil)
			return
		}
		if h.githubToken == "" {
			c.JSON(http.StatusOK, nil)
			return
		}
		gh := github.NewClient(h.githubToken)
		paths, defaultBranch, err := gh.GetDefaultBranchSourcePaths(repo.Owner, repo.Name, 25)
		if err != nil || len(paths) == 0 {
			c.JSON(http.StatusOK, nil)
			return
		}
		pathContent := make(map[string]string)
		for _, p := range paths {
			if content, err := gh.GetFileContent(repo.Owner, repo.Name, p, defaultBranch); err == nil {
				pathContent[p] = content
			}
		}
		if len(pathContent) == 0 {
			c.JSON(http.StatusOK, nil)
			return
		}
		det := analyzer.NewDetector()
		framework := det.FrameworkFromFiles(paths)
		if framework == "" {
			c.JSON(http.StatusOK, nil)
			return
		}
		endpoints, err := det.ExtractEndpointsFromContent(framework, pathContent)
		if err != nil || len(endpoints) == 0 {
			c.JSON(http.StatusOK, nil)
			return
		}
		existingSpecJSON := `{"openapi":"3.0.0","info":{"title":"API","version":"1.0.0"},"paths":{}}`
		if spec, _ := h.repo.GetLatestOpenAPISpec(repoID); spec != nil && spec.Content != "" {
			existingSpecJSON = spec.Content
		}
		var doc openapi3.T
		if err := json.Unmarshal([]byte(existingSpecJSON), &doc); err != nil {
			c.JSON(http.StatusOK, nil)
			return
		}
		if doc.Paths == nil {
			doc.Paths = openapi3.NewPaths()
		}
		cov := diff.CalculateCoverage(endpoints, &doc)
		if cov == nil {
			c.JSON(http.StatusOK, nil)
			return
		}
		dbScore := &db.CoverageScore{
			RepositoryID:         repoID,
			PullRequestID:        sql.NullInt64{Valid: false},
			Score:                cov.Score,
			EndpointsTotal:       cov.EndpointsTotal,
			EndpointsDocumented:  cov.EndpointsDocumented,
			ParametersTotal:      cov.ParametersTotal,
			ParametersDocumented: cov.ParametersDocumented,
		}
		if err := h.repo.CreateCoverageScore(dbScore); err != nil {
			c.JSON(http.StatusOK, nil)
			return
		}
		c.JSON(http.StatusOK, dbScore)
		return
	}

	c.JSON(http.StatusOK, score)
}

// Get OpenAPI spec
func (h *Handler) GetOpenAPISpec(c *gin.Context) {
	repoIDStr := c.Param("repo_id")
	repoID, err := strconv.ParseInt(repoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid repository id"})
		return
	}

	spec, err := h.repo.GetLatestOpenAPISpec(repoID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "openapi spec not found"})
		return
	}

	c.JSON(http.StatusOK, spec)
}

// HandleGitHubWebhook handles incoming GitHub webhook events
func (h *Handler) HandleGitHubWebhook(c *gin.Context) {
	// Read the body first (needed for validation and handler)
	payload, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read payload"})
		return
	}

	// Validate webhook secret if configured
	if h.webhookSecret != "" {
		signature := c.GetHeader("X-Hub-Signature-256")
		if signature == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing signature"})
			return
		}

		// Validate signature using HMAC SHA-256
		if !validateWebhookSignature(signature, payload, h.webhookSecret) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid signature"})
			return
		}
	}

	// Reset body for handler to read
	c.Request.Body = &bodyReader{data: payload}

	// Convert Gin context to http.ResponseWriter and http.Request
	// The webhook handler expects standard http types
	h.webhookHandler.HandlePRWebhook(c.Writer, c.Request)
}

// validateWebhookSignature validates the GitHub webhook signature
func validateWebhookSignature(signature string, payload []byte, secret string) bool {
	// Signature format: sha256=<hex_digest>
	parts := strings.Split(signature, "=")
	if len(parts) != 2 || parts[0] != "sha256" {
		return false
	}

	expectedHash := parts[1]

	// Compute HMAC SHA-256
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	computedHash := hex.EncodeToString(mac.Sum(nil))

	// Constant-time comparison to prevent timing attacks
	return hmac.Equal([]byte(expectedHash), []byte(computedHash))
}

// bodyReader implements io.ReadCloser to allow reading the body multiple times
type bodyReader struct {
	data []byte
	pos  int
}

func (br *bodyReader) Read(p []byte) (n int, err error) {
	if br.pos >= len(br.data) {
		return 0, http.ErrBodyReadAfterClose
	}
	n = copy(p, br.data[br.pos:])
	br.pos += n
	return n, nil
}

func (br *bodyReader) Close() error {
	return nil
}
