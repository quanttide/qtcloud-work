import { PageHeader } from '../components/PageHeader'

type Props = {
  onOpenAbout: () => void
  onOpenConnection: () => void
}

export function MePage({ onOpenAbout, onOpenConnection }: Props) {
  return (
    <section className="page">
      <PageHeader title="我的" />
      <section className="menuGroup">
        <h2>应用</h2>
        <button type="button" className="menuRow" onClick={onOpenAbout}>
          <span>关于 Lite</span>
          <span className="menuChevron">›</span>
        </button>
      </section>
      <section className="menuGroup">
        <h2>高级设置</h2>
        <button type="button" className="menuRow" onClick={onOpenConnection}>
          <span>服务连接</span>
          <span className="menuChevron">›</span>
        </button>
      </section>
    </section>
  )
}
