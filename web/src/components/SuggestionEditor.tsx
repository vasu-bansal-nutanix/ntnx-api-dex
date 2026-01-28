import { useState, useEffect, useRef } from 'react'
import { Suggestion, toSpecString } from '../services/api'
import './SuggestionEditor.css'

interface SuggestionEditorProps {
  suggestion: Suggestion
  onUpdate: (suggestion: Suggestion) => void
}

function SuggestionEditor({ suggestion, onUpdate }: SuggestionEditorProps) {
  const [editedSpec, setEditedSpec] = useState(() =>
    toSpecString(suggestion.edited_spec ?? suggestion.suggested_spec)
  )
  const [status, setStatus] = useState(suggestion.status)
  const [isValid, setIsValid] = useState(true)
  const gutterRef = useRef<HTMLDivElement>(null)
  const textareaRef = useRef<HTMLTextAreaElement>(null)

  useEffect(() => {
    setEditedSpec(toSpecString(suggestion.edited_spec ?? suggestion.suggested_spec))
    setStatus(suggestion.status)
  }, [suggestion])

  const handleSave = () => {
    try {
      // Validate JSON
      JSON.parse(editedSpec)
      setIsValid(true)
      
      onUpdate({
        ...suggestion,
        edited_spec: editedSpec,
        status: status,
      })
    } catch (err) {
      setIsValid(false)
    }
  }

  const handleFormat = () => {
    try {
      const parsed = JSON.parse(editedSpec)
      setEditedSpec(JSON.stringify(parsed, null, 2))
      setIsValid(true)
    } catch (err) {
      setIsValid(false)
    }
  }

  const lineCount = Math.max(
    1,
    (editedSpec.replace(/\r\n?/g, '\n').split('\n').length)
  )
  const editorLineHeightPx = 20
  const editorPaddingVPx = 12
  const textareaHeightPx = lineCount * editorLineHeightPx + 2 * editorPaddingVPx

  return (
    <div className="suggestion-editor">
      <div className="editor-header">
        <h3>Edit Suggestion</h3>
        <div className="editor-actions">
          <button onClick={handleFormat} className="format-btn">
            Format JSON
          </button>
          <select
            value={status}
            onChange={(e) => setStatus(e.target.value)}
            className="status-select"
          >
            <option value="pending">Pending</option>
            <option value="approved">Approved</option>
            <option value="rejected">Rejected</option>
          </select>
          <button onClick={handleSave} className="save-btn" disabled={!isValid}>
            Save
          </button>
        </div>
      </div>
      {!isValid && (
        <div className="error-message">Invalid JSON. Please fix the syntax errors.</div>
      )}
      <div className="json-editor-wrap">
        <div
          ref={gutterRef}
          className="json-editor-gutter"
          style={{ height: `${textareaHeightPx}px` }}
          aria-hidden
        >
          {Array.from({ length: lineCount }, (_, i) => (
            <div key={i} className="json-editor-gutter-line">
              {i + 1}
            </div>
          ))}
        </div>
        <textarea
          ref={textareaRef}
          className={`editor-textarea ${!isValid ? 'error' : ''}`}
          value={editedSpec}
          onChange={(e) => setEditedSpec(e.target.value)}
          spellCheck={false}
          style={{ height: `${textareaHeightPx}px` }}
        />
      </div>
      <div className="editor-footer">
        <div className="suggestion-info">
          <span className="info-label">Type:</span> {suggestion.type}
          <span className="info-label">Confidence:</span> {suggestion.confidence}
          {suggestion.created_at && (
            <>
              <span className="info-label">Suggested:</span>{' '}
              <time dateTime={suggestion.created_at} title={new Date(suggestion.created_at).toLocaleString()}>
                {new Date(suggestion.created_at).toLocaleString(undefined, {
                  month: 'short',
                  day: 'numeric',
                  year: 'numeric',
                  hour: 'numeric',
                  minute: '2-digit',
                })}
              </time>
            </>
          )}
          {suggestion.updated_at && suggestion.updated_at !== suggestion.created_at && (
            <>
              <span className="info-label">Updated:</span>{' '}
              <time dateTime={suggestion.updated_at} title={new Date(suggestion.updated_at).toLocaleString()}>
                {new Date(suggestion.updated_at).toLocaleString(undefined, {
                  month: 'short',
                  day: 'numeric',
                  year: 'numeric',
                  hour: 'numeric',
                  minute: '2-digit',
                })}
              </time>
            </>
          )}
        </div>
      </div>
    </div>
  )
}

export default SuggestionEditor
