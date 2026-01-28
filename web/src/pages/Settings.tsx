import { useState } from 'react'
import './Settings.css'

function Settings() {
  const [apiKey, setApiKey] = useState('')
  const [provider, setProvider] = useState('openai')

  const handleSave = () => {
    // TODO: Implement settings save
    alert('Settings saved!')
  }

  return (
    <div className="settings">
      <h1>Settings</h1>
      <div className="settings-form">
        <div className="form-group">
          <label htmlFor="provider">AI Provider</label>
          <select
            id="provider"
            value={provider}
            onChange={(e) => setProvider(e.target.value)}
          >
            <option value="openai">OpenAI</option>
            <option value="anthropic">Anthropic</option>
            <option value="openai-compatible">OpenAI Compatible</option>
          </select>
        </div>

        <div className="form-group">
          <label htmlFor="apiKey">API Key</label>
          <input
            type="password"
            id="apiKey"
            value={apiKey}
            onChange={(e) => setApiKey(e.target.value)}
            placeholder="Enter your API key"
          />
        </div>

        <button onClick={handleSave} className="save-btn">
          Save Settings
        </button>
      </div>
    </div>
  )
}

export default Settings
