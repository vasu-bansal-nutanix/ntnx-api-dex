package db

import (
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

type DBRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *DBRepository {
	return &DBRepository{db: db}
}

// User methods
func (r *DBRepository) CreateUser(user *User) error {
	query := `INSERT INTO users (github_id, username, email, avatar_url, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	err := r.db.QueryRow(query, user.GitHubID, user.Username, user.Email, user.AvatarURL, time.Now(), time.Now()).Scan(&user.ID)
	return err
}

func (r *DBRepository) GetUserByGitHubID(githubID int64) (*User, error) {
	user := &User{}
	query := `SELECT id, github_id, username, email, avatar_url, created_at, updated_at
	          FROM users WHERE github_id = $1`
	err := r.db.QueryRow(query, githubID).Scan(
		&user.ID, &user.GitHubID, &user.Username, &user.Email, &user.AvatarURL, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// Repository methods
func (r *DBRepository) CreateRepository(repo *Repository) error {
	query := `INSERT INTO repositories (user_id, owner, name, full_name, installation_id, openapi_path, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`
	err := r.db.QueryRow(query, repo.UserID, repo.Owner, repo.Name, repo.FullName, repo.InstallationID, repo.OpenAPIPath, time.Now(), time.Now()).Scan(&repo.ID)
	return err
}

func (r *DBRepository) GetRepositoryByID(id int64) (*Repository, error) {
	repo := &Repository{}
	query := `SELECT id, user_id, owner, name, full_name, installation_id, openapi_path, created_at, updated_at
	          FROM repositories WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&repo.ID, &repo.UserID, &repo.Owner, &repo.Name, &repo.FullName, &repo.InstallationID, &repo.OpenAPIPath, &repo.CreatedAt, &repo.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return repo, nil
}

func (r *DBRepository) GetRepositoryByFullName(owner, name string) (*Repository, error) {
	repo := &Repository{}
	query := `SELECT id, user_id, owner, name, full_name, installation_id, openapi_path, created_at, updated_at
	          FROM repositories WHERE owner = $1 AND name = $2`
	err := r.db.QueryRow(query, owner, name).Scan(
		&repo.ID, &repo.UserID, &repo.Owner, &repo.Name, &repo.FullName, &repo.InstallationID, &repo.OpenAPIPath, &repo.CreatedAt, &repo.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return repo, nil
}

func (r *DBRepository) ListRepositoriesByUserID(userID int64) ([]*Repository, error) {
	query := `SELECT id, user_id, owner, name, full_name, installation_id, openapi_path, created_at, updated_at
	          FROM repositories WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var repos []*Repository
	for rows.Next() {
		repo := &Repository{}
		err := rows.Scan(
			&repo.ID, &repo.UserID, &repo.Owner, &repo.Name, &repo.FullName, &repo.InstallationID, &repo.OpenAPIPath, &repo.CreatedAt, &repo.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		repos = append(repos, repo)
	}
	return repos, nil
}

// PullRequest methods
func (r *DBRepository) CreatePullRequest(pr *PullRequest) error {
	query := `INSERT INTO pull_requests (repository_id, number, title, state, head_sha, base_sha, head_ref, base_ref, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`
	err := r.db.QueryRow(query, pr.RepositoryID, pr.Number, pr.Title, pr.State, pr.HeadSHA, pr.BaseSHA, pr.HeadRef, pr.BaseRef, time.Now(), time.Now()).Scan(&pr.ID)
	return err
}

func (r *DBRepository) GetPullRequestByID(id int64) (*PullRequest, error) {
	pr := &PullRequest{}
	query := `SELECT id, repository_id, number, title, state, head_sha, base_sha, head_ref, base_ref, analyzed_at, created_at, updated_at
	          FROM pull_requests WHERE id = $1`
	var analyzedAt sql.NullTime
	err := r.db.QueryRow(query, id).Scan(
		&pr.ID, &pr.RepositoryID, &pr.Number, &pr.Title, &pr.State, &pr.HeadSHA, &pr.BaseSHA, &pr.HeadRef, &pr.BaseRef, &analyzedAt, &pr.CreatedAt, &pr.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	pr.AnalyzedAt = analyzedAt
	return pr, nil
}

func (r *DBRepository) UpdatePullRequestAnalyzedAt(id int64) error {
	query := `UPDATE pull_requests SET analyzed_at = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(query, time.Now(), time.Now(), id)
	return err
}

func (r *DBRepository) ListPullRequestsByRepositoryID(repoID int64) ([]*PullRequest, error) {
	query := `SELECT id, repository_id, number, title, state, head_sha, base_sha, head_ref, base_ref, analyzed_at, created_at, updated_at
	          FROM pull_requests WHERE repository_id = $1 ORDER BY number DESC`
	rows, err := r.db.Query(query, repoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []*PullRequest
	for rows.Next() {
		pr := &PullRequest{}
		var analyzedAt sql.NullTime
		err := rows.Scan(
			&pr.ID, &pr.RepositoryID, &pr.Number, &pr.Title, &pr.State, &pr.HeadSHA, &pr.BaseSHA, &pr.HeadRef, &pr.BaseRef, &analyzedAt, &pr.CreatedAt, &pr.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		pr.AnalyzedAt = analyzedAt
		prs = append(prs, pr)
	}
	return prs, nil
}

// Suggestion methods
func (r *DBRepository) CreateSuggestion(suggestion *Suggestion) error {
	query := `INSERT INTO suggestions (pull_request_id, type, path, method, confidence, original_spec, suggested_spec, status, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`
	err := r.db.QueryRow(query, suggestion.PullRequestID, suggestion.Type, suggestion.Path, suggestion.Method, suggestion.Confidence, suggestion.OriginalSpec, suggestion.SuggestedSpec, suggestion.Status, time.Now(), time.Now()).Scan(&suggestion.ID)
	return err
}

func (r *DBRepository) GetSuggestionByID(id int64) (*Suggestion, error) {
	s := &Suggestion{}
	var editedSpec sql.NullString
	query := `SELECT id, pull_request_id, type, path, method, confidence, original_spec, suggested_spec, edited_spec, status, created_at, updated_at
	          FROM suggestions WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&s.ID, &s.PullRequestID, &s.Type, &s.Path, &s.Method, &s.Confidence, &s.OriginalSpec, &s.SuggestedSpec, &editedSpec, &s.Status, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	s.EditedSpec = editedSpec
	return s, nil
}

func (r *DBRepository) GetSuggestionsByPullRequestID(prID int64) ([]*Suggestion, error) {
	query := `SELECT id, pull_request_id, type, path, method, confidence, original_spec, suggested_spec, edited_spec, status, created_at, updated_at
	          FROM suggestions WHERE pull_request_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(query, prID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var suggestions []*Suggestion
	for rows.Next() {
		s := &Suggestion{}
		var editedSpec sql.NullString
		err := rows.Scan(
			&s.ID, &s.PullRequestID, &s.Type, &s.Path, &s.Method, &s.Confidence, &s.OriginalSpec, &s.SuggestedSpec, &editedSpec, &s.Status, &s.CreatedAt, &s.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		s.EditedSpec = editedSpec
		suggestions = append(suggestions, s)
	}
	return suggestions, nil
}

func (r *DBRepository) UpdateSuggestion(suggestion *Suggestion) error {
	query := `UPDATE suggestions SET edited_spec = $1, status = $2, updated_at = $3 WHERE id = $4`
	_, err := r.db.Exec(query, suggestion.EditedSpec, suggestion.Status, time.Now(), suggestion.ID)
	return err
}

func (r *DBRepository) DeleteSuggestion(id int64) error {
	_, err := r.db.Exec(`DELETE FROM suggestions WHERE id = $1`, id)
	return err
}

// OpenAPISpec methods
func (r *DBRepository) CreateOpenAPISpec(spec *OpenAPISpec) error {
	query := `INSERT INTO openapi_specs (repository_id, version, content, commit_sha, created_at)
	          VALUES ($1, $2, $3, $4, $5) RETURNING id`
	err := r.db.QueryRow(query, spec.RepositoryID, spec.Version, spec.Content, spec.CommitSHA, time.Now()).Scan(&spec.ID)
	return err
}

func (r *DBRepository) GetLatestOpenAPISpec(repositoryID int64) (*OpenAPISpec, error) {
	spec := &OpenAPISpec{}
	query := `SELECT id, repository_id, version, content, commit_sha, created_at
	          FROM openapi_specs WHERE repository_id = $1 ORDER BY created_at DESC LIMIT 1`
	err := r.db.QueryRow(query, repositoryID).Scan(
		&spec.ID, &spec.RepositoryID, &spec.Version, &spec.Content, &spec.CommitSHA, &spec.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return spec, nil
}

// CoverageScore methods
func (r *DBRepository) CreateCoverageScore(score *CoverageScore) error {
	query := `INSERT INTO coverage_scores (repository_id, pull_request_id, score, endpoints_total, endpoints_documented, parameters_total, parameters_documented, created_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`
	var prID sql.NullInt64
	if score.PullRequestID.Valid {
		prID = score.PullRequestID
	}
	err := r.db.QueryRow(query, score.RepositoryID, prID, score.Score, score.EndpointsTotal, score.EndpointsDocumented, score.ParametersTotal, score.ParametersDocumented, time.Now()).Scan(&score.ID)
	return err
}

func (r *DBRepository) GetLatestCoverageScore(repositoryID int64) (*CoverageScore, error) {
	score := &CoverageScore{}
	query := `SELECT id, repository_id, pull_request_id, score, endpoints_total, endpoints_documented, parameters_total, parameters_documented, created_at
	          FROM coverage_scores WHERE repository_id = $1 ORDER BY created_at DESC LIMIT 1`
	var prID sql.NullInt64
	err := r.db.QueryRow(query, repositoryID).Scan(
		&score.ID, &score.RepositoryID, &prID, &score.Score, &score.EndpointsTotal, &score.EndpointsDocumented, &score.ParametersTotal, &score.ParametersDocumented, &score.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	score.PullRequestID = prID
	return score, nil
}
