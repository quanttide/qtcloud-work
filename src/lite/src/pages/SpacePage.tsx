import { useEffect, useState } from 'react'
import {
  describeError,
  listArtifacts,
  listCategories,
  listWorkspaces,
  type UserFacingError,
  type Workspace,
} from '../api/client'
import { ErrorNotice } from '../components/ErrorNotice'
import { PageHeader } from '../components/PageHeader'
import { formatDateTime } from '../lib/format'

type Props = {
  onOpenWorkspace: (workspace: string) => void
  onNewWorkspace: () => void
  onOpenConnection: () => void
}

type RecentArtifact = {
  name: string
  category: string
  updated_at: string
}

type RecentState =
  | { status: 'loading'; items: RecentArtifact[] }
  | { status: 'done'; items: RecentArtifact[] }
  | { status: 'error'; items: RecentArtifact[] }

const RECENT_LIMIT = 3

export function SpacePage({ onOpenWorkspace, onNewWorkspace, onOpenConnection }: Props) {
  const [workspaces, setWorkspaces] = useState<Workspace[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<UserFacingError | null>(null)
  const [recent, setRecent] = useState<Record<string, RecentState>>({})

  useEffect(() => {
    let active = true

    listWorkspaces()
      .then((result) => {
        if (!active) return
        const sorted = [...result.workspaces].sort((a, b) => a.name.localeCompare(b.name))
        setWorkspaces(sorted)
        setLoading(false)

        const initial: Record<string, RecentState> = {}
        for (const workspace of sorted) {
          initial[workspace.name] = { status: 'loading', items: [] }
        }
        setRecent(initial)

        for (const workspace of sorted) {
          void (async () => {
            try {
              const categoryResult = await listCategories(workspace.name)
              const groups = await Promise.all(
                categoryResult.categories.map(async (category) => {
                  const artifactResult = await listArtifacts(workspace.name, category.name)
                  return artifactResult.artifacts.map((artifact) => ({
                    name: artifact.name,
                    category: category.name,
                    updated_at: artifact.updated_at,
                  }))
                }),
              )
              const items = groups
                .flat()
                .sort((a, b) => b.updated_at.localeCompare(a.updated_at))
                .slice(0, RECENT_LIMIT)
              if (active) {
                setRecent((prev) => ({ ...prev, [workspace.name]: { status: 'done', items } }))
              }
            } catch {
              if (active) {
                setRecent((prev) => ({
                  ...prev,
                  [workspace.name]: { status: 'error', items: [] },
                }))
              }
            }
          })()
        }
      })
      .catch((err: unknown) => {
        if (!active) return
        setError(describeError(err, 'space'))
        setLoading(false)
      })

    return () => {
      active = false
    }
  }, [])

  return (
    <section className="page">
      <PageHeader
        title="空间"
        right={
          <button
            type="button"
            className="primaryButton primaryButton--subtle"
            aria-label="新建工作区"
            onClick={onNewWorkspace}
          >
            +
          </button>
        }
      />

      {error ? <ErrorNotice error={error} onOpenConnection={onOpenConnection} /> : null}
      {loading ? <p className="muted">加载中……</p> : null}

      {!loading && !error && workspaces.length === 0 ? (
        <div className="emptyState">
          <p>还没有工作区，点右上角「+」新建</p>
        </div>
      ) : null}

      {!loading && workspaces.length > 0 ? (
        <ul className="workspaceList">
          {workspaces.map((workspace) => {
            const state = recent[workspace.name]
            return (
              <li key={workspace.name}>
                <button
                  type="button"
                  className="workspaceCard"
                  onClick={() => onOpenWorkspace(workspace.name)}
                >
                  <span className="cardTitle">{workspace.title || workspace.name}</span>
                  <span className="cardSubtitle">{workspace.name}</span>
                  <span className="recentBlock">
                    <span className="recentLabel">最近更新</span>
                    {!state || state.status === 'loading' ? (
                      <span className="muted">加载中……</span>
                    ) : null}
                    {state?.status === 'error' ? (
                      <span className="muted">最近更新暂不可用</span>
                    ) : null}
                    {state?.status === 'done' && state.items.length === 0 ? (
                      <span className="muted">暂无内容</span>
                    ) : null}
                    {state?.items.map((item) => (
                      <span key={`${item.category}/${item.name}`} className="recentRow">
                        <span>{item.name}</span>
                        <span className="rowMeta">{formatDateTime(item.updated_at)}</span>
                      </span>
                    ))}
                  </span>
                </button>
              </li>
            )
          })}
        </ul>
      ) : null}
    </section>
  )
}
