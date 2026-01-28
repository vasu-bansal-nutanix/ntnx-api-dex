package api

import (
	"github.com/gin-gonic/gin"
)

func SetupRoutes(handler *Handler) *gin.Engine {
	router := gin.Default()

	// Middleware
	router.Use(CORSMiddleware())

	// Health check (no auth)
	router.GET("/health", handler.HealthCheck)

	// Webhook routes (no auth, GitHub sends webhooks directly)
	router.POST("/webhooks/github", handler.HandleGitHubWebhook)

	// API routes (with auth)
	api := router.Group("/api/v1")
	api.Use(AuthMiddleware())

	// Repositories
	api.GET("/repositories", handler.GetRepositories)
	api.GET("/repositories/:repo_id", handler.GetRepository)
	api.POST("/repositories", handler.CreateRepository)

	// Pull requests (by id)
	api.GET("/pull-requests/:id", handler.GetPullRequest)

	// Pull requests for a repository
	api.GET("/repositories/:repo_id/pull-requests", handler.ListPullRequests)
	api.GET("/repositories/:repo_id/pull-requests/open", handler.ListOpenPullRequestsFromGitHub)
	api.POST("/repositories/:repo_id/pull-requests/fetch", handler.FetchPullRequestFromGitHub)
	api.GET("/repositories/:repo_id/pull-requests/:pr_id/diff", handler.GetPRDiff)
	api.POST("/repositories/:repo_id/pull-requests/:pr_id/analyze", handler.AnalyzePullRequest)

	// Suggestions
	api.GET("/pull-requests/:id/suggestions", handler.GetSuggestions)
	api.PATCH("/suggestions/:id", handler.UpdateSuggestion)
	api.DELETE("/suggestions/:id", handler.DeleteSuggestion)

	// Coverage
	api.GET("/repositories/:repo_id/coverage", handler.GetCoverageScore)

	// OpenAPI specs
	api.GET("/repositories/:repo_id/openapi", handler.GetOpenAPISpec)

	// AI providers
	api.GET("/ai/gemini/models", handler.ListGeminiModels)

	return router
}
