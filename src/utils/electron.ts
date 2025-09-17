// Electron API interface
export interface ElectronAPI {
  getDevices: () => Promise<any[]>
  connectDevice: (deviceId: string) => Promise<{ success: boolean; deviceId: string }>
  disconnectDevice: (deviceId: string) => Promise<{ success: boolean; deviceId: string }>
  sendCommand: (deviceId: string, command: string) => Promise<{ success: boolean; deviceId: string; command: string }>
}

// Check if we're running in Electron
export const isElectron = (): boolean => {
  return window.electronAPI !== undefined
}

// Get Electron API
export const getElectronAPI = (): ElectronAPI | null => {
  if (isElectron()) {
    return window.electronAPI
  }
  return null
}