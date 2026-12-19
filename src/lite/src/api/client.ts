export const DEFAULT_BASE_URL = 'https://api.quanttide.com/qtcloud-work'

const CONFIG_KEY = 'qtcloud-work-lite.connection'

export type ConnectionConfig = {
  baseUrl: string
  token: string
}

export type Workspace = {
  id: string
  name: string
  title: string
  description: string
  created_at: string
  updated_at: string
}

export type Category = {
  name: string
}

export type Artifact = {
  name: string
  size: number
  etag: string
  updated_at: string
}

export type Conversation = {
  id: string
  title: string
  createdAt: string
  updatedAt: string
}

export type ChatMessage = {
  id: string
  role: 'user' | 'assistant' | string
  content: string
  workspace?: string
  createdAt: string
}

export type WorkspaceChange = {
  action: 'create' | 'update' | 'delete' | string
  category: string
  resource: string
  path: string
  size?: number
}

export type ArtifactGroup = {
  category: string
  artifacts: Artifact[]
}

export class ApiError extends Error {
  status: number
  code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

export type ErrorContext =
  | 'generic'
  | 'assistant'
  | 'conversation'
  | 'message'
  | 'space'
  | 'workspace-create'
  | 'artifact'
  | 'writeback'

export type UserFacingError = {
  message: string
  needsConnection?: boolean
}

export type SendMessageHandlers = {
  onToken?: (text: string) => void
  onActivity?: () => void
}

function storage(): Storage | null {
  if (typeof window === 'undefined') return null
  try {
    return window.localStorage
  } catch {
    return null
  }
}

export function normalizeBaseUrl(baseUrl: string): string {
  const trimmed = baseUrl.trim() || DEFAULT_BASE_URL
  return trimmed.replace(/\/+$/, '')
}

export function loadConfig(): ConnectionConfig {
  const store = storage()
  if (store) {
    try {
      const raw = store.getItem(CONFIG_KEY)
      if (raw) {
        const parsed = JSON.parse(raw) as Partial<ConnectionConfig>
        return {
          baseUrl: normalizeBaseUrl(parsed.baseUrl ?? DEFAULT_BASE_URL),
          token: parsed.token ?? '',
        }
      }
    } catch {
      // 配置损坏时回默认值
    }
  }
  return { baseUrl: DEFAULT_BASE_URL, token: '' }
}

export function saveConfig(config: ConnectionConfig): void {
  const next = {
    baseUrl: normalizeBaseUrl(config.baseUrl),
    token: config.token.trim(),
  }
  const store = storage()
  if (store) {
    try {
      store.setItem(CONFIG_KEY, JSON.stringify(next))
    } catch {
      // 无本地存储时忽略；本次会话仍可使用当前表单值
    }
  }
}

function apiUrl(config: ConnectionConfig, path: string): string {
  return `${normalizeBaseUrl(config.baseUrl)}${path}`
}

function headersOf(config: ConnectionConfig, hasJsonBody: boolean): Record<string, string> {
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (config.token) headers['X-Qtcloud-Work-Token'] = config.token
  if (hasJsonBody) headers['Content-Type'] = 'application/json'
  return headers
}

async function responseError(response: Response): Promise<ApiError> {
  let code = ''
  let message = ''
  try {
    const raw = await response.text()
    if (raw) {
      try {
        const parsed = JSON.parse(raw) as {
          error?: { code?: string; message?: string }
          message?: string
        }
        if (parsed.error) {
          code = parsed.error.code ?? ''
          message = parsed.error.message ?? ''
        } else {
          message = parsed.message ?? raw
        }
      } catch {
        message = raw
      }
    }
  } catch {
    // 读取错误体失败时退回状态文本
  }
  return new ApiError(response.status, code, message || response.statusText)
}

async function request<T>(
  path: string,
  options: { method?: string; body?: unknown } = {},
  config: ConnectionConfig = loadConfig(),
): Promise<T> {
  const hasBody = options.body !== undefined
  let response: Response
  try {
    response = await fetch(apiUrl(config, path), {
      method: options.method ?? 'GET',
      headers: headersOf(config, hasBody),
      body: hasBody ? JSON.stringify(options.body) : undefined,
    })
  } catch {
    throw new ApiError(0, 'network', '连接失败')
  }
  if (!response.ok) throw await responseError(response)
  if (response.status === 204) return undefined as T
  try {
    return (await response.json()) as T
  } catch {
    throw new ApiError(response.status, 'invalid_response', '服务返回的数据无法解析')
  }
}

export async function healthz(baseUrl?: string): Promise<{ status: string; driver?: string }> {
  const config = { baseUrl: baseUrl ?? loadConfig().baseUrl, token: '' }
  let response: Response
  try {
    response = await fetch(apiUrl(config, '/healthz'), { headers: { Accept: 'application/json' } })
  } catch {
    throw new ApiError(0, 'network', '连接失败')
  }
  if (!response.ok) throw await responseError(response)
  try {
    return (await response.json()) as { status: string; driver?: string }
  } catch {
    throw new ApiError(response.status, 'invalid_response', '服务返回的数据无法解析')
  }
}

export async function listConversations(): Promise<{ conversations: Conversation[] }> {
  return request<{ conversations: Conversation[] }>('/chat')
}

export async function createConversation(): Promise<Conversation> {
  return request<Conversation>('/chat', { method: 'POST', body: {} })
}

export async function getConversation(conversationId: string): Promise<Conversation> {
  return request<Conversation>(`/chat/${encodeURIComponent(conversationId)}`)
}

export async function deleteConversation(conversationId: string): Promise<void> {
  await request<void>(`/chat/${encodeURIComponent(conversationId)}`, { method: 'DELETE' })
}

export async function listMessages(conversationId: string): Promise<{ messages: ChatMessage[] }> {
  return request<{ messages: ChatMessage[] }>(
    `/chat/${encodeURIComponent(conversationId)}/messages`,
  )
}

type SseEvent = {
  event: string
  data: string
}

function parseSseBlock(block: string): SseEvent | null {
  let event = 'message'
  const dataLines: string[] = []
  for (const rawLine of block.split('\n')) {
    const line = rawLine.replace(/\r$/, '')
    if (!line || line.startsWith(':')) continue
    if (line.startsWith('event:')) {
      event = line.slice(6).trim()
    } else if (line.startsWith('data:')) {
      dataLines.push(line.slice(5).replace(/^ /, ''))
    }
  }
  if (dataLines.length === 0) return null
  return { event, data: dataLines.join('\n') }
}

function tokenText(data: string): string {
  try {
    const parsed: unknown = JSON.parse(data)
    if (typeof parsed === 'string') return parsed
    if (parsed && typeof parsed === 'object') {
      const value = parsed as Record<string, unknown>
      for (const key of ['text', 'delta', 'content']) {
        const candidate = value[key]
        if (typeof candidate === 'string') return candidate
      }
    }
    return ''
  } catch {
    return data
  }
}

function errorText(data: string): string {
  try {
    const parsed: unknown = JSON.parse(data)
    if (typeof parsed === 'string') return parsed
    if (parsed && typeof parsed === 'object') {
      const value = parsed as Record<string, unknown>
      if (typeof value.message === 'string') return value.message
      if (typeof value.error === 'string') return value.error
      if (value.error && typeof value.error === 'object') {
        const nested = value.error as Record<string, unknown>
        if (typeof nested.message === 'string') return nested.message
      }
    }
  } catch {
    // 不是 JSON 时按原文返回
  }
  return data || '助理暂时不可用，请稍后再试'
}

export async function sendMessage(
  conversationId: string,
  message: string,
  workspace: string | undefined,
  handlers: SendMessageHandlers = {},
): Promise<string> {
  const config = loadConfig()
  const body: Record<string, string> = { message }
  if (workspace) body.workspace = workspace

  let response: Response
  try {
    response = await fetch(apiUrl(config, `/chat/${encodeURIComponent(conversationId)}/messages`), {
      method: 'POST',
      headers: headersOf(config, true),
      body: JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, 'network', '连接失败')
  }
  if (!response.ok) throw await responseError(response)
  if (!response.body) throw new ApiError(0, 'stream', '服务返回了空响应')

  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  const state = { error: null as ApiError | null }
  let buffer = ''
  let reply = ''

  const handleBlock = (block: string) => {
    const parsed = parseSseBlock(block)
    if (!parsed) return
    switch (parsed.event) {
      case 'token': {
        const text = tokenText(parsed.data)
        if (text) {
          reply += text
          handlers.onToken?.(text)
        }
        break
      }
      case 'thinking':
      case 'tool_start':
      case 'tool_output':
      case 'tool_end':
        handlers.onActivity?.()
        break
      case 'error':
        state.error = new ApiError(500, 'stream_error', errorText(parsed.data))
        break
      case 'done':
        break
      default:
        break
    }
  }

  try {
    while (true) {
      const { done, value } = await reader.read()
      if (done) break
      buffer += decoder.decode(value, { stream: true }).replace(/\r\n/g, '\n')
      let separator = buffer.indexOf('\n\n')
      while (separator >= 0) {
        const block = buffer.slice(0, separator)
        buffer = buffer.slice(separator + 2)
        handleBlock(block)
        if (state.error) break
        separator = buffer.indexOf('\n\n')
      }
      if (state.error) break
    }
    if (!state.error) {
      buffer += decoder.decode().replace(/\r\n/g, '\n')
      if (buffer.trim()) {
        for (const block of buffer.split('\n\n')) handleBlock(block)
      }
    }
  } catch (error) {
    if (error instanceof ApiError) throw error
    throw new ApiError(0, 'network', '连接中断')
  } finally {
    if (state.error) {
      try {
        await reader.cancel()
      } catch {
        // 忽略取消失败
      }
    }
    reader.releaseLock()
  }

  if (state.error) throw state.error
  return reply
}

export async function getWorkspaceChanges(
  conversationId: string,
  workspace: string,
): Promise<{ workspace: string; changes: WorkspaceChange[] }> {
  return request<{ workspace: string; changes: WorkspaceChange[] }>(
    `/chat/${encodeURIComponent(conversationId)}/workspace/changes?workspace=${encodeURIComponent(workspace)}`,
  )
}

export async function applyWorkspaceChanges(
  conversationId: string,
  workspace: string,
): Promise<{ workspace: string; applied: number; changes: WorkspaceChange[] }> {
  return request<{ workspace: string; applied: number; changes: WorkspaceChange[] }>(
    `/chat/${encodeURIComponent(conversationId)}/workspace/apply`,
    { method: 'POST', body: { workspace } },
  )
}

export async function listWorkspaces(): Promise<{ workspaces: Workspace[] }> {
  return request<{ workspaces: Workspace[] }>('/workspaces')
}

export async function createWorkspace(input: {
  name: string
  title: string
  description?: string
}): Promise<Workspace> {
  return request<Workspace>('/workspaces', { method: 'POST', body: input })
}

export async function getWorkspace(name: string): Promise<Workspace> {
  return request<Workspace>(`/workspaces/${encodeURIComponent(name)}`)
}

export async function listCategories(name: string): Promise<{ categories: Category[] }> {
  return request<{ categories: Category[] }>(
    `/workspaces/${encodeURIComponent(name)}/categories`,
  )
}

export async function listArtifacts(
  workspace: string,
  category: string,
): Promise<{ artifacts: Artifact[] }> {
  return request<{ artifacts: Artifact[] }>(
    `/workspaces/${encodeURIComponent(workspace)}/categories/${encodeURIComponent(category)}/artifacts`,
  )
}

export async function listWorkspaceContent(workspace: string): Promise<ArtifactGroup[]> {
  const { categories } = await listCategories(workspace)
  return Promise.all(
    categories.map(async (category) => ({
      category: category.name,
      artifacts: (await listArtifacts(workspace, category.name)).artifacts,
    })),
  )
}

export async function getArtifactText(
  workspace: string,
  category: string,
  artifact: string,
): Promise<string> {
  const config = loadConfig()
  const path = `/workspaces/${encodeURIComponent(workspace)}/categories/${encodeURIComponent(category)}/artifacts/${encodeURIComponent(artifact)}`
  let response: Response
  try {
    response = await fetch(apiUrl(config, path), {
      headers: { Accept: '*/*', ...(config.token ? { 'X-Qtcloud-Work-Token': config.token } : {}) },
    })
  } catch {
    throw new ApiError(0, 'network', '连接失败')
  }
  if (!response.ok) throw await responseError(response)
  return response.text()
}

export function describeError(
  error: unknown,
  context: ErrorContext = 'generic',
): UserFacingError {
  if (error instanceof ApiError) {
    if (error.status === 403) {
      return { message: '连接配置需要更新，去「高级设置 > 服务连接」', needsConnection: true }
    }
    if (error.status === 0) {
      if (context === 'artifact') return { message: '内容暂时不可用，请返回重试' }
      return { message: '连接失败，请检查服务地址与网络' }
    }
    if (context === 'workspace-create' && error.status === 409) {
      return { message: '这个名字已经用过，换一个' }
    }
    if (context === 'writeback' && error.status === 413) {
      return { message: '内容太大，暂时无法写回，请到 Studio 处理' }
    }
    if (context === 'writeback' && error.status === 404) {
      return { message: '内容暂不可用，请回到对话重新发送消息' }
    }
    if (context === 'writeback' && error.status >= 500) {
      return { message: '写回失败，请稍后重试' }
    }
    if ((context === 'message' || context === 'conversation') && error.status === 404) {
      return { message: '这次会话已过期，请重新发送消息' }
    }
    if (context === 'artifact' && error.status === 404) {
      return { message: '内容暂时不可用，请返回重试' }
    }
    if ((context === 'assistant' || context === 'message') && error.status >= 500) {
      return { message: '助理暂时不可用，请稍后再试' }
    }
    if (context === 'writeback') return { message: '写回失败，请稍后重试' }
    if (context === 'artifact') return { message: '内容暂时不可用，请返回重试' }
    if (context === 'assistant' || context === 'message') {
      return { message: '助理暂时不可用，请稍后再试' }
    }
    return { message: '操作失败，请稍后再试' }
  }
  if (context === 'assistant' || context === 'message' || context === 'conversation') {
    return { message: '助理暂时不可用，请稍后再试' }
  }
  if (context === 'artifact') return { message: '内容暂时不可用，请返回重试' }
  if (context === 'writeback') return { message: '写回失败，请稍后重试' }
  return { message: '操作失败，请稍后再试' }
}
