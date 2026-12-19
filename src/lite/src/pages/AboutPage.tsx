import { version } from '../../package.json'
import { PageHeader } from '../components/PageHeader'

type Props = {
  onBack: () => void
}

export function AboutPage({ onBack }: Props) {
  return (
    <section className="page">
      <PageHeader title="关于 Lite" onBack={onBack} />
      <section className="card">
        <p>Lite 版本：{version}</p>
        <p className="muted">办公云轻量使用入口</p>
      </section>
    </section>
  )
}
