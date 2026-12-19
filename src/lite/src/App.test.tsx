import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import App from './App'
import { architecture } from './models/architecture'

const target = architecture('work')!
const diagram = target.diagrams[0]

describe('办公云 Lite（分层，不画线）', () => {
  it('一张图，节点数与数据一致，一条线也没有', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('svg[role="img"]').length).toBe(1)
    expect(container.querySelectorAll('.node').length).toBe(diagram.nodes.length)
    expect(container.querySelectorAll('svg path').length).toBe(0)
  })

  it('办公云只有一条产品线，不画虚线分区', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('.groupBox').length).toBe(0)
  })

  it('同一层的端位排成一行并列，不折行', () => {
    const { container } = render(<App />)
    const ids = ['cli', 'studio', 'lite']
    const ys = ids.map((id) =>
      Number(container.querySelector(`[data-id="${id}"]`)?.getAttribute('y')),
    )
    expect(new Set(ys).size, '调用方层三个端位应同一行').toBe(1)
  })

  it('层名都在，顺序与数据一致', () => {
    const { container } = render(<App />)
    const labels = Array.from(container.querySelectorAll('.bandLabel')).map((node) => node.textContent)
    expect(labels).toEqual(diagram.columns.map((column) => column.label))
  })

  it('除图之外没有别的文字，零按钮零链接', () => {
    const { container } = render(<App />)
    expect(container.querySelectorAll('h1, h2, h3, p, ul, ol, footer, header').length).toBe(0)
    expect(container.querySelectorAll('button').length).toBe(0)
    expect(container.querySelectorAll('a').length).toBe(0)
  })

  it('每个节点都上屏一句通俗解释', () => {
    const { container } = render(<App />)
    const details = Array.from(container.querySelectorAll('.nodeDetail')).map((node) => node.textContent)
    const expected = diagram.nodes.map((node) => node.detail)
    expect(details).toEqual(expected)
    for (const text of details) expect(text?.trim().length).toBeGreaterThan(0)
  })

  it('域名与接口只进悬停，不占正行', () => {
    const { container } = render(<App />)
    const titles = Array.from(container.querySelectorAll('svg title')).map((node) => node.textContent)
    expect(titles).toEqual(diagram.nodes.map((node) => node.meta))
    const onCanvas = Array.from(container.querySelectorAll('.nodeName, .nodeEn, .nodeDetail'))
      .map((node) => node.textContent)
      .join(' ')
    expect(onCanvas).not.toContain('.com')
    expect(onCanvas).not.toContain('/workspaces')
  })
})
