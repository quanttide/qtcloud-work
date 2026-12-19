import type { Tab } from '../routes'

const TABS: { key: Tab; label: string }[] = [
  { key: 'assistant', label: '助理' },
  { key: 'space', label: '空间' },
  { key: 'me', label: '我的' },
]

type Props = {
  active: Tab
  onSwitch: (tab: Tab) => void
}

export function BottomNav({ active, onSwitch }: Props) {
  return (
    <nav className="bottomNav" aria-label="一级导航">
      {TABS.map((tab) => (
        <button
          key={tab.key}
          type="button"
          className={tab.key === active ? 'bottomNavItem bottomNavItem--active' : 'bottomNavItem'}
          aria-current={tab.key === active ? 'page' : undefined}
          onClick={() => onSwitch(tab.key)}
        >
          {tab.label}
        </button>
      ))}
    </nav>
  )
}
