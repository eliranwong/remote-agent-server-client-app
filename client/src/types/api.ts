export interface ServerProfile {
  id: string
  name: string
  url: string
  token: string
}

export interface AgentBackend {
  id: string
  label: string
  available: boolean
}

export interface AgentPersona {
  name: string
  description: string
}

export interface AgentCatalog {
  backend: string
  personas: AgentPersona[]
  skills: string[]
  commands: string[]
}

export interface WorkspaceSummary {
  id: string
  name: string
  description?: string
  icon: string
  color: string
  defaultBackend?: string
  readOnly: boolean
  wildcardRoots: boolean
  roots: string[]
}

export interface ServerInfo {
  name: string
  version: string
  backends: AgentBackend[]
  workspaces: WorkspaceSummary[]
}

export interface ServerRuntimeState {
  status: 'idle' | 'connecting' | 'online' | 'error'
  error?: string
  info?: ServerInfo
  lastChecked?: number
}

export interface TreeNode {
  id: string
  label: string
  dir?: boolean
  readOnly?: boolean
  size?: number
  modTime?: number
  children?: TreeNode[]
}

export interface TreeResponse {
  workspaceId: string
  readOnly: boolean
  wildcard: boolean
  roots: string[]
  nodes: TreeNode[]
}

export interface FileDoc {
  path: string
  name: string
  kind: 'markdown' | 'json' | 'csv' | 'code' | 'text' | 'image' | 'pdf' | 'binary'
  language?: string
  mimeType?: string
  text?: string
  dataUrl?: string
  size: number
  modTime: number
  readOnly: boolean
}

export interface ChatMessage {
  id: string
  role: 'user' | 'assistant'
  content: string
  thinking?: string
  toolStatus?: string
  tools?: string[]
  toolOutputs?: string[]
  logs?: string
  error?: string
  backend?: string
  persona?: string
  skill?: string
  timestamp: number
  streaming?: boolean
}

export interface WorkspacePreferences {
  backend: string
  persona: string
  skill: string
  pinnedFolders: string[]
  hiddenFolders: string[]
  expandedFolders: string[]
}

export interface WorkspaceTab {
  id: string
  title: string
  customTitle?: boolean
  serverId: string
  workspaceId: string
  backend: string
  persona: string
  skill: string
  messages: ChatMessage[]
  streaming: boolean
  hasUnread: boolean
  activeFile: FileDoc | null
  fileLoading: boolean
  fileError: string
  dirtyEditor: boolean
  readerMaximized: boolean
  mobileTab: 'chat' | 'file'
}

export interface StreamEventPayload {
  workspaceId: string
  tabId?: string
  streamId: string
  kind: 'text' | 'replace_text' | 'thinking' | 'replace_thinking' | 'tool' | 'tool_output' | 'log' | 'error' | 'done'
  content: string
}
