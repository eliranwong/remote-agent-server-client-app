import type {
  AgentBackend,
  AgentCatalog,
  FileDoc,
  ServerInfo,
  ServerProfile,
  StreamEventPayload,
  TreeResponse,
} from '../types/api'

export class FileConflictError extends Error {
  serverModTime: number
  constructor(message: string, serverModTime: number) {
    super(message)
    this.name = 'FileConflictError'
    this.serverModTime = serverModTime
  }
}

function normalizeBaseURL(url: string): string {
  return url.trim().replace(/\/+$/, '')
}

function authHeaders(token: string, json = false): Record<string, string> {
  const headers: Record<string, string> = {}
  if (json) headers['Content-Type'] = 'application/json'
  const t = token.trim()
  if (t) headers['Authorization'] = `Bearer ${t}`
  return headers
}

async function fetchJSON<T>(
  server: ServerProfile,
  path: string,
  init: RequestInit = {},
  timeoutMs = 15000
): Promise<T> {
  const base = normalizeBaseURL(server.url)
  const controller = new AbortController()
  const timer = timeoutMs > 0 ? window.setTimeout(() => controller.abort(), timeoutMs) : undefined
  try {
    const resp = await fetch(`${base}${path}`, {
      ...init,
      headers: {
        ...authHeaders(server.token, Boolean(init.body)),
        ...(init.headers as Record<string, string> | undefined),
      },
      signal: init.signal || controller.signal,
    })
    const text = await resp.text()
    let data: any = null
    try {
      data = text ? JSON.parse(text) : null
    } catch {
      throw new Error(`Invalid response (${resp.status}): ${text.slice(0, 160)}`)
    }
    if (resp.status === 409) {
      throw new FileConflictError(data?.error || 'File was modified on the server', Number(data?.modTime || 0))
    }
    if (!resp.ok) {
      throw new Error(data?.error || `HTTP ${resp.status}`)
    }
    if (data && typeof data === 'object' && 'error' in data && data.error && !('ok' in data && data.ok)) {
      throw new Error(String(data.error))
    }
    return data as T
  } finally {
    if (timer !== undefined) window.clearTimeout(timer)
  }
}

export function buildRawFileURL(server: ServerProfile, workspaceId: string, relPath: string, download = false): string {
  const base = normalizeBaseURL(server.url)
  const params = new URLSearchParams({ path: relPath })
  if (download) params.set('download', '1')
  if (server.token.trim()) params.set('token', server.token.trim())
  return `${base}/api/workspaces/${encodeURIComponent(workspaceId)}/raw?${params.toString()}`
}

export function buildEventsWSURL(server: ServerProfile): string {
  const base = normalizeBaseURL(server.url)
  const u = new URL(base)
  u.protocol = u.protocol === 'https:' ? 'wss:' : 'ws:'
  u.pathname = `${u.pathname.replace(/\/+$/, '')}/events`
  if (server.token.trim()) {
    u.searchParams.set('token', server.token.trim())
  }
  return u.toString()
}

export async function checkHealth(server: ServerProfile): Promise<{ ok: boolean; name: string; version: string; authRequired: boolean }> {
  return fetchJSON(server, '/health', { method: 'GET' }, 8000)
}

export async function getServerInfo(server: ServerProfile): Promise<ServerInfo> {
  return fetchJSON<ServerInfo>(server, '/api/server', { method: 'GET' }, 10000)
}

export async function getBackends(server: ServerProfile, workspaceId: string): Promise<AgentBackend[]> {
  return fetchJSON<AgentBackend[]>(server, `/api/workspaces/${encodeURIComponent(workspaceId)}/backends`, { method: 'GET' })
}

export async function getCatalog(server: ServerProfile, workspaceId: string, backend: string): Promise<AgentCatalog> {
  const q = backend ? `?backend=${encodeURIComponent(backend)}` : ''
  return fetchJSON<AgentCatalog>(server, `/api/workspaces/${encodeURIComponent(workspaceId)}/catalog${q}`, { method: 'GET' })
}

export async function listWorkspaceFiles(server: ServerProfile, workspaceId: string): Promise<TreeResponse> {
  return fetchJSON<TreeResponse>(server, `/api/workspaces/${encodeURIComponent(workspaceId)}/files`, { method: 'GET' }, 20000)
}

export async function readWorkspaceFile(server: ServerProfile, workspaceId: string, relPath: string): Promise<FileDoc> {
  const q = new URLSearchParams({ path: relPath }).toString()
  return fetchJSON<FileDoc>(server, `/api/workspaces/${encodeURIComponent(workspaceId)}/file?${q}`, { method: 'GET' }, 20000)
}

export async function saveWorkspaceFile(
  server: ServerProfile,
  workspaceId: string,
  relPath: string,
  content: string,
  expectedModTime = 0
): Promise<{ ok: boolean; path: string; modTime: number }> {
  return fetchJSON(server, `/api/workspaces/${encodeURIComponent(workspaceId)}/file`, {
    method: 'PUT',
    body: JSON.stringify({ path: relPath, content, expectedModTime }),
  })
}

