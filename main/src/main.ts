import { app, BrowserWindow, ipcMain, shell } from 'electron'
import path from 'path'
import { MainUpdater, createDefaultUpdater } from './updater'

let mainWindow: BrowserWindow | null = null
let mainUpdater: MainUpdater | null = null

const isDev = process.env.NODE_ENV === 'development'

const createWindow = () => {
  mainWindow = new BrowserWindow({
    width: 1200,
    height: 800,
    minWidth: 800,
    minHeight: 600,
    webPreferences: {
      preload: path.join(__dirname, 'preload.js'),
      nodeIntegration: false,
      contextIsolation: true,
    },
    titleBarStyle: 'default',
    show: false,
  })

  const startUrl = isDev
    ? 'http://localhost:3000'
    : `file://${path.join(__dirname, '../react/index.html')}`

  mainWindow.loadURL(startUrl)

  mainWindow.once('ready-to-show', () => {
    mainWindow?.show()
  })

  if (isDev) {
    mainWindow.webContents.openDevTools()
  }

  mainWindow.on('closed', () => {
    mainWindow = null
  })

  mainWindow.webContents.setWindowOpenHandler(({ url }) => {
    shell.openExternal(url)
    return { action: 'deny' }
  })
}

app.whenReady().then(() => {
  // 初始化更新器
  mainUpdater = createDefaultUpdater()
  mainUpdater.initialize()

  createWindow()
})

app.on('window-all-closed', () => {
  if (process.platform !== 'darwin') {
    app.quit()
  }
})

app.on('activate', () => {
  if (BrowserWindow.getAllWindows().length === 0) {
    createWindow()
  }
})

// IPC handlers for device management
ipcMain.handle('get-devices', async () => {
  // This will be implemented in the connection management module
  return []
})

ipcMain.handle('connect-device', async (event, deviceId: string) => {
  // This will be implemented in the connection management module
  return { success: true, deviceId }
})

ipcMain.handle('disconnect-device', async (event, deviceId: string) => {
  // This will be implemented in the connection management module
  return { success: true, deviceId }
})

ipcMain.handle('send-command', async (event, deviceId: string, command: string) => {
  // This will be implemented in the connection management module
  return { success: true, deviceId, command }
})

// IPC handlers for update management
ipcMain.handle('check-for-update', async () => {
  if (!mainUpdater) return null
  return await mainUpdater.checkForUpdate()
})

ipcMain.handle('download-update', async (event, updateInfo: any) => {
  if (!mainUpdater) return null
  return await mainUpdater.downloadUpdate(updateInfo)
})

ipcMain.handle('install-update', async (event, filePath: string) => {
  if (!mainUpdater) return false
  return await mainUpdater.installUpdate(filePath)
})

ipcMain.handle('get-update-status', async () => {
  if (!mainUpdater) return null
  return mainUpdater.getStatus()
})

// Update event listeners
app.on('before-quit', () => {
  if (mainUpdater) {
    mainUpdater.destroy()
  }
})