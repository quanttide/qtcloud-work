import { useEffect, useState } from 'react'
import { describeError, getArtifactText, type UserFacingError } from '../api/client'
import { ErrorNotice } from '../components/ErrorNotice'
import { PageHeader } from '../components/PageHeader'
import { formatDateTime } from '../lib/format'

type Props = {
  workspace: string
  category: string
  artifact: string
  updatedAt?: string
  workspaceTitle?: string
  onBack: () => void
  onOpenConnection: () => void
}

export function ArtifactPage({
  workspace,
  category,
  artifact,
  updatedAt,
  workspaceTitle,
  onBack,
  onOpenConnection,
}: Props) {
  const [content, setContent] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<UserFacingError | null>(null)

  useEffect(() => {
    let active = true
    getArtifactText(workspace, category, artifact)
      .then((text) => {
        if (!active) return
        setContent(text)
        setLoading(false)
      })
      .catch((err: unknown) => {
        if (!active) return
        setError(describeError(err, 'artifact'))
        setLoading(false)
      })
    return () => {
      active = false
    }
  }, [workspace, category, artifact])

  const metaParts = [formatDateTime(updatedAt), workspaceTitle || workspace].filter(Boolean)

  return (
    <section className="page">
      <PageHeader title={artifact} onBack={onBack} subtitle={metaParts.join(' · ')} />

      {error ? <ErrorNotice error={error} onOpenConnection={onOpenConnection} /> : null}
      {loading ? <p className="muted">加载中……</p> : null}
      {!loading && !error ? (
        <>
          {content ? (
            <article className="artifactContent">{content}</article>
          ) : (
            <p className="muted">（内容为空）</p>
          )}
          <p className="readOnlyNote">只读；修改由助理或 Studio 完成</p>
        </>
      ) : null}
    </section>
  )
}
