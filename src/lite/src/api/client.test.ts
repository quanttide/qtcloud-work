import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError, describeError, sendMessage } from './client'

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
    body: { getReader: () => reader },
    json: async () => {
      throw new Error('not json')
    },
    text: async () => '',
  } as unknown as Response
}

afterEach(() => {
  vi.unstubAllGlobals()
  window.localStorage.clear()
})

describe('sendMessage', () => {
  it('跨块解析 SSE，只把 token 交给回调，内部事件合并为活动状态', async () => {
    const chunks = [
      'event: thinking\ndata: {"thinking":"想',
      '一下"}\n\nevent: tool_start\ndata: {"name":"read"}\n\nevent: token\ndata: {"text":"你"}\n\n',
      'event: token\ndata: {"delta":"好"}\n\nevent: done\ndata: {}\n\n',
    ]
    const fetchMock = vi.fn(async () => sseResponse(chunks))
    vi.stubGlobal('fetch', fetchMock)
    const tokens: string[] = []
    let activities = 0
    const reply = await sendMessage('c1', '你好', 'daily', {
      onToken: (text) => tokens.push(text),
      onActivity: () => {
        activities += 1
      },
    })

    expect(reply).toBe('你好')
    expect(tokens.join('')).toBe('你好')
    expect(activities).toBe(2)
    const [, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit]
    expect(JSON.parse(String(init.body))).toEqual({ message: '你好', workspace: 'daily' })
  })

  it('流内 error 事件按错误抛出', async () => {
    const fetchMock = vi.fn(async () =>
      sseResponse(['event: error\ndata: {"message":"上游挂了"}\n\n']),
    )
    vi.stubGlobal('fetch', fetchMock)

    await expect(sendMessage('c1', '你好', undefined)).rejects.toThrow('上游挂了')
  })
})

describe('describeError', () => {
  it('把技术错误换成用户能理解的提示', () => {
    expect(describeError(new ApiError(403, 'forbidden', '令牌无效'), 'assistant')).toEqual({
      message: '连接配置需要更新，去「高级设置 > 服务连接」',
      needsConnection: true,
    })
    expect(describeError(new ApiError(409, 'conflict', '已存在'), 'workspace-create')).toEqual({
      message: '这个名字已经用过，换一个',
    })
    expect(describeError(new ApiError(413, 'payload_too_large', '过大'), 'writeback')).toEqual({
      message: '内容太大，暂时无法写回，请到 Studio 处理',
    })
    expect(describeError(new ApiError(404, 'not_found', '过期'), 'message')).toEqual({
      message: '这次会话已过期，请重新发送消息',
    })
  })
})
