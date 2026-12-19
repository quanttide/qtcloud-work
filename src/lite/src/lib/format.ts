export function formatDateTime(value?: string): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function conversationTitle(title?: string): string {
  const trimmed = (title ?? '').trim()
  return trimmed || '新对话'
}

export function workspaceDisplayName(workspace?: { title?: string; name?: string } | null): string {
  const title = (workspace?.title ?? '').trim()
  if (title) return title
  const name = (workspace?.name ?? '').trim()
  return name || '工作区'
}
