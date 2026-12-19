import { useEffect, useState } from 'react'
import {
  createConversation,
  describeError,
  listConversations,
  type Conversation,
  type UserFacingError,
} from '../api/client'
import { ErrorNotice } from '../components/ErrorNotice'
import { PageHeader } from '../components/PageHeader'
import { conversationTitle, formatDateTime } from '../lib/format'

type Props = {
  onOpenConversation: (conversationId: string) => void
  onOpenConnection: () => void
}

export function AssistantPage({ onOpenConversation, onOpenConnection }: Props) {
  const [conversations, setConversations] = useState<Conversation[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<UserFacingError | null>(null)
  const [creating, setCreating] = useState(false)

  useEffect(() => {
    let active = true
    listConversations()
      .then((result) => {
        if (!active) return
        const sorted = [...result.conversations].sort((a, b) =>
          b.updatedAt.localeCompare(a.updatedAt),
        )
        setConversations(sorted)
      })
      .catch((err: unknown) => {
        if (active) setError(describeError(err, 'assistant'))
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [])

  const handleNew = async () => {
    if (creating) return
    setCreating(true)
    setError(null)
    try {
      const conversation = await createConversation()
      onOpenConversation(conversation.id)
    } catch (err) {
      setError(describeError(err, 'assistant'))
    } finally {
      setCreating(false)
    }
  }

  return (
    <section className="page">
      <PageHeader
        title="助理"
        right={
          <button
            type="button"
            className="primaryButton"
            onClick={() => void handleNew()}
            disabled={creating}
          >
            {creating ? '新建中……' : '+ 新建'}
          </button>
        }
      />
      {error ? <ErrorNotice error={error} onOpenConnection={onOpenConnection} /> : null}
      {loading ? <p className="muted">加载中……</p> : null}
      {!loading && !error && conversations.length === 0 ? (
        <div className="emptyState">
          <p>还没有对话，点右上角「新建」开始</p>
        </div>
      ) : null}
      {!loading && conversations.length > 0 ? (
        <ul className="list">
          {conversations.map((conversation) => (
            <li key={conversation.id}>
              <button
                type="button"
                className="listRow"
                onClick={() => onOpenConversation(conversation.id)}
              >
                <span className="rowTitle">{conversationTitle(conversation.title)}</span>
                <span className="rowMeta">{formatDateTime(conversation.updatedAt)}</span>
              </button>
            </li>
          ))}
        </ul>
      ) : null}
    </section>
  )
}
