import type { CapacitorConfig } from '@capacitor/cli'

const config: CapacitorConfig = {
  appId: 'dev.remoteagent.client',
  appName: 'Remote Agent',
  webDir: 'dist',
  server: {
    androidScheme: 'http',
    cleartext: true,
  },
  ios: {
    contentInset: 'automatic',
  },
}

export default config
