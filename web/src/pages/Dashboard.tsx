import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { apiService, Repository, CoverageScore } from '../services/api'
import CoverageScoreComponent from '../components/CoverageScore'
import AddRepositoryModal from '../components/AddRepositoryModal'
import './Dashboard.css'

function Dashboard() {
  const [repositories, setRepositories] = useState<Repository[]>([])
  const [loading, setLoading] = useState(true)
  const [coverageScores, setCoverageScores] = useState<Map<number, CoverageScore>>(new Map())
  const [isModalOpen, setIsModalOpen] = useState(false)

  useEffect(() => {
    loadData()
  }, [])

  const loadData = async () => {
    try {
      const repos = await apiService.getRepositories()
      setRepositories(repos)

      // Load coverage scores for each repository
      const scores = new Map<number, CoverageScore>()
      for (const repo of repos) {
        try {
          const score = await apiService.getCoverageScore(repo.id)
          if (score != null) scores.set(repo.id, score)
        } catch (err) {
          console.error(`Failed to load coverage for repo ${repo.id}:`, err)
        }
      }
      setCoverageScores(scores)
    } catch (err) {
      console.error('Failed to load repositories:', err)
    } finally {
      setLoading(false)
    }
  }

  const handleRepositoryAdded = () => {
    loadData()
  }

  if (loading) {
    return <div className="dashboard-loading">Loading...</div>
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>Dashboard</h1>
        <button className="add-repo-btn" onClick={() => setIsModalOpen(true)}>
          + Add Repository
        </button>
      </div>
      <div className="repositories-grid">
        {repositories.length === 0 ? (
          <div className="empty-state">
            <p>No repositories connected yet.</p>
            <p>Connect a repository to get started with API drift detection.</p>
            <button className="add-repo-btn" onClick={() => setIsModalOpen(true)}>
              + Add Repository
            </button>
          </div>
        ) : (
          repositories.map((repo) => (
            <div key={repo.id} className="repository-card">
              <h2>{repo.full_name}</h2>
              <p className="repo-path">OpenAPI: {repo.openapi_path}</p>
              {coverageScores.has(repo.id) ? (
                <CoverageScoreComponent score={coverageScores.get(repo.id)!} />
              ) : (
                <div className="coverage-placeholder">No coverage yet</div>
              )}
              <Link to={`/drift?repo=${repo.id}`} className="view-details-btn">
                View Details
              </Link>
            </div>
          ))
        )}
      </div>
      <AddRepositoryModal
        isOpen={isModalOpen}
        onClose={() => setIsModalOpen(false)}
        onSuccess={handleRepositoryAdded}
      />
    </div>
  )
}

export default Dashboard
