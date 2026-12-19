import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'

function jsonResponse(body: unknown, status = 200): Response {
  const raw = JSON.stringify(body)
  return {
    ok: status >= 200 && status < 300,
    status,
    statusText: status === 200 ? 'OK' : '',
    json: async () => body,
    text: async () => raw,
    body: null,
  } as unknown as Response
}

function textResponse(body: string, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    statusText: '',
    json: async () => JSON.parse(body) as unknown,
    text: async () => body,
    body: null,
  } as unknown as Response
}


function sseResponse(chunks: string[]): Response {
  const encoder = new TextEncoder()
  let index = 0
  const reader = {
    read: async () => {
      if (index >= chunks.length) return { done: true, value: undefined }
      const value = encoder.encode(chunks[index])
      index += 1
      return { done: false, value }
    },
    cancel: async () => undefined,
    releaseLock: () => undefined,
  }
  return {
    ok: true,
    status: 200,
    statusText: 'OK',
    json: async () => {
      throw new Error('not json')
    },
    text: async () => '',
    body: { getReader: () => reader },
  } as unknown as Response
}

type Handler = (url: URL, init?: RequestInit) => Response | Promise<Response>

function mockFetch(handler: Handler) {
  const fn = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const raw =
      typeof input === 'string'
        ? input
        : input instanceof URL
          ? input.toString()
          : input.url
    const url = new URL(raw)
    if (url.pathname.startsWith('/qtcloud-work')) {
      url.pathname = url.pathname.slice('/qtcloud-work'.length) || '/'
    }
    return handler(url, init)
  })
  vi.stubGlobal('fetch', fn)
  return fn
}

const conversation = {
  id: 'c1',
  title: '项目进展',
  createdAt: '2026-12-19T10:00:00Z',
  updatedAt: '2026-12-19T14:32:00Z',
}

const dailyWorkspace = {
  id: 'w1',
  name: 'daily',
  title: '日报',
  description: '记录每天的进展',
  created_at: '2026-12-19T09:00:00Z',
  updated_at: '2026-12-19T09:00:00Z',
}

const sseOk = () => [
  'event: thinking\ndata: {"thinking":"想一下"}\n\n',
  'event: token\ndata: {"text":"周报已整理"}\n\n',
  'event: done\ndata: {}\n\n',
]

