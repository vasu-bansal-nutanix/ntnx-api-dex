import React from 'react'
import './PrDiffView.css'

type LineType = 'file-header' | 'hunk' | 'add' | 'del' | 'context'

interface DiffLine {
  type: LineType
  text: string
}

interface FileSection {
  path: string
  lines: DiffLine[]
}

function parseDiff(diff: string): FileSection[] {
  if (!diff || !diff.trim()) return []
  const sections: FileSection[] = []
  const lines = diff.split('\n')
  let current: FileSection | null = null

  function pushCurrent(): void {
    if (current && current.lines.length > 0) {
      sections.push(current)
      current = null
    }
  }

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    if (line.startsWith('diff --git ')) {
      pushCurrent()
      const match = /^diff --git\s+a\/\S+\s+b\/(.+)$/.exec(line)
      const path = match ? match[1].trim() : line.replace(/^diff --git\s+a\/\S+\s+b\//, '').trim()
      current = { path: path || 'unknown', lines: [{ type: 'file-header', text: line }] }
    } else if (current) {
      if (line.startsWith('--- ') || line.startsWith('+++ ')) {
        current.lines.push({ type: 'file-header', text: line })
      } else if (line.startsWith('@@')) {
        current.lines.push({ type: 'hunk', text: line })
      } else if (line.startsWith('+') && !line.startsWith('+++')) {
        current.lines.push({ type: 'add', text: line })
      } else if (line.startsWith('-') && !line.startsWith('---')) {
        current.lines.push({ type: 'del', text: line })
      } else {
        current.lines.push({ type: 'context', text: line })
      }
    }
  }
  pushCurrent()
  return sections
}

interface PrDiffViewProps {
  diff: string
  maxHeight?: number
  className?: string
}

export default function PrDiffView({ diff, maxHeight = 500, className = '' }: PrDiffViewProps) {
  const sections = React.useMemo(() => parseDiff(diff), [diff])
  const [collapsed, setCollapsed] = React.useState<Set<string>>(new Set())
  const toggle = (path: string) => {
    setCollapsed((prev) => {
      const next = new Set(prev)
      if (next.has(path)) next.delete(path)
      else next.add(path)
      return next
    })
  }
  if (sections.length === 0) {
    return <pre className={`pr-diff-view empty ${className}`.trim()}>{diff || '(empty diff)'}</pre>
  }
  return (
    <div className={`pr-diff-view ${className}`.trim()} style={{ maxHeight: `${maxHeight}px` }}>
      {sections.map((section, idx) => {
        const isCollapsed = collapsed.has(section.path)
        return (
          <div key={`${section.path}-${idx}`} className="pr-diff-file">
            <button
              type="button"
              className="pr-diff-file-header"
              onClick={() => toggle(section.path)}
              aria-expanded={!isCollapsed}
            >
              <span className="pr-diff-file-toggle" aria-hidden>{isCollapsed ? '▶' : '▼'}</span>
              <span className="pr-diff-file-path">{section.path}</span>
            </button>
            {!isCollapsed && (
            <div className="pr-diff-file-body">
            {section.lines.map((ln, i) => {
              const prefix = ln.type === 'add' ? '+' : ln.type === 'del' ? '-' : ' '
              const content = (ln.type === 'add' || ln.type === 'del') && ln.text.length > 0 ? ln.text.slice(1) : ln.text
              return (
                <div key={i} className={`pr-diff-line pr-diff-line-${ln.type}`} data-type={ln.type}>
                  <span className="pr-diff-line-prefix">{prefix}</span>
                  <span className="pr-diff-line-content">{content || ' '}</span>
                </div>
              )
            })}
          </div>
            )}
          </div>
        )
      })}
    </div>
  )
}
