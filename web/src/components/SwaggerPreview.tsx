import { useEffect, useRef } from 'react'
import SwaggerUI from 'swagger-ui-react'
import 'swagger-ui-react/swagger-ui.css'
import './SwaggerPreview.css'

interface SwaggerPreviewProps {
  spec: string
  /** When spec is a path item (no top-level paths), use this as the path key for the preview. */
  path?: string | null
}

function SwaggerPreview({ spec, path }: SwaggerPreviewProps) {
  const containerRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    // SwaggerUI will render into the container
  }, [spec])

  let parsedSpec: unknown
  try {
    parsedSpec = JSON.parse(spec)
  } catch (err) {
    return (
      <div className="swagger-preview">
        <div className="error-message">
          Invalid JSON in spec. Please fix the syntax errors.
        </div>
      </div>
    )
  }

  const pathKey = (path && String(path).trim()) ? String(path) : '/'

  // Normalize to OpenAPI paths: full doc, paths-shaped { "/p": {...} }, or single path item { "get": {...} }
  let paths: Record<string, unknown>
  if (
    typeof parsedSpec === 'object' &&
    parsedSpec !== null &&
    'paths' in parsedSpec &&
    typeof (parsedSpec as { paths: unknown }).paths === 'object' &&
    (parsedSpec as { paths: unknown }).paths !== null
  ) {
    paths = (parsedSpec as { paths: Record<string, unknown> }).paths
  } else if (
    typeof parsedSpec === 'object' &&
    parsedSpec !== null &&
    !('openapi' in parsedSpec) &&
    Object.keys(parsedSpec as Record<string, unknown>).every((k) => typeof k === 'string' && k.startsWith('/'))
  ) {
    paths = parsedSpec as Record<string, unknown>
  } else {
    paths = { [pathKey]: parsedSpec }
  }

  const fullSpec = {
    openapi: '3.0.0',
    info: {
      title: 'API Preview',
      version: '1.0.0',
    },
    paths,
  }

  return (
    <div className="swagger-preview" ref={containerRef}>
      <h3>Swagger Preview</h3>
      <div className="swagger-container">
        <SwaggerUI spec={fullSpec} />
      </div>
    </div>
  )
}

export default SwaggerPreview
