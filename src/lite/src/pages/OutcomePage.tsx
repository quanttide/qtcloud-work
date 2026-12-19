import { useEffect, useState } from 'react'
import {
  applyWorkspaceChanges,
  describeError,
  getWorkspace,
  getWorkspaceChanges,
  listMessages,
  type UserFacingError,
  type WorkspaceChange,
} from '../api/client'
import { ErrorNotice } from '../components/ErrorNotice'
import { PageHeader } from '../components/PageHeader'
import { workspaceDisplayName } from '../lib/format'

type Props = {
  conversationId: string
  workspace: string
  onBack: () => void
  onOpenWorkspace: (workspace: string) => void
  onOpenArtifact: (
    workspace: string,
    category: string,
    artifact: string,
    workspaceTitle?: string,
  ) => void
  onOpenConnection: () => void
}

type WriteState = 'pending' | 'applying' | 'applied' | 'retry' | 'empty'

const STATUS_LABEL: Record<WriteState, string> = {
  pending: '待写回',
  applying: '写回中',
  applied: '已写回',
  retry: '待重试',
  empty: '没有待写回内容',
}

const CHANGE_GROUPS = [
  { action: 'create', label: '新增内容' },
  { action: 'update', label: '更新内容' },
  { action: 'delete', label: '删除内容' },
] as const

export function OutcomePage({
  conversationId,
  workspace,
  onBack,
  onOpenWorkspace,
  onOpenArtifact,
  onOpenConnection,
}: Props) {
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<UserFacingError | null>(null)
  const [actionError, setActionError] = useState<UserFacingError | null>(null)
  const [workspaceTitle, setWorkspaceTitle] = useState('')
  const [summary, setSummary] = useState('')
  const [changes, setChanges] = useState<WorkspaceChange[]>([])
  const [writeState, setWriteState] = useState<WriteState>('pending')

  useEffect(() => {
    let active = true

    Promise.all([
      getWorkspaceChanges(conversationId, workspace),
      listMessages(conversationId),
      getWorkspace(workspace).catch(() => null),
    ])
      .then(([changeResult, messageResult, workspaceResult]) => {
        if (!active) return
        setChanges(changeResult.changes)
        setWriteState(changeResult.changes.length > 0 ? 'pending' : 'empty')
        const lastAssistant = [...messageResult.messages]
          .reverse()
          .find((message) => message.role === 'assistant' && message.content.trim())
        setSummary(lastAssistant?.content ?? '')
        if (workspaceResult) setWorkspaceTitle(workspaceDisplayName(workspaceResult))
        setLoading(false)
      })
      .catch((err: unknown) => {
        if (!active) return
        setLoadError(describeError(err, 'writeback'))
        setLoading(false)
      })

    return () => {
      active = false
    }
  }, [conversationId, workspace])

  const handleApply = async () => {
    if (writeState === 'applying') return
    setWriteState('applying')
    setActionError(null)
    try {
      await applyWorkspaceChanges(conversationId, workspace)
      setWriteState('applied')
    } catch (err) {
      setWriteState('retry')
      setActionError(describeError(err, 'writeback'))
    }
  }

  const canViewContent = writeState === 'applied' || writeState === 'empty'
  const displayWorkspace = workspaceTitle || workspace

  const groupedChanges = CHANGE_GROUPS.map((group) => ({
    ...group,
    items: changes.filter((change) => change.action === group.action),
  })).filter((group) => group.items.length > 0)

  return (
    <section className="page">
      <PageHeader
        title="本次成果"
        onBack={onBack}
        subtitle={`工作区：${displayWorkspace}`}
      />

      {actionError ? <ErrorNotice error={actionError} onOpenConnection={onOpenConnection} /> : null}
      {loading ? <p className="muted">加载中……</p> : null}
      {!loading && loadError ? (
        <ErrorNotice error={loadError} onOpenConnection={onOpenConnection} />
      ) : null}

      {!loading && !loadError ? (
        <>
          <p className="statusText">状态：{STATUS_LABEL[writeState]}</p>

          <section className="card">
            <h2>成果说明</h2>
            <p className="preWrap">{summary || '暂无成果说明'}</p>
          </section>

          {changes.length > 0 ? (
            <section className="card">
              <h2>变更摘要</h2>
              {groupedChanges.map((group) => (
                <div key={group.action} className="changeGroup">
                  <h3>{group.label}</h3>
                  <ul className="changeList">
                    {group.items.map((change) => {
                      const canOpen = writeState === 'applied' && change.action !== 'delete'
                      const key = `${change.action}-${change.path}-${change.resource}`
                      return (
                        <li key={key}>
                          {canOpen ? (
                            <button
                              type="button"
                              className="textButton"
                              onClick={() =>
                                onOpenArtifact(
                                  workspace,
                                  change.category,
                                  change.resource,
                                  workspaceTitle || undefined,
                                )
                              }
                            >
                              {change.resource}
                            </button>
                          ) : (
                            <span>{change.resource}</span>
                          )}
                        </li>
                      )
                    })}
                  </ul>
                </div>
              ))}
            </section>
          ) : null}

          <div className="actionRow">
            <button
              type="button"
              className="secondaryButton"
              disabled={!canViewContent}
              onClick={() => onOpenWorkspace(workspace)}
            >
              查看内容
            </button>
            {writeState === 'pending' || writeState === 'retry' ? (
              <button
                type="button"
                className="primaryButton"
                onClick={() => void handleApply()}
              >
                {writeState === 'retry' ? '重试写回' : '写回空间'}
              </button>
            ) : null}
            {writeState === 'applying' ? (
              <button type="button" className="primaryButton" disabled>
                正在写回……
              </button>
            ) : null}
          </div>
        </>
      ) : null}
    </section>
  )
}
