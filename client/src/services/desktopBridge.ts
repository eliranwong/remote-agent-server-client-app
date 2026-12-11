export interface DesktopUpdateStatus {
  state: 'available' | 'current' | 'recorded' | 'skipped' | 'offline' | 'unsupported'
  sha?: string
}

interface WailsAppBinding {
  GetPlatform?: () => Promise<string>
  CheckAppUpdate?: () => Promise<DesktopUpdateStatus>
  ApplyAppUpdate?: () => Promise<string>
}

function getWailsApp(): WailsAppBinding | null {
  if (typeof window === 'undefined') return null
  const app = (window as any).go?.main?.App as WailsAppBinding | undefined
  if (!app || typeof app.CheckAppUpdate !== 'function') return null
  return app
}

export function isDesktopApp(): boolean {
  return getWailsApp() !== null
}

export async function checkDesktopAppUpdate(): Promise<DesktopUpdateStatus> {
  const app = getWailsApp()
  if (!app?.CheckAppUpdate) {
    return { state: 'unsupported' }
  }
  try {
    const res = await app.CheckAppUpdate()
    return res || { state: 'offline' }
  } catch {
    return { state: 'offline' }
  }
}

export async function applyDesktopAppUpdate(): Promise<string> {
  const app = getWailsApp()
  if (!app?.ApplyAppUpdate) {
    return 'Desktop updater is not available in this environment.'
  }
  try {
    return (await app.ApplyAppUpdate()) || ''
  } catch (err: any) {
    return err?.message || 'Update failed'
  }
}

export function openExternalURL(url: string): void {
  if (typeof window === 'undefined') return
  const wailsRuntime = (window as any).runtime
  if (wailsRuntime && typeof wailsRuntime.BrowserOpenURL === 'function') {
    wailsRuntime.BrowserOpenURL(url)
    return
  }
  window.open(url, '_blank', 'noopener,noreferrer')
}
