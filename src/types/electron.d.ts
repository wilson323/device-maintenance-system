import { ElectronAPI } from '../utils/electron'

declare global {
  interface Window {
    electronAPI: ElectronAPI
  }
}

export {}