import { useEffect, useState } from 'react'
import {
  createConversation,
  describeError,
  getWorkspace,
  listWorkspaceContent,
  type ArtifactGroup,
  type UserFacingError,
  type Workspace,
} from '../api/client'
import { ErrorNotice } from '../components/ErrorNotice'
import { PageHeader } from '../components/PageHeader'
import { formatDateTime } from '../lib/format'

type Props = {
  workspaceName: string
  onBack: () => void
  onOpenConversation: (conversationId: string, workspace: string) => void
  onOpenArtifact: (
    workspace: string,
    category: string,
    artifact: string,
    updatedAt: string,
    workspaceTitle: string,
  ) => void
  onOpenConnection: () => void
}

export function WorkspacePage({
  workspaceName,
  onBack,
  onOpenConversation,
  onOpenArtifact,
  onOpenConnection,
}: Props) {
  const [workspace, setWorkspace] = useState<Workspace | null>(null)
  const [groups, setGroups] = useState<ArtifactGroup[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<UserFacingError | null>(null)
  const [actionError, setActionError] = useState<UserFacingError | null>(null)
  const [openingAssistant, setOpeningAssistant] = useState(false)

  useEffect(() => {
    let active = true

    Promise.all([getWorkspace(workspaceName), listWorkspaceContent(workspaceName)])
      .then(([workspaceResult, groupResult]) => {
        if (!active) return
        setWorkspace(workspaceResult)
        setGroups(groupResult)
        setLoading(false)
      })
      .catch((err: unknown) => {
        if (!active) return
        setError(describeError(err, 'space'))
        setLoading(false)
      })

    return () => {
      active = false
    }
  }, [workspaceName])

  const visibleGroups = groups.filter((group) => group.artifacts.length > 0)
  const title = workspace?.title || workspaceName
  const subtitleParts = [workspaceName, workspace?.description].filter(Boolean)

  const goAssistant = async () => {
    if (openingAssistant) return
    setOpeningAssistant(true)
    setActionError(null)
    try {
      const conversation = await createConversation()
      onOpenConversation(conversation.id, workspaceName)
    } catch (err) {
      setActionError(describeError(err, 'assistant'))
    } finally {
      setOpeningAssistant(false)
    }
  }

  return (
    <section className="page">
      <PageHeader title={title} onBack={onBack} subtitle={subtitleParts.join(' · ')} />

      {actionError ? <ErrorNotice error={actionError} onOpenConnection={onOpenConnection} /> : null}
      {loading ? <p className="muted">加载中……</p> : null}
      {!loading && error ? (
        <ErrorNotice error={error} onOpenConnection={onOpenConnection} />
      ) : null}

      {!loading && !error && visibleGroups.length === 0 ? (
        <div className="emptyState">
          <p>还没有内容，可以让助理帮你创建</p>
          <button
            type="button"
            className="primaryButton"
            onClick={() => void goAssistant()}
            disabled={openingAssistant}
          >
            {openingAssistant ? '正在打开助理……' : '去助理'}
          </button>
        </div>
      ) : null}

      {!loading && !error && visibleGroups.length > 0 ? (
        <div className="contentGroups">
          {visibleGroups.map((group) => (
            <section key={group.category} className="contentGroup">
              <h2>{group.category}</h2>
              <ul className="list">
                {group.artifacts.map((artifact) => (
                  <li key={artifact.name}>
                    <button
                      type="button"
                      className="listRow"
                      onClick={() =>
                        onOpenArtifact(
                          workspaceName,
                          group.category,
                          artifact.name,
                          artifact.updated_at,
                          title,
                        )
                      }
                    >
                      <span className="rowTitle">{artifact.name}</span>
                      <span className="rowMeta">{formatDateTime(artifact.updated_at)}</span>
                    </button>
                  </li>
                ))}
              </ul>
            </section>
          ))}
        </div>
      ) : null}
    </section>
  )
}