beforeEach(() => {
  window.localStorage.clear()
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('办公云 Lite 三个一级', () => {
  it('默认进入助理，底部可在助理、空间、我的之间切换', async () => {
    mockFetch((url) => {
      if (url.pathname === '/chat') return jsonResponse({ conversations: [] })
      if (url.pathname === '/workspaces') return jsonResponse({ workspaces: [] })
      return jsonResponse({ error: { code: 'not_found', message: '没有' } }, 404)
    })

    render(<App />)
    expect(await screen.findByText('还没有对话，点右上角「新建」开始')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: '空间' }))
    expect(await screen.findByText('还没有工作区，点右上角「+」新建')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: '我的' }))
    expect(screen.getByRole('button', { name: /关于 Lite/ })).toBeTruthy()
    expect(screen.getByRole('button', { name: /服务连接/ })).toBeTruthy()
  })

  it('新建工作区要先确认名称，创建后进入内容页', async () => {
    let posted: unknown = null
    mockFetch((url, init) => {
      if (url.pathname === '/chat') return jsonResponse({ conversations: [] })
      if (url.pathname === '/workspaces' && (!init?.method || init.method === 'GET')) {
        return jsonResponse({ workspaces: [] })
      }
      if (url.pathname === '/workspaces' && init?.method === 'POST') {
        posted = JSON.parse(String(init.body))
        return jsonResponse(dailyWorkspace, 201)
      }
      if (url.pathname === '/workspaces/daily') return jsonResponse(dailyWorkspace)
      if (url.pathname === '/workspaces/daily/categories') return jsonResponse({ categories: [] })
      return jsonResponse({ error: { code: 'not_found', message: '没有' } }, 404)
    })

    render(<App />)
    await screen.findByText('还没有对话，点右上角「新建」开始')
    fireEvent.click(screen.getByRole('button', { name: '空间' }))
    await screen.findByText('还没有工作区，点右上角「+」新建')

    fireEvent.click(screen.getByRole('button', { name: '新建工作区' }))
    fireEvent.change(screen.getByLabelText('名称'), { target: { value: 'daily' } })
    fireEvent.change(screen.getByLabelText('标题'), { target: { value: '日报' } })
    fireEvent.change(screen.getByLabelText('说明（可选）'), { target: { value: '记录进展' } })
    fireEvent.click(screen.getByRole('button', { name: '创建' }))

    expect(screen.getByRole('heading', { name: '确认创建空间' })).toBeTruthy()
    expect(screen.getByText('名称：daily')).toBeTruthy()
    expect(posted).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: '确认创建' }))
    expect(await screen.findByText('还没有内容，可以让助理帮你创建')).toBeTruthy()
    expect(posted).toEqual({ name: 'daily', title: '日报', description: '记录进展' })
  })

  it('对话的工作区上下文只对本次消息生效', async () => {
    const bodies: Array<Record<string, unknown>> = []
    mockFetch((url, init) => {
      if (url.pathname === '/chat') {
        return jsonResponse({ conversations: [conversation] })
      }
      if (url.pathname === '/chat/c1') return jsonResponse(conversation)
      if (url.pathname === '/chat/c1/messages' && init?.method === 'POST') {
        bodies.push(JSON.parse(String(init.body)) as Record<string, unknown>)
        return sseResponse(sseOk())
      }
      if (url.pathname === '/chat/c1/messages') return jsonResponse({ messages: [] })
      if (url.pathname === '/chat/c1/workspace/changes') {
        return jsonResponse({ workspace: url.searchParams.get('workspace'), changes: [] })
      }
      if (url.pathname === '/workspaces') return jsonResponse({ workspaces: [dailyWorkspace] })
      return jsonResponse({ error: { code: 'not_found', message: '没有' } }, 404)
    })

    render(<App />)
    fireEvent.click(await screen.findByRole('button', { name: /项目进展/ }))

    const textarea = await screen.findByLabelText('输入消息')
    fireEvent.click(screen.getByRole('button', { name: '+ 添加工作区上下文' }))
    fireEvent.click(await screen.findByRole('button', { name: /日报/ }))
    expect(screen.getByLabelText('移除工作区上下文')).toBeTruthy()
    expect(screen.getByText(/工作区: 日报/)).toBeTruthy()

    fireEvent.change(textarea, { target: { value: '整理周报' } })
    fireEvent.click(screen.getByRole('button', { name: '发送' }))
    expect(await screen.findByText('周报已整理')).toBeTruthy()
    await waitFor(() => expect(bodies).toHaveLength(1))
    expect(bodies[0]).toEqual({ message: '整理周报', workspace: 'daily' })
    await waitFor(() => expect(screen.queryByLabelText('移除工作区上下文')).toBeNull())

    fireEvent.change(textarea, { target: { value: '普通问题' } })
    fireEvent.click(screen.getByRole('button', { name: '发送' }))
    await waitFor(() => expect(bodies).toHaveLength(2))
    expect(bodies[1]).toEqual({ message: '普通问题' })
    expect('workspace' in bodies[1]).toBe(false)
  })

  it('成果写回先呈现待写回，失败可重试，成功后变为已写回', async () => {
    let applyCount = 0
    const applyBodies: unknown[] = []
    mockFetch((url, init) => {
      if (url.pathname === '/chat') {
        return jsonResponse({ conversations: [conversation] })
      }
      if (url.pathname === '/chat/c1') return jsonResponse(conversation)
      if (url.pathname === '/chat/c1/messages') {
        return jsonResponse({
          messages: [
            {
              id: 'm1',
              role: 'user',
              content: '整理周报',
              workspace: 'daily',
              createdAt: '2026-12-19T14:00:00Z',
            },
            {
              id: 'm2',
              role: 'assistant',
              content: '已整理本周周报',
              createdAt: '2026-12-19T14:01:00Z',
            },
          ],
        })
      }
      if (url.pathname === '/chat/c1/workspace/changes') {
        return jsonResponse({
          workspace: 'daily',
          changes: [
            {
              action: 'create',
              category: 'weekly',
              resource: 'weekly-1219.md',
              path: 'workspaces/daily/categories/weekly/artifacts/weekly-1219.md',
            },
            {
              action: 'update',
              category: 'weekly',
              resource: 'weekly.md',
              path: 'workspaces/daily/categories/weekly/artifacts/weekly.md',
            },
          ],
        })
      }
      if (url.pathname === '/chat/c1/workspace/apply' && init?.method === 'POST') {
        applyCount += 1
        applyBodies.push(JSON.parse(String(init.body)))
        if (applyCount === 1) {
          return jsonResponse(
            { error: { code: 'payload_too_large', message: '产物正文超过 16 MiB 上限' } },
            413,
          )
        }
        return jsonResponse({
          workspace: 'daily',
          applied: 2,
          changes: [
            {
              action: 'create',
              category: 'weekly',
              resource: 'weekly-1219.md',
              path: 'workspaces/daily/categories/weekly/artifacts/weekly-1219.md',
            },
            {
              action: 'update',
              category: 'weekly',
              resource: 'weekly.md',
              path: 'workspaces/daily/categories/weekly/artifacts/weekly.md',
            },
          ],
        })
      }
      if (url.pathname === '/workspaces') return jsonResponse({ workspaces: [dailyWorkspace] })
      if (url.pathname === '/workspaces/daily') return jsonResponse(dailyWorkspace)
      return jsonResponse({ error: { code: 'not_found', message: '没有' } }, 404)
    })

    render(<App />)
    fireEvent.click(await screen.findByRole('button', { name: /项目进展/ }))
    fireEvent.click(await screen.findByRole('button', { name: '查看成果' }))

    expect(await screen.findByText('已整理本周周报')).toBeTruthy()
    expect(screen.getByText('状态：待写回')).toBeTruthy()
    expect(screen.getByText('weekly-1219.md')).toBeTruthy()
    expect((screen.getByRole('button', { name: '查看内容' }) as HTMLButtonElement).disabled).toBe(
      true,
    )

    fireEvent.click(screen.getByRole('button', { name: '写回空间' }))
    expect(await screen.findByText('内容太大，暂时无法写回，请到 Studio 处理')).toBeTruthy()
    expect(screen.getByText('状态：待重试')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: '重试写回' }))
    expect(await screen.findByText('状态：已写回')).toBeTruthy()
    expect((screen.getByRole('button', { name: '查看内容' }) as HTMLButtonElement).disabled).toBe(
      false,
    )
    await waitFor(() => expect(applyBodies).toHaveLength(2))
    expect(applyBodies[0]).toEqual({ workspace: 'daily' })
  })

  it('服务连接默认隐藏令牌，保存后可诊断连接', async () => {
    const fetchMock = mockFetch((url) => {
      if (url.pathname === '/chat') return jsonResponse({ conversations: [] })
      if (url.pathname === '/healthz') return jsonResponse({ status: 'ok', driver: 'oss' })
      return jsonResponse({ error: { code: 'not_found', message: '没有' } }, 404)
    })

    render(<App />)
    await screen.findByText('还没有对话，点右上角「新建」开始')
    fireEvent.click(screen.getByRole('button', { name: '我的' }))
    fireEvent.click(screen.getByRole('button', { name: /服务连接/ }))

    const tokenInput = screen.getByLabelText('访问令牌') as HTMLInputElement
    expect(tokenInput.type).toBe('password')
    fireEvent.click(screen.getByRole('button', { name: '显示' }))
    expect(tokenInput.type).toBe('text')

    fireEvent.change(screen.getByLabelText('服务地址'), {
      target: { value: 'https://example.com/qtcloud-work' },
    })
    fireEvent.change(tokenInput, { target: { value: 'token-1' } })
    fireEvent.click(screen.getByRole('button', { name: '保存' }))
    expect(await screen.findByText('已保存')).toBeTruthy()

    const saved = JSON.parse(window.localStorage.getItem('qtcloud-work-lite.connection') ?? '{}')
    expect(saved).toEqual({
      baseUrl: 'https://example.com/qtcloud-work',
      token: 'token-1',
    })

    fireEvent.click(screen.getByRole('button', { name: '诊断连接' }))
    expect(await screen.findByText('连接正常')).toBeTruthy()
    const healthCall = fetchMock.mock.calls.find(([input]) =>
      String(input).endsWith('/healthz'),
    )
    expect(String(healthCall?.[0])).toBe('https://example.com/qtcloud-work/healthz')
  })
})

