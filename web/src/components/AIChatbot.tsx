import { useState } from 'react'
import './AIChatbot.css'

interface AIChatbotProps {
  context?: string
}

function AIChatbot({ context: _context }: AIChatbotProps) {
  const [messages, setMessages] = useState<Array<{ role: 'user' | 'assistant'; content: string }>>([])
  const [input, setInput] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSend = async () => {
    if (!input.trim()) return

    const userMessage = { role: 'user' as const, content: input }
    setMessages((prev) => [...prev, userMessage])
    setInput('')
    setLoading(true)

    // TODO: Implement API call to backend chatbot endpoint
    setTimeout(() => {
      const assistantMessage = {
        role: 'assistant' as const,
        content: 'This is a placeholder response. The AI chatbot functionality will be implemented with backend integration.',
      }
      setMessages((prev) => [...prev, assistantMessage])
      setLoading(false)
    }, 1000)
  }

  return (
    <div className="ai-chatbot">
      <div className="chatbot-header">
        <h3>AI Enhancement Chatbot</h3>
        <p className="chatbot-subtitle">Ask questions or request improvements to your API documentation</p>
      </div>
      <div className="chatbot-messages">
        {messages.length === 0 ? (
          <div className="empty-chat">
            <p>Start a conversation to get AI-powered suggestions for your API documentation.</p>
          </div>
        ) : (
          messages.map((msg, idx) => (
            <div key={idx} className={`message ${msg.role}`}>
              <div className="message-content">{msg.content}</div>
            </div>
          ))
        )}
        {loading && (
          <div className="message assistant">
            <div className="message-content">Thinking...</div>
          </div>
        )}
      </div>
      <div className="chatbot-input">
        <input
          type="text"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyPress={(e) => e.key === 'Enter' && handleSend()}
          placeholder="Ask a question or request an enhancement..."
          disabled={loading}
        />
        <button onClick={handleSend} disabled={loading || !input.trim()}>
          Send
        </button>
      </div>
    </div>
  )
}

export default AIChatbot
