import { Device, Connection, CommandExecution, DeviceMessage } from '../types'

export class ConnectionManager {
  private connections: Map<string, Connection> = new Map()
  private eventListeners: Map<string, Set<(message: DeviceMessage) => void>> = new Map()
  private heartbeatInterval: NodeJS.Timeout | null = null

  constructor() {
    this.startHeartbeat()
  }

  // Connection management
  async connectToDevice(device: Device): Promise<Connection> {
    const existingConnection = this.connections.get(device.id)
    if (existingConnection && existingConnection.status === 'connected') {
      return existingConnection
    }

    const connection: Connection = {
      deviceId: device.id,
      status: 'connecting',
      commandHistory: [],
      activeCommands: new Map()
    }

    this.connections.set(device.id, connection)

    try {
      // Simulate WebSocket connection
      const websocket = await this.createWebSocketConnection(device)
      connection.websocket = websocket
      connection.status = 'connected'

      this.connections.set(device.id, connection)
      this.notifyListeners({
        type: 'status',
        deviceId: device.id,
        timestamp: new Date(),
        data: { status: 'connected' }
      })

      return connection
    } catch (error) {
      connection.status = 'error'
      this.connections.set(device.id, connection)
      throw error
    }
  }

  async disconnectDevice(deviceId: string): Promise<void> {
    const connection = this.connections.get(deviceId)
    if (!connection) return

    try {
      if (connection.websocket) {
        connection.websocket.close()
      }

      connection.status = 'disconnected'
      connection.websocket = undefined
      this.connections.set(deviceId, connection)

      this.notifyListeners({
        type: 'status',
        deviceId,
        timestamp: new Date(),
        data: { status: 'disconnected' }
      })
    } catch (error) {
      connection.status = 'error'
      this.connections.set(deviceId, connection)
      throw error
    }
  }

  // Command execution
  async sendCommand(deviceId: string, command: string): Promise<string> {
    const connection = this.connections.get(deviceId)
    if (!connection || connection.status !== 'connected') {
      throw new Error('Device not connected')
    }

    const commandId = `cmd_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
    const commandExecution: CommandExecution = {
      id: commandId,
      deviceId,
      command,
      status: 'executing',
      output: '',
      timestamp: new Date()
    }

    connection.activeCommands.set(commandId, commandExecution)
    this.connections.set(deviceId, connection)

    try {
      // Send command via WebSocket
      if (connection.websocket) {
        connection.websocket.send(JSON.stringify({
          type: 'command',
          id: commandId,
          command
        }))
      }

      // Simulate command execution
      const result = await this.executeCommandSimulated(command, deviceId)

      commandExecution.status = 'completed'
      commandExecution.output = result
      commandExecution.duration = Date.now() - commandExecution.timestamp.getTime()

      connection.activeCommands.delete(commandId)
      connection.commandHistory.push(commandExecution)
      this.connections.set(deviceId, connection)

      this.notifyListeners({
        type: 'output',
        deviceId,
        timestamp: new Date(),
        data: { commandId, output: result }
      })

      return result
    } catch (error) {
      commandExecution.status = 'failed'
      commandExecution.error = error instanceof Error ? error.message : 'Unknown error'

      connection.activeCommands.delete(commandId)
      connection.commandHistory.push(commandExecution)
      this.connections.set(deviceId, connection)

      this.notifyListeners({
        type: 'error',
        deviceId,
        timestamp: new Date(),
        data: { commandId, error: commandExecution.error }
      })

      throw error
    }
  }

  // Event management
  addEventListener(deviceId: string, callback: (message: DeviceMessage) => void): void {
    if (!this.eventListeners.has(deviceId)) {
      this.eventListeners.set(deviceId, new Set())
    }
    this.eventListeners.get(deviceId)!.add(callback)
  }

  removeEventListener(deviceId: string, callback: (message: DeviceMessage) => void): void {
    const listeners = this.eventListeners.get(deviceId)
    if (listeners) {
      listeners.delete(callback)
      if (listeners.size === 0) {
        this.eventListeners.delete(deviceId)
      }
    }
  }

  // Utility methods
  getConnection(deviceId: string): Connection | undefined {
    return this.connections.get(deviceId)
  }

  getAllConnections(): Map<string, Connection> {
    return new Map(this.connections)
  }

  getConnectedDevices(): Device[] {
    return Array.from(this.connections.values())
      .filter(conn => conn.status === 'connected')
      .map(conn => ({ id: conn.deviceId } as Device))
  }

  // Private methods
  private async createWebSocketConnection(device: Device): Promise<WebSocket> {
    return new Promise((resolve, reject) => {
      // Simulate WebSocket connection
      setTimeout(() => {
        const mockWebSocket = {
          send: (data: string) => {
            console.log(`Mock WebSocket send to ${device.id}:`, data)
          },
          close: () => {
            console.log(`Mock WebSocket closed for ${device.id}`)
          },
          addEventListener: (event: string, handler: any) => {
            console.log(`Mock WebSocket event listener added: ${event}`)
          }
        } as any

        resolve(mockWebSocket)
      }, 500)
    })
  }

  private async executeCommandSimulated(command: string, deviceId: string): Promise<string> {
    // Simulate command execution with delay
    await new Promise(resolve => setTimeout(resolve, 1000 + Math.random() * 2000))

    const timestamp = new Date().toISOString()
    const outputs = [
      `Command executed successfully`,
      `Output for command: ${command}`,
      `Device: ${deviceId}`,
      `Timestamp: ${timestamp}`,
      `Status: Completed`,
      `Memory usage: ${Math.floor(Math.random() * 100)}MB`,
      `CPU usage: ${Math.floor(Math.random() * 100)}%`
    ]

    return outputs.join('\n')
  }

  private notifyListeners(message: DeviceMessage): void {
    const listeners = this.eventListeners.get(message.deviceId)
    if (listeners) {
      listeners.forEach(callback => callback(message))
    }
  }

  private startHeartbeat(): void {
    this.heartbeatInterval = setInterval(() => {
      this.connections.forEach((connection, deviceId) => {
        if (connection.status === 'connected') {
          this.notifyListeners({
            type: 'heartbeat',
            deviceId,
            timestamp: new Date(),
            data: { status: 'alive' }
          })
        }
      })
    }, 30000) // 30 seconds heartbeat
  }

  private stopHeartbeat(): void {
    if (this.heartbeatInterval) {
      clearInterval(this.heartbeatInterval)
      this.heartbeatInterval = null
    }
  }

  // Cleanup
  destroy(): void {
    this.stopHeartbeat()
    this.connections.forEach((connection, deviceId) => {
      if (connection.websocket) {
        connection.websocket.close()
      }
    })
    this.connections.clear()
    this.eventListeners.clear()
  }
}

// Global instance
export const connectionManager = new ConnectionManager()