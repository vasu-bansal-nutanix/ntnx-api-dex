import { useEffect, useState } from 'react'
import { useSearchParams, useNavigate } from 'react-router-dom'
import { apiService, Suggestion, PullRequest, Repository, OpenPRSummary, toSpecString } from '../services/api'
import SuggestionEditor from '../components/SuggestionEditor'
import SwaggerPreview from '../components/SwaggerPreview'
import PRCreator from '../components/PRCreator'
import PrDiffView from '../components/PrDiffView'
import './DriftDetection.css'

function DriftDetection() {
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const repoId = searchParams.get('repo')
  const prId = searchParams.get('pr')

  const [repositories, setRepositories] = useState<Repository[]>([])
  const [repository, setRepository] = useState<Repository | null>(null)
  const [pullRequests, setPullRequests] = useState<PullRequest[]>([])
  const [pullRequest, setPullRequest] = useState<PullRequest | null>(null)
  const [suggestions, setSuggestions] = useState<Suggestion[]>([])
  const [selectedSuggestion, setSelectedSuggestion] = useState<Suggestion | null>(null)
  const [loading, setLoading] = useState(true)
  const [prNumberInput, setPrNumberInput] = useState('')
  const [_fetchingPr, _setFetchingPr] = useState(false)
  const [fetchError, setFetchError] = useState<string | null>(null)
  const [openPRs, setOpenPRs] = useState<OpenPRSummary[]>([])
  const [loadingOpenPRs, setLoadingOpenPRs] = useState(false)
  const [openingPrNumber, setOpeningPrNumber] = useState<number | null>(null)
  const [showPrNumberFallback, setShowPrNumberFallback] = useState(false)
  const [analyzing, setAnalyzing] = useState(false)
  const [analysisError, setAnalysisError] = useState<string | null>(null)
  const [analysisMessage, setAnalysisMessage] = useState<string | null>(null)
  const [prDiffOpen, setPrDiffOpen] = useState(true)
  const [prDiff, setPrDiff] = useState<string | null>(null)
  const [prDiffLoading, setPrDiffLoading] = useState(false)
  const [prDiffError, setPrDiffError] = useState<string | null>(null)

  // Load repos when no repo selected (for repo picker)
  useEffect(() => {
    if (!repoId) {
      apiService.getRepositories().then(setRepositories).catch(console.error).finally(() => setLoading(false))
      return
    }
    setLoading(true)
    const id = parseInt(repoId, 10)
    if (Number.isNaN(id)) {
      setLoading(false)
      return
    }
    Promise.all([
      apiService.getRepository(id),
      apiService.getPullRequests(id),
    ]).then(([r, prs]) => {
      setRepository(r)
      setPullRequests(Array.isArray(prs) ? prs : [])
    }).catch((e) => {
      console.error(e)
      setRepository(null)
      setPullRequests([])
    }).finally(() => setLoading(false))

    setLoadingOpenPRs(true)
    apiService.getOpenPullRequests(id).then((list) => setOpenPRs(Array.isArray(list) ? list : [])).catch(() => setOpenPRs([])).finally(() => setLoadingOpenPRs(false))
  }, [repoId])

  // When we have a PR selected, load PR details and suggestions
  useEffect(() => {
    if (!prId || !repoId) return
    setAnalysisMessage(null)
    setAnalysisError(null)
    setPrDiff(null)
    setPrDiffError(null)
    setPrDiffLoading(false)
    setLoading(true)
    const id = parseInt(prId, 10)
    if (Number.isNaN(id)) {
      setLoading(false)
      return
    }
    Promise.all([
      apiService.getPullRequest(id),
      apiService.getSuggestions(id),
    ]).then(([pr, suggs]) => {
      setPullRequest(pr)
      const list = Array.isArray(suggs) ? suggs : []
      setSuggestions(list)
      if (list.length > 0) setSelectedSuggestion(list[0])
    }).catch(console.error).finally(() => setLoading(false))
  }, [prId, repoId])

  // Keep selection in sync when suggestions list changes (e.g. after delete)
  useEffect(() => {
    const list = suggestions ?? []
    if (!selectedSuggestion) return
    if (list.some((s) => s.id === selectedSuggestion.id)) return
    setSelectedSuggestion(list.length > 0 ? list[0] : null)
  }, [suggestions, selectedSuggestion])

  // Fetch PR diff when viewing a PR (so it can be shown beside the editor)
  useEffect(() => {
    if (!repoId || !prId || prDiffLoading) return
    const rId = parseInt(repoId, 10)
    const pId = parseInt(prId, 10)
    if (Number.isNaN(rId) || Number.isNaN(pId)) return
    setPrDiffLoading(true)
    setPrDiffError(null)
    apiService
      .getPRDiff(rId, pId)
      .then((r) => setPrDiff(r.diff ?? ''))
      .catch((e: unknown) => {
        const msg =
          e &&
          typeof e === 'object' &&
          'response' in e &&
          e.response &&
          typeof e.response === 'object' &&
          'data' in e.response &&
          typeof (e.response as { data?: { error?: string } }).data?.error === 'string'
            ? (e.response as { data: { error: string } }).data.error
            : 'Failed to load diff'
        setPrDiffError(msg)
      })
      .finally(() => setPrDiffLoading(false))
  }, [repoId, prId])

  const handleOpenPr = async (prNumber: number): Promise<boolean> => {
    if (!repoId) return false
    setOpeningPrNumber(prNumber)
    setFetchError(null)
    try {
      const pr = await apiService.fetchPullRequestFromGitHub(parseInt(repoId, 10), prNumber)
      setPullRequests((prev) => (prev.some((p) => p.id === pr.id) ? prev : [pr, ...prev]))
      navigate(`/drift?repo=${repoId}&pr=${pr.id}`, { replace: true })
      return true
    } catch (err: unknown) {
      const msg = err && typeof err === 'object' && 'response' in err && err.response && typeof err.response === 'object' && 'data' in err.response && typeof (err.response as { data?: { error?: string } }).data?.error === 'string'
        ? (err.response as { data: { error: string } }).data.error
        : 'Failed to open PR. Is GITHUB_TOKEN set in the backend .env?'
      setFetchError(msg)
      return false
    } finally {
      setOpeningPrNumber(null)
    }
  }

  const handleFetchPrByNumber = async (e: React.FormEvent) => {
    e.preventDefault()
    const num = parseInt(prNumberInput.trim(), 10)
    if (!repoId || Number.isNaN(num) || num < 1) {
      setFetchError('Enter a valid PR number')
      return
    }
    const ok = await handleOpenPr(num)
    if (ok) setPrNumberInput('')
  }

  const handleRunAnalysis = async () => {
    if (!repoId || !prId) return
    setAnalysisError(null)
    setAnalysisMessage(null)
    setAnalyzing(true)
    try {
      const result = await apiService.analyzePullRequest(parseInt(repoId, 10), parseInt(prId, 10))
      const count = typeof result?.suggestions_count === 'number' ? result.suggestions_count : 0
      const msg = result?.message ?? (count > 0 ? `Analysis complete, ${count} suggestion(s).` : 'No API changes detected.')
      setAnalysisMessage(msg)
      const r = result as { suggestions?: unknown }
      const fromResponse = Array.isArray(r?.suggestions) ? (r.suggestions as Suggestion[]) : null
      const prIdNum = parseInt(prId, 10)
      const [pr, fetched] = await Promise.all([
        apiService.getPullRequest(prIdNum),
        apiService.getSuggestions(prIdNum),
      ])
      setPullRequest(pr)
      let list: Suggestion[] = (fromResponse && fromResponse.length > 0 ? fromResponse : null) ?? (Array.isArray(fetched) ? fetched : [])
      if (count > 0 && list.length === 0) {
        const retry = await apiService.getSuggestions(prIdNum)
        list = Array.isArray(retry) ? retry : []
      }
      setSuggestions(list)
      if (list.length > 0) setSelectedSuggestion(list[0])
    } catch (err: unknown) {
      const msg = err && typeof err === 'object' && 'response' in err && err.response && typeof err.response === 'object' && 'data' in err.response && typeof (err.response as { data?: { error?: string } }).data?.error === 'string'
        ? (err.response as { data: { error: string } }).data.error
        : 'Analysis failed. Ensure GITHUB_TOKEN and one of OPENAI_API_KEY, ANTHROPIC_API_KEY, or GEMINI_API_KEY is set in the backend .env.'
      setAnalysisError(msg)
    } finally {
      setAnalyzing(false)
    }
  }

  const handleSuggestionUpdate = async (suggestion: Suggestion) => {
    try {
      const updated = await apiService.updateSuggestion(suggestion.id, {
        edited_spec: suggestion.edited_spec || suggestion.suggested_spec,
        status: suggestion.status,
      })
      setSuggestions((prev) =>
        prev.map((s) => (s.id === suggestion.id ? updated : s))
      )
      if (selectedSuggestion?.id === suggestion.id) {
        setSelectedSuggestion(updated)
      }
    } catch (err) {
      console.error('Failed to update suggestion:', err)
    }
  }

  const handleDeleteSuggestion = async (e: React.MouseEvent, id: number) => {
    e.stopPropagation()
    if (!window.confirm('Delete this suggestion? This cannot be undone.')) return
    try {
      await apiService.deleteSuggestion(id)
      setSuggestions((prev) => prev.filter((s) => s.id !== id))
    } catch (err) {
      console.error('Failed to delete suggestion:', err)
    }
  }

  const formatSuggestionDate = (iso: string) => {
    if (!iso) return ''
    const d = new Date(iso)
    const timeStr = d.toLocaleTimeString(undefined, { hour: 'numeric', minute: '2-digit' })
    const dateStr = d.toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' })
    return `${dateStr}, ${timeStr}`
  }

  if (loading && !repository && !pullRequest) {
    return <div className="drift-loading">Loading...</div>
  }
  // Repository and PR in URL but PR not loaded yet
  if (repoId && prId && !pullRequest) {
    return <div className="drift-loading">Loading pull request…</div>
  }

  // No repository selected: show repo picker
  if (!repoId) {
    return (
      <div className="drift-detection">
        <h1>Drift Detection</h1>
        <p className="drift-subtitle">Select a repository to analyze pull requests for API documentation drift.</p>
        <div className="repo-picker">
          {repositories.length === 0 ? (
            <div className="empty-state">
              <p>No repositories connected yet.</p>
              <p>Add a repository from the Dashboard first.</p>
            </div>
          ) : (
            <div className="repo-picker-grid">
              {repositories.map((repo) => (
                <button
                  key={repo.id}
                  type="button"
                  className="repo-picker-card"
                  onClick={() => navigate(`/drift?repo=${repo.id}`)}
                >
                  <span className="repo-picker-name">{repo.full_name}</span>
                  <span className="repo-picker-openapi">OpenAPI: {repo.openapi_path}</span>
                </button>
              ))}
            </div>
          )}
        </div>
      </div>
    )
  }

  // Repository selected but no PR: show open PRs from GitHub, then DB list, then number fallback
  if (!prId) {
    return (
      <div className="drift-detection">
        <h1>Drift Detection</h1>
        <p className="drift-subtitle">
          <button type="button" className="link-back" onClick={() => navigate('/drift')}>
            ← All repositories
          </button>
          {repository && (
            <>
              {' · '}
              <span className="repo-name">{repository.full_name}</span>
            </>
          )}
        </p>
        <div className="pr-select-section">
          <h2>Choose a pull request</h2>

          <div className="pr-open-section">
            <h3>Open on GitHub</h3>
            {loadingOpenPRs ? (
              <p className="pr-loading">Loading open pull requests…</p>
            ) : openPRs.length === 0 ? (
              <p className="empty-prs">No open pull requests, or set GITHUB_TOKEN in the backend .env to load them.</p>
            ) : (
              <ul className="pr-list pr-list-open">
                {openPRs.map((pr) => {
                  const isLoading = openingPrNumber === pr.number
                  const alreadyInDb = pullRequests.some((p) => p.number === pr.number)
                  return (
                    <li key={pr.number}>
                      <div className="pr-list-item pr-list-item-open">
                        <div className="pr-list-item-main">
                          <span className="pr-list-number">#{pr.number}</span>
                          <span className="pr-list-title">{pr.title}</span>
                          {pr.user_login && <span className="pr-list-meta">by {pr.user_login}</span>}
                        </div>
                        <button
                          type="button"
                          className="btn-open-pr"
                          onClick={() => handleOpenPr(pr.number)}
                          disabled={!!openingPrNumber}
                          title={alreadyInDb ? 'Open in APIdex' : 'Fetch and open in APIdex'}
                        >
                          {isLoading ? 'Opening…' : alreadyInDb ? 'Open' : 'Open'}
                        </button>
                      </div>
                    </li>
                  )
                })}
              </ul>
            )}
          </div>

          {pullRequests.length > 0 && (
            <div className="pr-db-section">
              <h3>In this workspace</h3>
              <ul className="pr-list">
                {pullRequests.map((pr) => (
                  <li key={pr.id}>
                    <button
                      type="button"
                      className="pr-list-item"
                      onClick={() => navigate(`/drift?repo=${repoId}&pr=${pr.id}`)}
                    >
                      <span className="pr-list-number">#{pr.number}</span>
                      <span className="pr-list-title">{pr.title}</span>
                      <span className="pr-list-state">{pr.state}</span>
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          )}

          <div className="pr-fallback">
            <button
              type="button"
              className="link-toggle-fallback"
              onClick={() => setShowPrNumberFallback((v) => !v)}
            >
              {showPrNumberFallback ? '− Hide' : '+'} Enter PR number
            </button>
            {showPrNumberFallback && (
              <form className="fetch-pr-form" onSubmit={handleFetchPrByNumber}>
                <div className="fetch-pr-row">
                  <input
                    id="pr-number"
                    type="number"
                    min={1}
                    placeholder="GitHub PR # (e.g. 42)"
                    value={prNumberInput}
                    onChange={(e) => { setPrNumberInput(e.target.value); setFetchError(null) }}
                    disabled={!!openingPrNumber}
                  />
                  <button type="submit" disabled={!!openingPrNumber}>
                    {openingPrNumber ? 'Opening…' : 'Open'}
                  </button>
                </div>
                <p className="fetch-pr-hint">
                  Use the number from GitHub (e.g. from github.com/{repository?.full_name ?? 'owner/repo'}/pull/42). Do not use the ID from this page&apos;s URL.
                </p>
                {fetchError && <div className="fetch-pr-error">{fetchError}</div>}
              </form>
            )}
          </div>
        </div>
      </div>
    )
  }

  // PR selected: show PR details, suggestions, editor
  return (
    <div className="drift-detection">
      <h1>Drift Detection</h1>
      <p className="drift-subtitle">
        <button type="button" className="link-back" onClick={() => navigate(`/drift?repo=${repoId}`)}>
          ← Back to PR list
        </button>
        {repository && (
          <>
            {' · '}
            <span className="repo-name">{repository.full_name}</span>
          </>
        )}
      </p>
      {pullRequest && (
        <div className="pr-header">
          <h2>PR #{pullRequest.number}: {pullRequest.title}</h2>
          <p className="pr-state">State: {pullRequest.state}</p>
          <div className="pr-analyze-row">
            <button
              type="button"
              className="btn-analyze"
              onClick={handleRunAnalysis}
              disabled={analyzing}
            >
              {analyzing ? 'Analyzing…' : 'Run analysis'}
            </button>
            {analysisError && <span className="analysis-error">{analysisError}</span>}
            {analysisMessage && !analysisError && <span className="analysis-message">{analysisMessage}</span>}
          </div>
        </div>
      )}

      <div className="drift-suggestions-bar">
        <div className="suggestions-panel-header">
          <h3>Suggestions</h3>
          <span className="suggestions-count">{(suggestions ?? []).length}</span>
        </div>
        <div className="suggestions-list suggestions-list-inline">
          {(suggestions ?? []).map((suggestion) => (
            <div
              key={suggestion.id}
              role="button"
              tabIndex={0}
              className={`suggestion-item ${selectedSuggestion?.id === suggestion.id ? 'active' : ''}`}
              onClick={() => setSelectedSuggestion(suggestion)}
              onKeyDown={(ev) => {
                if (ev.key === 'Enter' || ev.key === ' ') {
                  ev.preventDefault()
                  setSelectedSuggestion(suggestion)
                }
              }}
            >
              <div className="suggestion-item-main">
                <div className="suggestion-header">
                  <span className="suggestion-method">{suggestion.method ?? '—'}</span>
                  <span className="suggestion-path" title={suggestion.path ?? ''}>
                    {suggestion.path || '—'}
                  </span>
                </div>
                <div className="suggestion-meta">
                  <span className={`confidence-badge ${(suggestion.confidence || '').toLowerCase().replace(/\s+/g, '_')}`}>
                    {suggestion.confidence || '—'}
                  </span>
                  <span className="suggestion-type">{suggestion.type ?? '—'}</span>
                  {suggestion.created_at && (
                    <time
                      className="suggestion-created"
                      dateTime={suggestion.created_at}
                      title={new Date(suggestion.created_at).toLocaleString()}
                    >
                      {formatSuggestionDate(suggestion.created_at)}
                    </time>
                  )}
                </div>
              </div>
              <button
                type="button"
                className="suggestion-delete-btn"
                title="Delete suggestion"
                aria-label="Delete suggestion"
                onClick={(e) => handleDeleteSuggestion(e, suggestion.id)}
              >
                Delete
              </button>
            </div>
          ))}
        </div>
      </div>

      <div
        className={`drift-content ${prDiffOpen && pullRequest && repoId && prId ? 'drift-content-with-diff' : ''}`}
      >
        {pullRequest && repoId && prId && prDiffOpen && (
          <div className="diff-column">
            <div className="diff-column-header">
              <h3>PR diff</h3>
              <button
                type="button"
                className="diff-toggle-inline"
                onClick={() => setPrDiffOpen(false)}
                aria-label="Hide diff"
              >
                Hide diff
              </button>
            </div>
            {prDiffLoading && <p className="pr-diff-loading">Loading diff…</p>}
            {prDiffError && <p className="pr-diff-error">{prDiffError}</p>}
            {!prDiffLoading && !prDiffError && prDiff !== null && (
              <PrDiffView diff={prDiff} maxHeight={720} className="pr-diff-view-embed" />
            )}
          </div>
        )}

        <div className="editor-column">
          {!prDiffOpen && pullRequest && repoId && prId && (
            <div className="diff-toggle-bar">
              <button
                type="button"
                className="diff-toggle-inline"
                onClick={() => setPrDiffOpen(true)}
              >
                Show diff
              </button>
            </div>
          )}
          {selectedSuggestion ? (
            <SuggestionEditor
              suggestion={selectedSuggestion}
              onUpdate={handleSuggestionUpdate}
            />
          ) : (
            <div className="no-selection">
              {(suggestions ?? []).length === 0
                ? (analysisMessage ?? 'No suggestions yet for this PR. Click "Run analysis" to detect API drift.')
                : 'Select a suggestion to view details'}
            </div>
          )}
        </div>
      </div>

      {selectedSuggestion && (
        <div className="swagger-section">
          <SwaggerPreview
            spec={toSpecString(selectedSuggestion.edited_spec ?? selectedSuggestion.suggested_spec)}
            path={selectedSuggestion.path}
          />
        </div>
      )}

      {(suggestions ?? []).length > 0 && repoId && pullRequest && (
        <PRCreator
          repositoryId={parseInt(repoId)}
          suggestions={suggestions}
          pullRequest={pullRequest}
        />
      )}
    </div>
  )
}

export default DriftDetection
