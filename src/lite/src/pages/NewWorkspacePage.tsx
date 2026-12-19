import { useState } from 'react'
import { createWorkspace, describeError, type UserFacingError } from '../api/client'
import { ErrorNotice } from '../components/ErrorNotice'
import { PageHeader } from '../components/PageHeader'

type Props = {
  onBack: () => void
  onCreated: (workspace: string) => void
  onOpenConnection: () => void
}

const NAME_PATTERN = /^[a-z0-9][a-z0-9-]*$/

export function NewWorkspacePage({ onBack, onCreated, onOpenConnection }: Props) {
  const [name, setName] = useState('')
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [confirming, setConfirming] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [formError, setFormError] = useState('')
  const [actionError, setActionError] = useState<UserFacingError | null>(null)

  const goConfirm = () => {
    const trimmedName = name.trim()
    if (!NAME_PATTERN.test(trimmedName)) {
      setFormError('名称需使用小写字母、数字与连字符')
      return
    }
    if (!title.trim()) {
      setFormError('请填写标题')
      return
    }
    setFormError('')
    setActionError(null)
    setConfirming(true)
  }

  const submit = async () => {
    if (submitting) return
    setSubmitting(true)
    setActionError(null)
    try {
      const created = await createWorkspace({
        name: name.trim(),
        title: title.trim(),
        description: description.trim(),
      })
      onCreated(created.name)
    } catch (err) {
      setActionError(describeError(err, 'workspace-create'))
    } finally {
      setSubmitting(false)
    }
  }

  if (confirming) {
    return (
      <section className="page">
        <PageHeader title="确认创建空间" onBack={() => setConfirming(false)} />
        {actionError ? (
          <ErrorNotice error={actionError} onOpenConnection={onOpenConnection} />
        ) : null}
        <div className="card">
          <p>名称：{name.trim()}</p>
          <p>标题：{title.trim()}</p>
          <p className="muted">
            名称创建后不能在 Lite 修改或删除；如需调整，请到 Studio 处理。
          </p>
        </div>
        <div className="actionRow">
          <button
            type="button"
            className="secondaryButton"
            onClick={() => setConfirming(false)}
            disabled={submitting}
          >
            返回修改
          </button>
          <button
            type="button"
            className="primaryButton"
            onClick={() => void submit()}
            disabled={submitting}
          >
            {submitting ? '创建中……' : '确认创建'}
          </button>
        </div>
      </section>
    )
  }

  return (
    <section className="page">
      <PageHeader
        title="新建工作区"
        onBack={onBack}
        right={
          <button type="button" className="primaryButton" onClick={goConfirm}>
            创建
          </button>
        }
      />
      {formError ? (
        <div className="errorNotice" role="alert">
          <p>{formError}</p>
        </div>
      ) : null}
      <div className="field">
        <label htmlFor="workspace-name">名称</label>
        <input
          id="workspace-name"
          value={name}
          onChange={(event) => {
            setName(event.target.value)
            setFormError('')
          }}
          placeholder="daily"
        />
        <p className="hint">小写字母、数字与连字符，创建后不可改</p>
      </div>
      <div className="field">
        <label htmlFor="workspace-title">标题</label>
        <input
          id="workspace-title"
          value={title}
          onChange={(event) => {
            setTitle(event.target.value)
            setFormError('')
          }}
          placeholder="日报"
        />
      </div>
      <div className="field">
        <label htmlFor="workspace-description">说明（可选）</label>
        <textarea
          id="workspace-description"
          value={description}
          onChange={(event) => setDescription(event.target.value)}
          placeholder="记录每天的进展"
          rows={3}
        />
      </div>
    </section>
  )
}
