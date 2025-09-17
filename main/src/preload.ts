import { contextBridge, ipcRenderer } from 'electron'

const electronAPI = {
  getDevices: () => ipcRenderer.invoke('get-devices'),
  connectDevice: (deviceId: string) => ipcRenderer.invoke('connect-device', deviceId),
  disconnectDevice: (deviceId: string) => ipcRenderer.invoke('disconnect-device', deviceId),
  sendCommand: (deviceId: string, command: string) => ipcRenderer.invoke('send-command', deviceId, command),
}

contextBridge.exposeInMainWorld('electronAPI', electronAPI)