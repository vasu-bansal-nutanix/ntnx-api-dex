import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
})

// Add auth token to requests
api.interceptors.request.use((config) => {
  let token = localStorage.getItem('auth_token')
  
  // For development: if no token exists, use a placeholder token
  // In production, this should be handled by proper OAuth flow
  if (!token) {
    token = 'dev-token' // Placeholder for development
    localStorage.setItem('auth_token', token)
  }
  
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// Add response interceptor for better error handling
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response) {
      // Server responded with error status
      console.error('API Error:', error.response.status, error.response.data)
    } else if (error.request) {
      // Request was made but no response received
      console.error('Network Error:', error.request)
    } else {
      // Something else happened
      console.error('Error:', error.message)
    }
    return Promise.reject(error)
  }
)

export interface Repository {
  id: number
  owner: string
  name: string
  full_name: string
  openapi_path: string
  created_at: string
}

export interface PullRequest {
  id: number
  repository_id: number
  number: number
  title: string
  state: string
  head_sha: string
  base_sha: string
  head_ref: string
  base_ref: string
  analyzed_at: string | null
  created_at: string
}

export interface OpenPRSummary {
  number: number
  title: string
  state: string
  html_url: string
  head_ref: string
  user_login: string
}

export interface Suggestion {
  id: number
  pull_request_id: number
  type: string
  path: string | null
  method: string | null
  confidence: string
  original_spec: string
  suggested_spec: string
  edited_spec: string | null
  status: string
  created_at: string
  updated_at: string
}

/** Normalize spec field to a string for editor/preview. Handles string, null, and legacy API shapes. */
export function toSpecString(value: unknown): string {
  if (typeof value === 'string') return value
  if (value == null) return '{}'
  if (typeof value === 'object' && value !== null && 'String' in value && typeof (value as { String: unknown }).String === 'string')
    return (value as { String: string }).String
  return typeof value === 'object' && value !== null ? JSON.stringify(value) : '{}'
}

export interface CoverageScore {
  id: number
  repository_id: number
  pull_request_id: number | null
  score: number
  endpoints_total: number
  endpoints_documented: number
  parameters_total: number
  parameters_documented: number
  created_at: string
}

export interface OpenAPISpec {
  id: number
  repository_id: number
  version: string
  content: string
  commit_sha: string | null
  created_at: string
}

export const apiService = {
  getRepositories: async (): Promise<Repository[]> => {
    const response = await api.get('/repositories')
    return response.data
  },

  getRepository: async (id: number): Promise<Repository> => {
    const response = await api.get(`/repositories/${id}`)
    return response.data
  },

  createRepository: async (data: {
    owner: string
    name: string
    openapi_path?: string
    installation_id?: number
  }): Promise<Repository> => {
    const response = await api.post('/repositories', data)
    return response.data
  },

  getPullRequests: async (repoId: number): Promise<PullRequest[]> => {
    const response = await api.get(`/repositories/${repoId}/pull-requests`)
    return response.data ?? []
  },

  getOpenPullRequests: async (repoId: number): Promise<OpenPRSummary[]> => {
    const response = await api.get(`/repositories/${repoId}/pull-requests/open`)
    return Array.isArray(response.data) ? response.data : []
  },

  fetchPullRequestFromGitHub: async (repoId: number, prNumber: number): Promise<PullRequest> => {
    const response = await api.post(`/repositories/${repoId}/pull-requests/fetch`, { pr_number: prNumber })
    return response.data
  },

  analyzePullRequest: async (repoId: number, prId: number): Promise<{
    message: string
    suggestions_count: number
    suggestions?: Suggestion[]
  }> => {
    const response = await api.post(`/repositories/${repoId}/pull-requests/${prId}/analyze`)
    return response.data
  },

  getPRDiff: async (repoId: number, prId: number): Promise<{ diff: string }> => {
    const response = await api.get(`/repositories/${repoId}/pull-requests/${prId}/diff`)
    return response.data
  },

  getPullRequest: async (id: number): Promise<PullRequest> => {
    const response = await api.get(`/pull-requests/${id}`)
    return response.data
  },

  getSuggestions: async (prId: number): Promise<Suggestion[]> => {
    const response = await api.get(`/pull-requests/${prId}/suggestions`)
    return response.data
  },

  updateSuggestion: async (id: number, data: { edited_spec: string; status: string }): Promise<Suggestion> => {
    const response = await api.patch(`/suggestions/${id}`, data)
    return response.data
  },

  deleteSuggestion: async (id: number): Promise<void> => {
    await api.delete(`/suggestions/${id}`)
  },

  getCoverageScore: async (repoId: number): Promise<CoverageScore | null> => {
    const response = await api.get<CoverageScore | null>(`/repositories/${repoId}/coverage`)
    return response.data
  },

  getOpenAPISpec: async (repoId: number): Promise<OpenAPISpec> => {
    const response = await api.get(`/repositories/${repoId}/openapi`)
    return response.data
  },
}
