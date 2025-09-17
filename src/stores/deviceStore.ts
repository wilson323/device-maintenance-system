import { create } from 'zustand'
import { Device, Connection, CommandExecution } from '../types'

interface DeviceStore {
  // State
  devices: Device[]
  connections: Map<string, Connection>
  selectedDevice: string | null
  isLoading: boolean
  error: string | null

  // Actions
  setDevices: (devices: Device[]) => void
  addDevice: (device: Device) => void
  updateDevice: (deviceId: string, updates: Partial<Device>) => void
  removeDevice: (deviceId: string) => void

  setConnection: (deviceId: string, connection: Connection) => void
  removeConnection: (deviceId: string) => void
  setSelectedDevice: (deviceId: string | null) => void

  addCommand: (command: CommandExecution) => void
  updateCommand: (deviceId: string, commandId: string, updates: Partial<CommandExecution>) => void

  setLoading: (loading: boolean) => void
  setError: (error: string | null) => void
  clearError: () => void

  // Connection actions
  connectDevice: (deviceId: string) => Promise<void>
  disconnectDevice: (deviceId: string) => Promise<void>
  sendCommand: (deviceId: string, command: string) => Promise<string>
}

export const useDeviceStore = create<DeviceStore>((set, get) => ({
  // Initial state
  devices: [],
  connections: new Map(),
  selectedDevice: null,
  isLoading: false,
  error: null,

  // Device management
  setDevices: (devices) => set({ devices }),

  addDevice: (device) => set((state) => ({
    devices: [...state.devices.filter(d => d.id !== device.id), device]
  })),

  updateDevice: (deviceId, updates) => set((state) => ({
    devices: state.devices.map(device =>
      device.id === deviceId ? { ...device, ...updates } : device
    )
  })),

  removeDevice: (deviceId) => set((state) => ({
    devices: state.devices.filter(d => d.id !== deviceId),
    connections: new Map(Array.from(state.connections).filter(([id]) => id !== deviceId))
  })),

  // Connection management
  setConnection: (deviceId, connection) => set((state) => {
    const newConnections = new Map(state.connections)
    newConnections.set(deviceId, connection)
    return { connections: newConnections }
  }),

  removeConnection: (deviceId) => set((state) => {
    const newConnections = new Map(state.connections)
    newConnections.delete(deviceId)
    return { connections: newConnections }
  }),

  setSelectedDevice: (deviceId) => set({ selectedDevice: deviceId }),

  // Command management
  addCommand: (command) => set((state) => {
    const connection = state.connections.get(command.deviceId)
    if (connection) {
      const updatedConnection = {
        ...connection,
        commandHistory: [...connection.commandHistory, command]
      }
      const newConnections = new Map(state.connections)
      newConnections.set(command.deviceId, updatedConnection)
      return { connections: newConnections }
    }
    return state
  }),

  updateCommand: (deviceId, commandId, updates) => set((state) => {
    const connection = state.connections.get(deviceId)
    if (connection) {
      const updatedConnection = {
        ...connection,
        commandHistory: connection.commandHistory.map(cmd =>
          cmd.id === commandId ? { ...cmd, ...updates } : cmd
        )
      }
      const newConnections = new Map(state.connections)
      newConnections.set(deviceId, updatedConnection)
      return { connections: newConnections }
    }
    return state
  }),

  // Loading and error states
  setLoading: (isLoading) => set({ isLoading }),
  setError: (error) => set({ error }),
  clearError: () => set({ error: null }),

  // Async actions
  connectDevice: async (deviceId) => {
    const { devices, updateDevice, setConnection } = get()

    try {
      updateDevice(deviceId, { status: 'connecting' })

      // Simulate connection - replace with actual WebSocket connection
      await new Promise(resolve => setTimeout(resolve, 1000))

      const device = devices.find(d => d.id === deviceId)
      if (device) {
        updateDevice(deviceId, { status: 'online' })

        const connection: Connection = {
          deviceId,
          status: 'connected',
          commandHistory: [],
          activeCommands: new Map()
        }

        setConnection(deviceId, connection)
      }
    } catch (error) {
      updateDevice(deviceId, { status: 'error' })
      throw error
    }
  },

  disconnectDevice: async (deviceId) => {
    const { updateDevice, removeConnection } = get()

    try {
      updateDevice(deviceId, { status: 'offline' })

      // Simulate disconnection
      await new Promise(resolve => setTimeout(resolve, 500))

      removeConnection(deviceId)
    } catch (error) {
      updateDevice(deviceId, { status: 'error' })
      throw error
    }
  },

  sendCommand: async (deviceId, command) => {
    const { connections, addCommand, updateCommand } = get()
    const connection = connections.get(deviceId)

    if (!connection) {
      throw new Error('Device not connected')
    }

    const commandId = `cmd_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`

    const newCommand: CommandExecution = {
      id: commandId,
      deviceId,
      command,
      status: 'pending',
      output: '',
      timestamp: new Date()
    }

    addCommand(newCommand)
    updateCommand(deviceId, commandId, { status: 'executing' })

    try {
      // Simulate command execution - replace with actual WebSocket communication
      await new Promise(resolve => setTimeout(resolve, 2000))

      const output = `Command executed: ${command}\nOutput: Success\nTimestamp: ${new Date().toISOString()}`

      updateCommand(deviceId, commandId, {
        status: 'completed',
        output,
        duration: 2000
      })

      return output
    } catch (error) {
      updateCommand(deviceId, commandId, {
        status: 'failed',
        error: error instanceof Error ? error.message : 'Unknown error'
      })
      throw error
    }
  }
}))