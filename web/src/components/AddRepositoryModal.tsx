import { useState } from 'react'
import './AddRepositoryModal.css'

interface AddRepositoryModalProps {
  isOpen: boolean
  onClose: () => void
  onSuccess: () => void
}

interface ParsedRepo {
  owner: string
  name: string
}

function AddRepositoryModal({ isOpen, onClose, onSuccess }: AddRepositoryModalProps) {
  const [repoUrl, setRepoUrl] = useState('')
  const [owner, setOwner] = useState('')
  const [name, setName] = useState('')
  const [openapiPath, setOpenapiPath] = useState('openapi.yaml')
  const [installationId, setInstallationId] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [urlError, setUrlError] = useState<string | null>(null)

  const parseGitHubUrl = (url: string): ParsedRepo | null => {
    if (!url || !url.trim()) return null

    const trimmedUrl = url.trim()

    // Handle various GitHub URL formats:
    // https://github.com/owner/repo
    // https://github.com/owner/repo.git
    // git@github.com:owner/repo.git
    // github.com/owner/repo
    // owner/repo

    let match: RegExpMatchArray | null = null

    // Try https://github.com/owner/repo or http://github.com/owner/repo
    match = trimmedUrl.match(/^https?:\/\/github\.com\/([^\/]+)\/([^\/\s]+?)(?:\.git)?(?:\/|$)/i)
    if (match) {
      return { owner: match[1], name: match[2].replace(/\.git$/, '') }
    }

    // Try git@github.com:owner/repo.git
    match = trimmedUrl.match(/^git@github\.com:([^\/]+)\/([^\/\s]+?)(?:\.git)?(?:\/|$)/i)
    if (match) {
      return { owner: match[1], name: match[2].replace(/\.git$/, '') }
    }

    // Try github.com/owner/repo (without protocol)
    match = trimmedUrl.match(/^github\.com\/([^\/]+)\/([^\/\s]+?)(?:\.git)?(?:\/|$)/i)
    if (match) {
      return { owner: match[1], name: match[2].replace(/\.git$/, '') }
    }

    // Try owner/repo format
    match = trimmedUrl.match(/^([^\/\s]+)\/([^\/\s]+?)(?:\.git)?(?:\/|$)/)
    if (match && !trimmedUrl.includes('://') && !trimmedUrl.includes('@')) {
      return { owner: match[1], name: match[2].replace(/\.git$/, '') }
    }

    return null
  }

  const handleUrlChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const url = e.target.value
    setRepoUrl(url)
    setUrlError(null)

    // Auto-parse on change (with debounce-like behavior)
    const parsed = parseGitHubUrl(url)
    if (parsed) {
      setOwner(parsed.owner)
      setName(parsed.name)
    }
  }

  const handleUrlBlur = () => {
    if (repoUrl.trim()) {
      const parsed = parseGitHubUrl(repoUrl)
      if (parsed) {
        setOwner(parsed.owner)
        setName(parsed.name)
        setUrlError(null)
      } else {
        setUrlError('Invalid GitHub repository URL. Please enter a valid URL or owner/repo format.')
      }
    }
  }

  const handleParseClick = () => {
    if (!repoUrl.trim()) {
      setUrlError('Please enter a GitHub repository URL')
      return
    }

    const parsed = parseGitHubUrl(repoUrl)
    if (parsed) {
      setOwner(parsed.owner)
      setName(parsed.name)
      setUrlError(null)
    } else {
      setUrlError('Invalid GitHub repository URL. Supported formats:\n• https://github.com/owner/repo\n• owner/repo')
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError(null)
    setLoading(true)

    try {
      const { apiService } = await import('../services/api')
      await apiService.createRepository({
        owner: owner.trim(),
        name: name.trim(),
        openapi_path: openapiPath.trim() || undefined,
        installation_id: installationId ? parseInt(installationId, 10) : undefined,
      })

      // Reset form
      setRepoUrl('')
      setOwner('')
      setName('')
      setOpenapiPath('openapi.yaml')
      setInstallationId('')
      setUrlError(null)
      onSuccess()
      onClose()
    } catch (err: any) {
      let errorMessage = 'Failed to add repository'
      
      if (err.response) {
        // Server responded with error status
        if (err.response.status === 404) {
          errorMessage = 'API endpoint not found. Please ensure the backend server is running on port 8080.'
        } else if (err.response.status === 401) {
          errorMessage = 'Authentication required. Please check your authentication token.'
        } else if (err.response.status === 409) {
          errorMessage = err.response.data?.error || 'Repository already exists'
        } else {
          errorMessage = err.response.data?.error || `Server error (${err.response.status})`
        }
      } else if (err.request) {
        // Request was made but no response received
        errorMessage = 'Unable to connect to server. Please ensure the backend is running on port 8080.'
      } else {
        errorMessage = err.message || 'An unexpected error occurred'
      }
      
      setError(errorMessage)
      console.error('Repository creation error:', err)
    } finally {
      setLoading(false)
    }
  }

  const handleClose = () => {
    if (!loading) {
      setError(null)
      setUrlError(null)
      setRepoUrl('')
      setOwner('')
      setName('')
      setOpenapiPath('openapi.yaml')
      setInstallationId('')
      onClose()
    }
  }

  if (!isOpen) return null

  return (
    <div className="modal-overlay" onClick={handleClose}>
      <div className="modal-content" onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <h2>Add Repository</h2>
          <button className="modal-close" onClick={handleClose} disabled={loading}>
            ×
          </button>
        </div>
        <form onSubmit={handleSubmit} className="modal-form">
          <div className="form-group">
            <label htmlFor="repo-url">
              GitHub Repository URL (Optional)
            </label>
            <div className="url-input-group">
              <input
                type="text"
                id="repo-url"
                value={repoUrl}
                onChange={handleUrlChange}
                onBlur={handleUrlBlur}
                placeholder="https://github.com/owner/repo or owner/repo"
                disabled={loading}
                className={urlError ? 'input-error' : ''}
              />
              <button
                type="button"
                onClick={handleParseClick}
                disabled={loading || !repoUrl.trim()}
                className="parse-btn"
              >
                Parse
              </button>
            </div>
            {urlError && <div className="url-error-message">{urlError}</div>}
            <small>Paste a GitHub repository URL to auto-fill owner and name</small>
          </div>

          <div className="form-divider">
            <span>OR</span>
          </div>

          <div className="form-group">
            <label htmlFor="owner">
              Owner <span className="required">*</span>
            </label>
            <input
              type="text"
              id="owner"
              value={owner}
              onChange={(e) => setOwner(e.target.value)}
              placeholder="octocat"
              required
              disabled={loading}
            />
            <small>GitHub username or organization name</small>
          </div>

          <div className="form-group">
            <label htmlFor="name">
              Repository Name <span className="required">*</span>
            </label>
            <input
              type="text"
              id="name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Hello-World"
              required
              disabled={loading}
            />
          </div>

          <div className="form-group">
            <label htmlFor="openapi-path">OpenAPI Spec Path</label>
            <input
              type="text"
              id="openapi-path"
              value={openapiPath}
              onChange={(e) => setOpenapiPath(e.target.value)}
              placeholder="openapi.yaml"
              disabled={loading}
            />
            <small>Path to your OpenAPI specification file (default: openapi.yaml)</small>
          </div>

          <div className="form-group">
            <label htmlFor="installation-id">Installation ID (Optional)</label>
            <input
              type="number"
              id="installation-id"
              value={installationId}
              onChange={(e) => setInstallationId(e.target.value)}
              placeholder="12345"
              disabled={loading}
            />
            <small>GitHub App installation ID if using GitHub Apps</small>
          </div>

          {error && <div className="error-message">{error}</div>}

          <div className="modal-actions">
            <button type="button" onClick={handleClose} disabled={loading} className="btn-cancel">
              Cancel
            </button>
            <button type="submit" disabled={loading} className="btn-submit">
              {loading ? 'Adding...' : 'Add Repository'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}

export default AddRepositoryModal