export async function renameWorkspaceFile(server: ServerProfile, workspaceId: string, oldPath: string, newPath: string): Promise<{ ok: boolean; path: string }> {
  return fetchJSON(server, `/api/workspaces/${encodeURIComponent(workspaceId)}/file/rename`, {
    method: 'POST',
    body: JSON.stringify({ oldPath, newPath }),
  })
}

export async function deleteWorkspaceFile(server: ServerProfile, workspaceId: string, relPath: string): Promise<{ ok: boolean }> {
  const q = new URLSearchParams({ path: relPath }).toString()
  return fetchJSON(server, `/api/workspaces/${encodeURIComponent(workspaceId)}/file?${q}`, {
    method: 'DELETE',
  })
}

export async function cancelWorkspaceChat(server: ServerProfile, workspaceId: string, tabId: string): Promise<void> {
  await fetchJSON(server, `/api/workspaces/${encodeURIComponent(workspaceId)}/chat/cancel`, {
    method: 'POST',
    body: JSON.stringify({ tabId }),
  })
}

export async function clearWorkspaceSession(server: ServerProfile, workspaceId: string, tabId: string, backend: string): Promise<void> {
  await fetchJSON(server, `/api/workspaces/${encodeURIComponent(workspaceId)}/chat/clear`, {
    method: 'POST',
    body: JSON.stringify({ tabId, backend }),
  })
}

/**
 * Opens a WebSocket for the turn, triggers POST /chat/stream with tabId, and routes live events
 * until a "done" event arrives or the AbortSignal fires.
 */
export async function streamWorkspaceChat(
  server: ServerProfile,
  workspaceId: string,
  params: { streamId: string; tabId: string; backend: string; prompt: string; persona: string; skill: string },
  onEvent: (ev: StreamEventPayload) => void,
  signal?: AbortSignal
): Promise<void> {
  const wsUrl = buildEventsWSURL(server)
  let sawDone = false

  const ws = await new Promise<WebSocket>((resolve, reject) => {
    const socket = new WebSocket(wsUrl)
    const timer = window.setTimeout(() => {
      socket.close()
      reject(new Error('WebSocket connection timed out'))
    }, 10000)
    socket.onopen = () => {
      window.clearTimeout(timer)
      resolve(socket)
    }
    socket.onerror = () => {
      window.clearTimeout(timer)
      reject(new Error('Failed to connect to server WebSocket'))
    }
  })

  const onAbort = () => {
    try {
      ws.close()
    } catch {
      // ignore
    }
  }
  signal?.addEventListener('abort', onAbort, { once: true })

  const donePromise = new Promise<void>((resolve) => {
    ws.onmessage = (msg) => {
      try {
        const envelope = JSON.parse(String(msg.data))
        if (envelope?.event !== 'workspace:event') return
        const ev = envelope.payload as StreamEventPayload
        if (!ev || ev.streamId !== params.streamId) return
        if (ev.kind === 'done') {
          sawDone = true
          onEvent(ev)
          resolve()
          return
        }
        onEvent(ev)
      } catch {
        // Ignore malformed frames
      }
    }
    ws.onclose = () => resolve()
    ws.onerror = () => resolve()
  })

  try {
    const resp = await fetch(
      `${normalizeBaseURL(server.url)}/api/workspaces/${encodeURIComponent(workspaceId)}/chat/stream`,
      {
        method: 'POST',
        headers: authHeaders(server.token, true),
        body: JSON.stringify(params),
        signal,
      }
    )
    const text = await resp.text()
    let data: any = null
    try {
      data = text ? JSON.parse(text) : null
    } catch {
      // ignore
    }
    if (!resp.ok) {
      throw new Error(data?.error || `HTTP ${resp.status}`)
    }
    await Promise.race([
      donePromise,
      new Promise((r) => window.setTimeout(r, 1500)),
    ])
    if (!sawDone) {
      onEvent({
        workspaceId,
        tabId: params.tabId,
        streamId: params.streamId,
        kind: 'done',
        content: data?.error || '',
      })
    }
  } catch (err: any) {
    if (err?.name === 'AbortError') {
      return
    }
    throw err
  } finally {
    signal?.removeEventListener('abort', onAbort)
    try {
      ws.close()
    } catch {
      // ignore
    }
  }
}

export function parsePairingURI(raw: string): { name: string; url: string; token: string } | null {
  const trimmed = raw.trim()
  if (!trimmed) return null
  try {
    const u = new URL(trimmed)
    const targetUrl = u.searchParams.get('url') || ''
    if (!targetUrl) return null
    return {
      name: u.searchParams.get('name') || new URL(targetUrl).hostname,
      url: normalizeBaseURL(targetUrl),
      token: u.searchParams.get('token') || '',
    }
  } catch {
    return null
  }
}
