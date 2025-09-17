import { Device, DeviceMessage } from '../types'

export class WebSocketClient {
  private websockets: Map<string, WebSocket> = new Map()
  private messageHandlers: Map<string, Set<(message: DeviceMessage) => void>> = new Map()
  private reconnectAttempts: Map<string, number> = new Map()
  private maxReconnectAttempts = 5
  private reconnectDelay = 1000

  // Connect to device WebSocket
  async connect(device: Device): Promise<WebSocket> {
    return new Promise((resolve, reject) => {
      const wsUrl = `ws://${device.ipAddress}:${device.port + 1000}` // Assuming WebSocket port is SSH port + 1000
      const ws = new WebSocket(wsUrl)

      ws.onopen = () => {
        console.log(`WebSocket connected to ${device.name}`)
        this.websockets.set(device.id, ws)
        this.reconnectAttempts.delete(device.id)
        resolve(ws)
      }

      ws.onmessage = (event) => {
        try {
          const message: DeviceMessage = JSON.parse(event.data)
          this.handleMessage(device.id, message)
        } catch (error) {
          console.error('Error parsing WebSocket message:', error)
        }
      }

      ws.onerror = (error) => {
        console.error(`WebSocket error for ${device.name}:`, error)
        this.handleConnectionError(device.id, error)
      }

      ws.onclose = () => {
        console.log(`WebSocket closed for ${device.name}`)
        this.handleDisconnection(device.id)
      }
    })
  }

  // Disconnect from device
  disconnect(deviceId: string): void {
    const ws = this.websockets.get(deviceId)
    if (ws) {
      ws.close()
      this.websockets.delete(deviceId)
      this.reconnectAttempts.delete(deviceId)
    }
  }

  // Send command to device
  sendCommand(deviceId: string, command: string, commandId: string): void {
    const ws = this.websockets.get(deviceId)
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        type: 'command',
        id: commandId,
        command,
        timestamp: new Date().toISOString()
      }))
    } else {
      throw new Error(`WebSocket not connected for device ${deviceId}`)
    }
  }

  // Add message handler
  addMessageHandler(deviceId: string, handler: (message: DeviceMessage) => void): void {
    if (!this.messageHandlers.has(deviceId)) {
      this.messageHandlers.set(deviceId, new Set())
    }
    this.messageHandlers.get(deviceId)!.add(handler)
  }

  // Remove message handler
  removeMessageHandler(deviceId: string, handler: (message: DeviceMessage) => void): void {
    const handlers = this.messageHandlers.get(deviceId)
    if (handlers) {
      handlers.delete(handler)
      if (handlers.size === 0) {
        this.messageHandlers.delete(deviceId)
      }
    }
  }

  // Check if connected
  isConnected(deviceId: string): boolean {
    const ws = this.websockets.get(deviceId)
    return ws !== undefined && ws.readyState === WebSocket.OPEN
  }

  // Get connection status
  getConnectionStatus(deviceId: string): 'connected' | 'connecting' | 'disconnected' {
    const ws = this.websockets.get(deviceId)
    if (!ws) return 'disconnected'
    if (ws.readyState === WebSocket.OPEN) return 'connected'
    if (ws.readyState === WebSocket.CONNECTING) return 'connecting'
    return 'disconnected'
  }

  // Private methods
  private handleMessage(deviceId: string, message: DeviceMessage): void {
    const handlers = this.messageHandlers.get(deviceId)
    if (handlers) {
      handlers.forEach(handler => handler(message))
    }

    // Handle specific message types
    switch (message.type) {
      case 'heartbeat':
        this.handleHeartbeat(deviceId, message)
        break
      case 'error':
        this.handleError(deviceId, message)
        break
    }
  }

  private handleConnectionError(deviceId: string, error: Event): void {
    const attempts = this.reconnectAttempts.get(deviceId) || 0
    if (attempts < this.maxReconnectAttempts) {
      this.reconnectAttempts.set(deviceId, attempts + 1)
      setTimeout(() => {
        // Attempt reconnection would be handled by the connection manager
      }, this.reconnectDelay * Math.pow(2, attempts))
    } else {
      this.notifyHandlers(deviceId, {
        type: 'error',
        deviceId,
        timestamp: new Date(),
        data: { error: 'Connection failed after multiple attempts' }
      })
    }
  }

  private handleDisconnection(deviceId: string): void {
    this.notifyHandlers(deviceId, {
      type: 'status',
      deviceId,
      timestamp: new Date(),
      data: { status: 'disconnected' }
    })
  }

  private handleHeartbeat(deviceId: string, message: DeviceMessage): void {
    // Respond to heartbeat
    const ws = this.websockets.get(deviceId)
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        type: 'heartbeat_response',
        timestamp: new Date().toISOString()
      }))
    }
  }

  private handleError(deviceId: string, message: DeviceMessage): void {
    console.error(`Device error for ${deviceId}:`, message.data)
    this.notifyHandlers(deviceId, message)
  }

  private notifyHandlers(deviceId: string, message: DeviceMessage): void {
    const handlers = this.messageHandlers.get(deviceId)
    if (handlers) {
      handlers.forEach(handler => handler(message))
    }
  }

  // Cleanup
  destroy(): void {
    this.websockets.forEach((ws, deviceId) => {
      ws.close()
    })
    this.websockets.clear()
    this.messageHandlers.clear()
    this.reconnectAttempts.clear()
  }
}

// Global instance
export const webSocketClient = new WebSocketClient()