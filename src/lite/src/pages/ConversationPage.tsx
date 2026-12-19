import { useCallback, useEffect, useState } from 'react'
import {
  deleteConversation,
  describeError,
  getConversation,
  getWorkspace,
  getWorkspaceChanges,
  listMessages,
  listWorkspaces,
  sendMessage,
  type ChatMessage,
  type Conversation,
  type UserFacingError,
  type Workspace,
  type WorkspaceChange,
} from '../api/client'
import { ErrorNotice } from '../components/ErrorNotice'
import { PageHeader } from '../components/PageHeader'
import { conversationTitle, formatDateTime } from '../lib/format'

type Props = {
  conversationId: string
  initialWorkspace?: string
  onBack: () => void
  onDeleted: () => void
  onOpenOutcome: (conversationId: string, workspace: string) => void
  onOpenConnection: () => void
}

type WorkspaceContext = {
  name: string
  title?: string
}

type PendingOutcome = {
  workspace: string
  changes: WorkspaceChange[]
}

export function ConversationPage({
  conversationId,
  initialWorkspace,
  onBack,
  onDeleted,
  onOpenOutcome,
  onOpenConnection,
}: Props) {
  const [conversation, setConversation] = useState<Conversation | null>(null)
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<UserFacingError | null>(null)
  const [actionError, setActionError] = useState<UserFacingError | null>(null)

  const [input, setInput] = useState('')
  const [sending, setSending] = useState(false)
  const [streamingText, setStreamingText] = useState('')
  const [justCompleted, setJustCompleted] = useState(false)

  const [workspaceContext, setWorkspaceContext] = useState<WorkspaceContext | null>(() =>
    initialWorkspace ? { name: initialWorkspace } : null,
  )
  const [workspaceTitles, setWorkspaceTitles] = useState<Record<string, string>>({})
  const [pickerOpen, setPickerOpen] = useState(false)
  const [workspaces, setWorkspaces] = useState<Workspace[]>([])
  const [workspacesLoading, setWorkspacesLoading] = useState(false)
  const [workspacesError, setWorkspacesError] = useState<UserFacingError | null>(null)

  const [pendingOutcome, setPendingOutcome] = useState<PendingOutcome | null>(null)

  const [menuOpen, setMenuOpen] = useState(false)
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [deleting, setDeleting] = useState(false)

  const checkOutcome = useCallback(
    async (workspace: string) => {
      try {
        const result = await getWorkspaceChanges(conversationId, workspace)
        if (result.changes.length > 0) {
          setPendingOutcome({ workspace, changes: result.changes })
        } else {
          setPendingOutcome((prev) => (prev && prev.workspace === workspace ? null : prev))
        }
      } catch {
        // 成果入口是补充信息，失败不阻塞对话
      }
    },
    [conversationId],
  )

  useEffect(() => {
    let active = true

    Promise.all([getConversation(conversationId), listMessages(conversationId)])
      .then(([conversationResult, messageResult]) => {
        if (!active) return
        setConversation(conversationResult)
        setMessages(messageResult.messages)
        setLoading(false)
        const lastWorkspace = [...messageResult.messages]
          .reverse()
          .find((message) => message.role === 'user' && message.workspace)?.workspace
        if (lastWorkspace) void checkOutcome(lastWorkspace)
      })
      .catch((err: unknown) => {
        if (!active) return
        setLoadError(describeError(err, 'conversation'))
        setLoading(false)
      })

    return () => {
      active = false
    }
  }, [conversationId, checkOutcome])

  useEffect(() => {
    let active = true
    listWorkspaces()
      .then((result) => {
        if (!active) return
        const map: Record<string, string> = {}
        for (const workspace of result.workspaces) {
          map[workspace.name] = workspace.title || workspace.name
        }
        setWorkspaceTitles(map)
      })
      .catch(() => {
        // 工作区标题只用于显示，失败不影响对话
      })
    return () => {
      active = false
    }
  }, [])

  useEffect(() => {
    if (!initialWorkspace) return
    let active = true
    getWorkspace(initialWorkspace)
      .then((workspace) => {
        if (!active) return
        setWorkspaceContext((prev) =>
          prev && prev.name === workspace.name
            ? { name: workspace.name, title: workspace.title || workspace.name }
            : prev,
        )
      })
      .catch(() => {
        // 标题取不到时用名称显示
      })
    return () => {
      active = false
    }
  }, [initialWorkspace])

  const workspaceLabel = (name: string) => workspaceTitles[name] ?? name

  const openPicker = async () => {
    setPickerOpen(true)
    setWorkspacesError(null)
    setWorkspacesLoading(true)
    try {
      const result = await listWorkspaces()
      setWorkspaces(result.workspaces)
    } catch (err) {
      setWorkspacesError(describeError(err, 'assistant'))
    } finally {
      setWorkspacesLoading(false)
    }
  }

  const handleSend = async () => {
    const text = input.trim()
    if (!text || sending) return
    const context = workspaceContext
    const workspace = context?.name
    const localUserId = `local-user-${Date.now()}`
    const localAssistantId = `local-assistant-${Date.now() + 1}`

    setInput('')
    setWorkspaceContext(null)
    setSending(true)
    setStreamingText('')
    setJustCompleted(false)
    setActionError(null)
    setPickerOpen(false)

    setMessages((prev) => [
      ...prev,
      {
        id: localUserId,
        role: 'user',
        content: text,
        workspace,
        createdAt: new Date().toISOString(),
      },
    ])

    let reply = ''
    try {
      const full = await sendMessage(conversationId, text, workspace, {
        onToken: (chunk) => {
          reply += chunk
          setStreamingText(reply)
        },
        onActivity: () => {
          setSending(true)
        },
      })
      if (!reply && full) reply = full
      if (reply) {
        setMessages((prev) => [
          ...prev,
          {
            id: localAssistantId,
            role: 'assistant',
            content: reply,
            createdAt: new Date().toISOString(),
          },
        ])
      }
      setStreamingText('')
      setSending(false)
      setJustCompleted(true)
      getConversation(conversationId)
        .then(setConversation)
        .catch(() => {
          // 标题刷新失败不影响当前对话
        })
      if (workspace) void checkOutcome(workspace)
    } catch (err) {
      setStreamingText('')
      setSending(false)
      setActionError(describeError(err, 'message'))
      setInput(text)
      setWorkspaceContext(context)
      setMessages((prev) => prev.filter((message) => message.id !== localUserId))
      void listMessages(conversationId)
        .then((result) => setMessages(result.messages))
        .catch(() => {
          // 保留当前消息，便于用户重发
        })
    }
  }

  const handleDelete = async () => {
    if (deleting) return
    setDeleting(true)
    setActionError(null)
    try {
      await deleteConversation(conversationId)
      onDeleted()
    } catch (err) {
      setActionError(describeError(err, 'conversation'))
      setDeleting(false)
      setConfirmDelete(false)
    }
  }

  const contextLabel = workspaceContext
    ? workspaceContext.title || workspaceTitles[workspaceContext.name] || workspaceContext.name
    : ''

  return (
    <section className="page conversationPage">
      <PageHeader
        title={conversation ? conversationTitle(conversation.title) : '对话'}
        onBack={onBack}
        right={
          <button
            type="button"
            className="iconButton"
            aria-label="更多操作"
            onClick={() => setMenuOpen((open) => !open)}
          >
            …
          </button>
        }
      />

      {menuOpen ? (
        <div className="menuPanel">
          <button
            type="button"
            className="menuItem"
            onClick={() => {
              setMenuOpen(false)
              setConfirmDelete(true)
            }}
          >
            删除对话
          </button>
        </div>
      ) : null}

      {confirmDelete ? (
        <div className="confirmPanel" role="dialog" aria-label="删除对话确认">
          <p>删除这个对话？对话与消息都会清除，不能恢复。</p>
          <div className="actionRow">
            <button
              type="button"
              className="secondaryButton"
              onClick={() => setConfirmDelete(false)}
              disabled={deleting}
            >
              取消
            </button>
            <button
              type="button"
              className="dangerButton"
              onClick={() => void handleDelete()}
              disabled={deleting}
            >
              {deleting ? '删除中……' : '确认删除'}
            </button>
          </div>
        </div>
      ) : null}

      {actionError ? <ErrorNotice error={actionError} onOpenConnection={onOpenConnection} /> : null}

      {loading ? <p className="muted">加载中……</p> : null}
      {!loading && loadError ? (
        <ErrorNotice error={loadError} onOpenConnection={onOpenConnection} />
      ) : null}

      {!loading && !loadError ? (
        <>
          <div className="messageList">
            {messages.map((message) => (
              <article key={message.id} className={`message message--${message.role}`}>
                <span className="messageRole">{message.role === 'user' ? '你' : '助理'}</span>
                {message.workspace ? (
                  <span className="messageContext">工作区: {workspaceLabel(message.workspace)}</span>
                ) : null}
                <p className="messageContent">{message.content}</p>
                <span className="messageTime">{formatDateTime(message.createdAt)}</span>
              </article>
            ))}
            {sending ? (
              <article className="message message--assistant">
                <span className="messageRole">助理</span>
                <p className="messageContent">{streamingText || '正在整理……'}</p>
                {streamingText ? <span className="statusText">正在整理……</span> : null}
              </article>
            ) : null}
            {!sending && justCompleted ? <p className="statusText statusText--done">已完成</p> : null}
          </div>

          {pendingOutcome ? (
            <div className="outcomeEntry">
              <button
                type="button"
                className="secondaryButton"
                onClick={() => onOpenOutcome(conversationId, pendingOutcome.workspace)}
              >
                查看成果
              </button>
            </div>
          ) : null}

          <div className="composer">
            <div className="composerRow">
              <textarea
                aria-label="输入消息"
                placeholder="输入消息……"
                value={input}
                onChange={(event) => setInput(event.target.value)}
                rows={2}
                disabled={sending}
              />
              <button
                type="button"
                className="primaryButton"
                onClick={() => void handleSend()}
                disabled={sending || !input.trim()}
              >
                {sending ? '发送中' : '发送'}
              </button>
            </div>
            <div className="contextRow">
              {workspaceContext ? (
                <span className="contextChip">
                  工作区: {contextLabel}
                  <button
                    type="button"
                    className="chipRemove"
                    aria-label="移除工作区上下文"
                    onClick={() => setWorkspaceContext(null)}
                  >
                    ×
                  </button>
                </span>
              ) : (
                <button
                  type="button"
                  className="textButton"
                  onClick={() => void openPicker()}
                >
                  + 添加工作区上下文
                </button>
              )}
            </div>
            {pickerOpen ? (
              <div className="pickerPanel">
                <div className="pickerHeader">
                  <span>选择工作区</span>
                  <button
                    type="button"
                    className="textButton"
                    onClick={() => setPickerOpen(false)}
                  >
                    取消
                  </button>
                </div>
                {workspacesLoading ? <p className="muted">加载中……</p> : null}
                {workspacesError ? (
                  <ErrorNotice error={workspacesError} onOpenConnection={onOpenConnection} />
                ) : null}
                {!workspacesLoading && !workspacesError && workspaces.length === 0 ? (
                  <p className="muted">还没有工作区，请先在空间新建</p>
                ) : null}
                {workspaces.map((workspace) => (
                  <button
                    key={workspace.name}
                    type="button"
                    className="pickerRow"
                    onClick={() => {
                      setWorkspaceContext({ name: workspace.name, title: workspace.title })
                      setPickerOpen(false)
                    }}
                  >
                    <span>{workspace.title || workspace.name}</span>
                    <span className="rowMeta">{workspace.name}</span>
                  </button>
                ))}
              </div>
            ) : null}
          </div>
        </>
      ) : null}
    </section>
  )
}
