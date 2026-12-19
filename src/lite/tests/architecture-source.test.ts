import { existsSync, readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'
import { architecture } from '../src/models/architecture'

/**
 * 事实不改写：图上写的基址、路由、域名、函数与桶名都要能在本仓源文件里逐字找到。
 * 事实全部来自本仓三个端位（cli / provider / studio）与 manifests、workflows，跨仓依赖为零，
 * 所以这里不设 describe.skipIf——整组必须真跑过。
 */
const APP_ROOT = resolve(process.cwd(), '../..')

function read(relative: string): string {
  return readFileSync(resolve(APP_ROOT, relative), 'utf8')
}

const cliHealth = read('src/cli/src/health.rs')
const studioDispatch = read('src/studio/lib/repositories/local/dispatch.dart')
const providerReadme = read('src/provider/README.md')
const terraformReadme = read('manifests/terraform/README.md')
const terraformVariables = read('manifests/terraform/variables.tf')
const releaseStudio = read('.github/workflows/release-studio.yml')
const deployLite = read('.github/workflows/deploy-lite.yml')

describe('系统构成与 qtcloud-work 仓一致', () => {
  it('网关前缀来自命令行工具与工作台两份源码', () => {
    for (const source of [cliHealth, studioDispatch]) {
      expect(source).toContain('api.quanttide.com/qtcloud-work')
    }
  })

  it('服务端路由与令牌头来自 provider README', () => {
    for (const token of ['/workspaces', '/workspaces/{workspace}/categories', '/chat', 'X-Qtcloud-Work-Token']) {
      expect(providerReadme, token).toContain(token)
    }
  })

  it('背后靠谁：Agent 沙箱来自 provider README 与部署选型', () => {
    expect(providerReadme).toContain('qtcloud-pi')
    expect(terraformReadme).toContain('qtcloud-pi')
  })

  it('FC 函数名与桶名来自部署选型', () => {
    expect(terraformReadme).toContain('qtcloud-work-prod')
    expect(terraformReadme).toContain('qtcloud-work-provider')
  })

  it('工作台域名来自它的发布工作流', () => {
    expect(releaseStudio).toContain('work.cloud.quanttide.com')
    expect(releaseStudio).toContain('qtcloud-work-studio')
  })

  it('本站域名与桶名来自 deploy-lite.yml 与 terraform 变量', () => {
    expect(deployLite).toContain('lite.work.cloud.quanttide.com')
    expect(deployLite).toContain('qtcloud-work-lite')
    expect(terraformVariables).toContain('lite.work.cloud.quanttide.com')
    expect(terraformVariables).toContain('qtcloud-work-lite')
  })

  it('构成图登记的是办公云这一条产品线，六个节点齐全', () => {
    const diagram = architecture('work')!.diagrams[0]
    expect(diagram.groups ?? []).toHaveLength(0)
    expect(diagram.nodes.map((node) => node.id)).toEqual([
      'cli',
      'studio',
      'lite',
      'gateway',
      'provider',
      'pi',
    ])
  })

  it('本站（Lite）的桶与域名在工作流里成对出现', () => {
    expect(existsSync(resolve(APP_ROOT, 'manifests/terraform/lite.tf'))).toBe(true)
    expect(read('manifests/terraform/lite.tf')).toContain('lite.work.cloud')
  })
})
