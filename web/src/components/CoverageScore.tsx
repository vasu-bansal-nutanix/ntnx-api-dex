import { CoverageScore as CoverageScoreType } from '../services/api'
import './CoverageScore.css'

interface CoverageScoreProps {
  score: CoverageScoreType
}

function CoverageScore({ score }: CoverageScoreProps) {
  const getScoreColor = (score: number) => {
    if (score >= 80) return '#2ecc71'
    if (score >= 60) return '#f39c12'
    return '#e74c3c'
  }

  const scoreColor = getScoreColor(score.score)

  return (
    <div className="coverage-score">
      <div className="score-circle" style={{ borderColor: scoreColor }}>
        <div className="score-value" style={{ color: scoreColor }}>
          {score.score.toFixed(0)}%
        </div>
      </div>
      <div className="score-details">
        <div className="detail-item">
          <span className="detail-label">Endpoints:</span>
          <span className="detail-value">
            {score.endpoints_documented}/{score.endpoints_total}
          </span>
        </div>
        <div className="detail-item">
          <span className="detail-label">Parameters:</span>
          <span className="detail-value">
            {score.parameters_documented}/{score.parameters_total}
          </span>
        </div>
      </div>
    </div>
  )
}

export default CoverageScore
