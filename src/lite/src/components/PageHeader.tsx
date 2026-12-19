import type { ReactNode } from 'react'

type Props = {
  title: string
  onBack?: () => void
  right?: ReactNode
  subtitle?: string
}

export function PageHeader({ title, onBack, right, subtitle }: Props) {
  return (
    <header className="pageHeader">
      <div className="pageHeaderMain">
        {onBack ? (
          <button type="button" className="backButton" onClick={onBack} aria-label="返回">
            ‹ 返回
          </button>
        ) : null}
        <h1>{title}</h1>
      </div>
      {right ? <div className="pageHeaderRight">{right}</div> : null}
      {subtitle ? <p className="pageSubtitle">{subtitle}</p> : null}
    </header>
  )
}
