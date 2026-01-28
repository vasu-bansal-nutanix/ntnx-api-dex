-- Users table
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    github_id BIGINT UNIQUE NOT NULL,
    username VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    avatar_url TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Repositories table
CREATE TABLE repositories (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    owner VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    full_name VARCHAR(511) NOT NULL,
    installation_id BIGINT NOT NULL,
    openapi_path VARCHAR(512) DEFAULT 'openapi.yaml',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(owner, name)
);

-- Pull requests table
CREATE TABLE pull_requests (
    id BIGSERIAL PRIMARY KEY,
    repository_id BIGINT NOT NULL REFERENCES repositories(id) ON DELETE CASCADE,
    number INTEGER NOT NULL,
    title TEXT NOT NULL,
    state VARCHAR(50) NOT NULL,
    head_sha VARCHAR(40) NOT NULL,
    base_sha VARCHAR(40) NOT NULL,
    head_ref VARCHAR(255) NOT NULL,
    base_ref VARCHAR(255) NOT NULL,
    analyzed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(repository_id, number)
);

-- OpenAPI specs table
CREATE TABLE openapi_specs (
    id BIGSERIAL PRIMARY KEY,
    repository_id BIGINT NOT NULL REFERENCES repositories(id) ON DELETE CASCADE,
    version VARCHAR(50) NOT NULL,
    content TEXT NOT NULL,
    commit_sha VARCHAR(40),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Suggestions table
CREATE TABLE suggestions (
    id BIGSERIAL PRIMARY KEY,
    pull_request_id BIGINT NOT NULL REFERENCES pull_requests(id) ON DELETE CASCADE,
    type VARCHAR(50) NOT NULL,
    path VARCHAR(512),
    method VARCHAR(10),
    confidence VARCHAR(20) NOT NULL,
    original_spec TEXT NOT NULL,
    suggested_spec TEXT NOT NULL,
    edited_spec TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Coverage scores table
CREATE TABLE coverage_scores (
    id BIGSERIAL PRIMARY KEY,
    repository_id BIGINT NOT NULL REFERENCES repositories(id) ON DELETE CASCADE,
    pull_request_id BIGINT REFERENCES pull_requests(id) ON DELETE SET NULL,
    score DECIMAL(5,2) NOT NULL,
    endpoints_total INTEGER NOT NULL,
    endpoints_documented INTEGER NOT NULL,
    parameters_total INTEGER NOT NULL,
    parameters_documented INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_repositories_user_id ON repositories(user_id);
CREATE INDEX idx_pull_requests_repository_id ON pull_requests(repository_id);
CREATE INDEX idx_suggestions_pull_request_id ON suggestions(pull_request_id);
CREATE INDEX idx_openapi_specs_repository_id ON openapi_specs(repository_id);
CREATE INDEX idx_coverage_scores_repository_id ON coverage_scores(repository_id);
CREATE INDEX idx_coverage_scores_pull_request_id ON coverage_scores(pull_request_id);
