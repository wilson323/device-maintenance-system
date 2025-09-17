export interface Device {
  id: string
  name: string
  type: 'server' | 'workstation' | 'mobile' | 'iot'
  status: 'online' | 'offline' | 'connecting' | 'error'
  ipAddress: string
  port: number
  lastSeen: Date
  capabilities: string[]
  connectionType: 'local' | 'remote' | 'websocket'
}

export interface Connection {
  deviceId: string
  status: 'connected' | 'disconnected' | 'connecting' | 'error'
  websocket?: WebSocket
  commandHistory: CommandExecution[]
  activeCommands: Map<string, CommandExecution>
}

export interface CommandExecution {
  id: string
  deviceId: string
  command: string
  status: 'pending' | 'executing' | 'completed' | 'failed'
  output: string
  error?: string
  timestamp: Date
  duration?: number
}

export interface DeviceMessage {
  type: 'status' | 'output' | 'error' | 'heartbeat'
  deviceId: string
  timestamp: Date
  data: any
}

export interface AppState {
  devices: Device[]
  connections: Map<string, Connection>
  selectedDevice: string | null
  isLoading: boolean
  error: string | null
}