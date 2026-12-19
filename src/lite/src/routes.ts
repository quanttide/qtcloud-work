export type Tab = 'assistant' | 'space' | 'me'

export type Route =
  | { name: Tab }
  | { name: 'conversation'; conversationId: string; initialWorkspace?: string }
  | { name: 'outcome'; conversationId: string; workspace: string }
  | { name: 'new-workspace' }
  | { name: 'workspace'; workspace: string }
  | {
      name: 'artifact'
      workspace: string
      category: string
      artifact: string
      updatedAt?: string
      workspaceTitle?: string
    }
  | { name: 'about' }
  | { name: 'connection' }

export function isTab(route: Route): route is { name: Tab } {
  return route.name === 'assistant' || route.name === 'space' || route.name === 'me'
}
