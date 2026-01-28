# APIdex: AI-Powered API Documentation Drift Solution

APIdex is a comprehensive system that automatically detects API documentation drift by analyzing code changes in pull requests, uses AI to generate accurate OpenAPI specification updates, and provides a web interface for reviewing and refining suggestions before creating pull requests with updated documentation.

## Features

- **Multi-language Support**: Analyzes code in Node.js/TypeScript, Python, Java, and Go
- **Framework Detection**: Automatically detects Express, Fastify, Flask, FastAPI, Django, Spring Boot, Gin, Echo, and more
- **AI-Powered Suggestions**: Uses OpenAI, Anthropic, Google Gemini, or OpenAI-compatible models to generate OpenAPI spec updates
- **Interactive Editor**: Review and edit AI-generated suggestions with live validation
- **Live Swagger Preview**: See your API documentation in real-time as you make changes
- **Coverage Scoring**: Track documentation coverage with detailed metrics
- **One-Click PR Creation**: Generate pull requests with updated specifications
- **GitHub Integration**: Webhook support for automatic PR analysis

## Architecture

The system consists of:

- **Go Backend**: REST API server with code analysis, diff engine, and AI integration
- **React Frontend**: Modern web interface built with Vite and TypeScript
- **PostgreSQL Database**: Stores repositories, pull requests, suggestions, and coverage scores
- **GitHub Integration**: Webhook handlers and PR management

## Prerequisites

- Go 1.21 or higher
- Node.js 18 or higher
- PostgreSQL 15 or higher
- Docker and Docker Compose (optional, for containerized deployment)

## Setup

### 1. Clone the Repository

```bash
git clone <repository-url>
cd ntnx-api-drift
```

### 2. Database Setup

Start PostgreSQL (using Docker Compose or your own instance):

```bash
docker-compose up -d postgres
```

Run migrations:

```bash
# Install golang-migrate if not already installed
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations
migrate -path migrations -database "postgres://apidex:apidex@localhost:5432/apidex?sslmode=disable" up
```

### 3. Backend Setup

Create a `.env` file in the root directory:

```env
# Server
PORT=8080
HOST=0.0.0.0

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=apidex
DB_PASSWORD=apidex
DB_NAME=apidex
DB_SSLMODE=disable

# GitHub (optional for webhook support)
GITHUB_APP_ID=your_app_id
GITHUB_PRIVATE_KEY_PATH=/path/to/private-key.pem
GITHUB_WEBHOOK_SECRET=your_webhook_secret
GITHUB_OAUTH_CLIENT_ID=your_oauth_client_id
GITHUB_OAUTH_SECRET=your_oauth_secret
# Personal access token for listing/fetching PRs from GitHub (Drift Detection page)
GITHUB_TOKEN=ghp_xxxx

# AI Providers (set one or more; analysis uses OpenAI > Anthropic > Gemini)
OPENAI_API_KEY=your_openai_key
ANTHROPIC_API_KEY=your_anthropic_key
GEMINI_API_KEY=your_gemini_key
OPENAI_MODEL=gpt-4o
ANTHROPIC_MODEL=claude-3-5-sonnet-20241022
GEMINI_MODEL=gemini-1.5-flash
OPENAI_BASE_URL=  # Optional, for OpenAI-compatible APIs
```

To verify token and model before running the server:

```bash
go run ./cmd/check-ai
```

It reports provider, token presence, model, and runs a minimal AI request. If the model name is wrong (e.g. `chatgpt-4o-latest`), use a valid API model id such as `gpt-4o` or `gpt-4o-mini`. With Gemini configured, `go run ./cmd/check-ai --list-models` lists available Gemini models that support `generateContent`.

Install dependencies and run the backend:

```bash
go mod download
go run cmd/server/main.go
```

The backend will start on `http://localhost:8080`.

### 4. Frontend Setup

Navigate to the web directory and install dependencies:

```bash
cd web
npm install
```

Start the development server:

```bash
npm run dev
```

The frontend will start on `http://localhost:3000`.

### 5. Docker Setup (Alternative)

Run everything with Docker Compose:

```bash
docker-compose up -d
```

This will start:
- PostgreSQL on port 5432
- Backend on port 8080
- Frontend on port 3000

## Usage

### 1. Connect a Repository

1. Navigate to the Dashboard
2. Connect your GitHub repository (requires GitHub OAuth setup)
3. Configure the OpenAPI spec path (default: `openapi.yaml`)

### 2. Analyze a Pull Request

1. When a PR is opened, APIdex will automatically analyze it (via webhook)
2. Or manually trigger analysis from the Drift Detection page
3. View detected changes and AI-generated suggestions

### 3. Review and Edit Suggestions

1. Select a suggestion from the list
2. Review the AI-generated OpenAPI spec update
3. Edit the spec in the editor (with JSON validation)
4. Preview changes in the Swagger UI
5. Approve or reject suggestions

### 4. Create a Pull Request

1. Once suggestions are approved, click "Create Pull Request"
2. Review the branch name and commit message
3. APIdex will create a new PR with the updated OpenAPI specification

## Development

### Project Structure

```
ntnx-api-drift/
├── cmd/server/          # Backend entry point
├── internal/
│   ├── api/            # HTTP handlers and routes
│   ├── analyzer/       # Code analysis engine
│   ├── diff/           # OpenAPI diff engine
│   ├── ai/             # AI service layer
│   ├── github/         # GitHub integration
│   ├── db/             # Database models and repository
│   └── webhooks/       # Webhook handlers
├── web/                # React frontend
├── migrations/         # Database migrations
├── config/             # Configuration
└── docker-compose.yml  # Docker setup
```

### Running Tests

```bash
# Backend tests
go test ./...

# Frontend tests (when implemented)
cd web
npm test
```

### Building for Production

```bash
# Backend
go build -o apidex ./cmd/server

# Frontend
cd web
npm run build
```

## Configuration

### AI Provider Selection

The system supports multiple AI providers:

- **OpenAI**: Set `OPENAI_API_KEY` and `OPENAI_MODEL`
- **Anthropic**: Set `ANTHROPIC_API_KEY` and `ANTHROPIC_MODEL`
- **Google Gemini**: Set `GEMINI_API_KEY` and `GEMINI_MODEL` (default `gemini-1.5-flash`). Get a key at [Google AI Studio](https://aistudio.google.com/apikey). You can list available models via `GET /api/v1/ai/gemini/models` (query params: `page_size`, `page_token`) or `go run ./cmd/check-ai --list-models`.
- **OpenAI-Compatible**: Set `OPENAI_BASE_URL` and use OpenAI-compatible API

The provider is selected in order: OpenAI, then Anthropic, then Gemini (first available key wins).

### GitHub Integration

To enable GitHub webhook support:

1. Create a GitHub App
2. Set webhook URL to `https://your-domain.com/webhooks/github`
3. Configure required permissions (read/write PRs, read code)
4. Set environment variables for App ID, private key, and webhook secret

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

[Add your license here]

## Support

For issues and questions, please open an issue on GitHub.
