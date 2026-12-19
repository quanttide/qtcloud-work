import { describe, expect, it } from 'vitest'
import { architecture, nodesIn } from './architecture'

const target = architecture('work')!

describe('架构图契约（分层，不画线）', () => {
  it('只有一张图，四层，层序即依赖方向', () => {
    expect(target.system).toBe('work')
    expect(target.diagrams.map((diagram) => diagram.id)).toEqual(['work'])
    const diagram = target.diagrams[0]
    expect(diagram.columns.map((column) => column.key)).toEqual([
      'clients',
      'entry',
      'core',
      'platform',
    ])
  })

  it('办公云只有一条产品线，调用方层不分虚线区', () => {
    const diagram = target.diagrams[0]
    expect(diagram.groups ?? []).toHaveLength(0)
  })

  it('每层都有节点，id 不重复，节点的列都在 columns 里', () => {
    const diagram = target.diagrams[0]
    const keys = new Set(diagram.columns.map((column) => column.key))
    const ids = diagram.nodes.map((node) => node.id)
    expect(new Set(ids).size).toBe(ids.length)
    for (const node of diagram.nodes) {
      expect(keys.has(node.column), `${node.id} 的列未登记`).toBe(true)
      expect(node.name.trim().length).toBeGreaterThan(0)
    }
    for (const column of diagram.columns) {
      expect(nodesIn(diagram, column.key).length).toBeGreaterThan(0)
    }
  })

  it('核心服务只有一个（办公云服务端），它背后只有 Agent 沙箱', () => {
    const diagram = target.diagrams[0]
    expect(nodesIn(diagram, 'core').map((node) => node.id)).toEqual(['provider'])
    expect(nodesIn(diagram, 'platform').map((node) => node.id)).toEqual(['pi'])
    expect(nodesIn(diagram, 'entry').map((node) => node.id)).toEqual(['gateway'])
    expect(nodesIn(diagram, 'clients').map((node) => node.id)).toEqual(['cli', 'studio', 'lite'])
  })

  it('不画存储与账号系统：桶与服务端同名，办公云这一侧只有共享令牌', () => {
    const diagram = target.diagrams[0]
    const names = diagram.nodes.map((node) => node.name).join(' ')
    expect(names).not.toContain('OSS')
    expect(names).not.toContain('身份云')
    expect(names).not.toContain('账号系统')
  })

  it('每个节点都有中文名与一句通俗解释，不写自造的组件名', () => {
    const diagram = target.diagrams[0]
    for (const node of diagram.nodes) {
      expect(node.detail?.trim(), `${node.id} 缺通俗解释`).toBeTruthy()
      expect(node.name, `${node.id} 是自造名`).not.toContain('qtcloud-x-provider')
    }
  })

  it('本站（Lite）用虚线标注，服务端用强调色', () => {
    const diagram = target.diagrams[0]
    const lite = diagram.nodes.find((node) => node.id === 'lite')!
    const provider = diagram.nodes.find((node) => node.id === 'provider')!
    expect(lite.style).toBe('dashed')
    expect(provider.style).toBe('accent')
  })
})
