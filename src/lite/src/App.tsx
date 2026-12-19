import { useState } from 'react'
import type { Tab, Route } from './routes'
import { isTab } from './routes'
import { BottomNav } from './components/BottomNav'
import { AssistantPage } from './pages/AssistantPage'
import { ConversationPage } from './pages/ConversationPage'
import { OutcomePage } from './pages/OutcomePage'
import { SpacePage } from './pages/SpacePage'
import { NewWorkspacePage } from './pages/NewWorkspacePage'
import { WorkspacePage } from './pages/WorkspacePage'
import { ArtifactPage } from './pages/ArtifactPage'
import { MePage } from './pages/MePage'
import { AboutPage } from './pages/AboutPage'
import { ConnectionPage } from './pages/ConnectionPage'

export default function App() {
  const [stack, setStack] = useState<Route[]>([{ name: 'assistant' }])
  const route = stack[stack.length - 1]

  const navigate = (next: Route) => setStack((prev) => [...prev, next])
  const back = () =>
    setStack((prev) => (prev.length > 1 ? prev.slice(0, -1) : prev))
  const switchTab = (tab: Tab) => setStack([{ name: tab }])

  const openConversationFromAssistant = (conversationId: string, workspace?: string) =>
    setStack([
      { name: 'assistant' },
      { name: 'conversation', conversationId, initialWorkspace: workspace },
    ])
  const openConversation = (conversationId: string) =>
    navigate({ name: 'conversation', conversationId })
  const openWorkspace = (workspace: string) => navigate({ name: 'workspace', workspace })
  const openArtifact = (
    workspace: string,
    category: string,
    artifact: string,
    updatedAt?: string,
    workspaceTitle?: string,
  ) =>
    navigate({
      name: 'artifact',
      workspace,
      category,
      artifact,
      updatedAt,
      workspaceTitle,
    })
  const openOutcome = (conversationId: string, workspace: string) =>
    navigate({ name: 'outcome', conversationId, workspace })
  const openConnection = () => navigate({ name: 'connection' })

  let page
  switch (route.name) {
    case 'assistant':
      page = (
        <AssistantPage
          onOpenConversation={openConversation}
          onOpenConnection={openConnection}
        />
      )
      break
    case 'conversation':
      page = (
        <ConversationPage
          key={`${route.conversationId}:${route.initialWorkspace ?? ''}`}
          conversationId={route.conversationId}
          initialWorkspace={route.initialWorkspace}
          onBack={back}
          onDeleted={() => setStack([{ name: 'assistant' }])}
          onOpenOutcome={openOutcome}
          onOpenConnection={openConnection}
        />
      )
      break
    case 'outcome':
      page = (
        <OutcomePage
          key={`${route.conversationId}:${route.workspace}`}
          conversationId={route.conversationId}
          workspace={route.workspace}
          onBack={back}
          onOpenWorkspace={openWorkspace}
          onOpenArtifact={(workspace, category, artifact, workspaceTitle) =>
            openArtifact(workspace, category, artifact, undefined, workspaceTitle)
          }
          onOpenConnection={openConnection}
        />
      )
      break
    case 'space':
      page = (
        <SpacePage
          onOpenWorkspace={openWorkspace}
          onNewWorkspace={() => navigate({ name: 'new-workspace' })}
          onOpenConnection={openConnection}
        />
      )
      break
    case 'new-workspace':
      page = (
        <NewWorkspacePage
          onBack={back}
          onCreated={(workspace) =>
            setStack([{ name: 'space' }, { name: 'workspace', workspace }])
          }
          onOpenConnection={openConnection}
        />
      )
      break
    case 'workspace':
      page = (
        <WorkspacePage
          key={route.workspace}
          workspaceName={route.workspace}
          onBack={back}
          onOpenConversation={openConversationFromAssistant}
          onOpenArtifact={openArtifact}
          onOpenConnection={openConnection}
        />
      )
      break
    case 'artifact':
      page = (
        <ArtifactPage
          key={`${route.workspace}:${route.category}:${route.artifact}`}
          workspace={route.workspace}
          category={route.category}
          artifact={route.artifact}
          updatedAt={route.updatedAt}
          workspaceTitle={route.workspaceTitle}
          onBack={back}
          onOpenConnection={openConnection}
        />
      )
      break
    case 'me':
      page = (
        <MePage
          onOpenAbout={() => navigate({ name: 'about' })}
          onOpenConnection={openConnection}
        />
      )
      break
    case 'about':
      page = <AboutPage onBack={back} />
      break
    case 'connection':
      page = <ConnectionPage onBack={back} />
      break
  }

  return (
    <div className="app">
      <main className="appMain">{page}</main>
      {isTab(route) ? <BottomNav active={route.name} onSwitch={switchTab} /> : null}
    </div>
  )
}
