import { useState } from 'react'
import { healthz, loadConfig, saveConfig } from '../api/client'
import { PageHeader } from '../components/PageHeader'

type Props = {
  onBack: () => void
}

type HealthState = 'idle' | 'checking' | 'normal' | 'abnormal'

const HEALTH_LABEL: Record<HealthState, string> = {
  idle: '',
  checking: '正在检查……',
  normal: '连接正常',
  abnormal: '连接异常',
}

export function ConnectionPage({ onBack }: Props) {
  const [initial] = useState(() => loadConfig())
  const [baseUrl, setBaseUrl] = useState(initial.baseUrl)
  const [token, setToken] = useState(initial.token)
  const [showToken, setShowToken] = useState(false)
  const [saved, setSaved] = useState(false)
  const [formError, setFormError] = useState('')
  const [health, setHealth] = useState<HealthState>('idle')

  const handleSave = () => {
    const trimmedBase = baseUrl.trim()
    if (!/^https?:\/\//.test(trimmedBase)) {
      setFormError('服务地址需以 http:// 或 https:// 开头')
      setSaved(false)
      return
    }
    setFormError('')
    saveConfig({ baseUrl: trimmedBase, token })
    setBaseUrl(trimmedBase)
    setToken(token.trim())
    setSaved(true)
    setHealth('idle')
  }

  const handleCheck = async () => {
    setHealth('checking')
    try {
      const result = await healthz(baseUrl)
      setHealth(result.status === 'ok' ? 'normal' : 'abnormal')
    } catch {
      setHealth('abnormal')
    }
  }

  return (
    <section className="page">
      <PageHeader
        title="服务连接"
        onBack={onBack}
        right={
          <button type="button" className="primaryButton" onClick={handleSave}>
            保存
          </button>
        }
      />

      {formError ? (
        <div className="errorNotice" role="alert">
          <p>{formError}</p>
        </div>
      ) : null}
      {saved ? <p className="successText">已保存</p> : null}

      <div className="field">
        <label htmlFor="service-base-url">服务地址</label>
        <input
          id="service-base-url"
          value={baseUrl}
          onChange={(event) => {
            setBaseUrl(event.target.value)
            setSaved(false)
            setFormError('')
          }}
          placeholder="https://api.quanttide.com/qtcloud-work"
        />
      </div>

      <div className="field">
        <label htmlFor="service-token">访问令牌</label>
        <div className="inputRow">
          <input
            id="service-token"
            type={showToken ? 'text' : 'password'}
            value={token}
            onChange={(event) => {
              setToken(event.target.value)
              setSaved(false)
            }}
            autoComplete="off"
          />
          <button
            type="button"
            className="secondaryButton"
            onClick={() => setShowToken((shown) => !shown)}
          >
            {showToken ? '隐藏' : '显示'}
          </button>
        </div>
      </div>

      <section className="card">
        <p className="muted">仅在连接配置异常时引导；服务地址与令牌通常由管理员提供。</p>
        <div className="actionRow">
          <button
            type="button"
            className="secondaryButton"
            onClick={() => void handleCheck()}
            disabled={health === 'checking'}
          >
            诊断连接
          </button>
          {health !== 'idle' ? <span className="healthText">{HEALTH_LABEL[health]}</span> : null}
        </div>
      </section>
    </section>
  )
}