describe('空间内容与阅读', () => {
  it('工作区列表异步补充最近更新，失败不影响列表', async () => {
    mockFetch((url) => {
      if (url.pathname === '/chat') return jsonResponse({ conversations: [] })
      if (url.pathname === '/workspaces') return jsonResponse({ workspaces: [dailyWorkspace] })
      if (url.pathname === '/workspaces/daily/categories') return textResponse('oops', 500)
      return jsonResponse({ error: { code: 'not_found', message: '没有' } }, 404)
    })

    render(<App />)
    await screen.findByText('还没有对话，点右上角「新建」开始')
    fireEvent.click(screen.getByRole('button', { name: '空间' }))

    expect(await screen.findByText('日报')).toBeTruthy()
    expect(await screen.findByText('最近更新暂不可用')).toBeTruthy()
  })

  it('内容分组只作标题，内容进入只读阅读页', async () => {
    mockFetch((url) => {
      if (url.pathname === '/chat') return jsonResponse({ conversations: [] })
      if (url.pathname === '/workspaces') return jsonResponse({ workspaces: [dailyWorkspace] })
      if (url.pathname === '/workspaces/daily') return jsonResponse(dailyWorkspace)
      if (url.pathname === '/workspaces/daily/categories') {
        return jsonResponse({ categories: [{ name: '周报' }] })
      }
      if (url.pathname === '/workspaces/daily/categories/%E5%91%A8%E6%8A%A5/artifacts') {
        return jsonResponse({
          artifacts: [
            {
              name: 'weekly.md',
              size: 20,
              etag: 'e1',
              updated_at: '2026-12-19T14:20:00Z',
            },
          ],
        })
      }
      if (
        url.pathname ===
        '/workspaces/daily/categories/%E5%91%A8%E6%8A%A5/artifacts/weekly.md'
      ) {
        return textResponse('# 本周周报\n\n已完成三项')
      }
      return jsonResponse({ error: { code: 'not_found', message: '没有' } }, 404)
    })

    render(<App />)
    await screen.findByText('还没有对话，点右上角「新建」开始')
    fireEvent.click(screen.getByRole('button', { name: '空间' }))
    fireEvent.click(await screen.findByRole('button', { name: /日报/ }))

    expect(await screen.findByRole('heading', { name: '周报' })).toBeTruthy()
    fireEvent.click(await screen.findByRole('button', { name: /weekly\.md/ }))

    expect(await screen.findByText(/本周周报/)).toBeTruthy()
    expect(screen.getByText('只读；修改由助理或 Studio 完成')).toBeTruthy()
  })
})
