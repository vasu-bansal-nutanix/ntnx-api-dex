import { Routes, Route, Link } from 'react-router-dom'
import Dashboard from './pages/Dashboard'
import DriftDetection from './pages/DriftDetection'
import Settings from './pages/Settings'
import './App.css'

function App() {
  return (
    <div className="app">
      <nav className="navbar">
        <div className="nav-container">
          <Link to="/" className="nav-logo">
            APIdex
          </Link>
          <div className="nav-links">
            <Link to="/" className="nav-link">Dashboard</Link>
            <Link to="/drift" className="nav-link">Drift Detection</Link>
            <Link to="/settings" className="nav-link">Settings</Link>
          </div>
        </div>
      </nav>
      <main className="main-content">
        <Routes>
          <Route path="/" element={<Dashboard />} />
          <Route path="/drift" element={<DriftDetection />} />
          <Route path="/settings" element={<Settings />} />
        </Routes>
      </main>
    </div>
  )
}

export default App
