import React, { createContext, useContext, useEffect, useState } from 'react'
import { useDeviceStore } from '../stores/deviceStore'
import { DeviceMessage } from '../types'
import { webSocketClient } from '../utils/websocketClient'
import { connectionManager } from '../utils/connectionManager'

interface ConnectionContextType {
  isConnected: (deviceId: string) => boolean
  sendMessage: (deviceId: string, message: string) => Promise<void>
  onMessage: (deviceId: string, callback: (message: DeviceMessage) => void) => void
  offMessage: (deviceId: string, callback: (message: DeviceMessage) => void) => void
}

const ConnectionContext = createContext<ConnectionContextType | undefined>(undefined)

export const ConnectionProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const { devices, updateDevice } = useDeviceStore()
  const [messageHandlers] = useState<Map<string, Set<(message: DeviceMessage) => void>>>(new Map())

  // Initialize device connections
  useEffect(() => {
    devices.forEach(device => {
      if (device.status === 'online') {
        initializeDeviceConnection(device)
      }
    })

    return () => {
      // Cleanup connections on unmount
      connectionManager.destroy()
      webSocketClient.destroy()
    }
  }, [devices])

  const initializeDeviceConnection = async (device: any) => {
    try {
      await connectionManager.connectToDevice(device)

      // Setup WebSocket message handler
      const handleMessage = (message: DeviceMessage) => {
        handleDeviceMessage(device.id, message)
      }

      connectionManager.addEventListener(device.id, handleMessage)
      webSocketClient.addMessageHandler(device.id, handleMessage)
    } catch (error) {
      console.error(`Failed to initialize connection for device ${device.id}:`, error)
      updateDevice(device.id, { status: 'error' })
    }
  }

  const handleDeviceMessage = (deviceId: string, message: DeviceMessage) => {
    switch (message.type) {
      case 'status':
        // Update device status based on message
        if (message.data.status === 'disconnected') {
          updateDevice(deviceId, { status: 'offline' })
        }
        break
      case 'heartbeat':
        // Update last seen time
        updateDevice(deviceId, { lastSeen: new Date() })
        break
      case 'error':
        // Handle device errors
        console.error(`Device error for ${deviceId}:`, message.data)
        updateDevice(deviceId, { status: 'error' })
        break
    }

    // Notify any registered handlers
    const handlers = messageHandlers.get(deviceId)
    if (handlers) {
      handlers.forEach(handler => handler(message))
    }
  }

  const isConnected = (deviceId: string): boolean => {
    return webSocketClient.isConnected(deviceId)
  }

  const sendMessage = async (deviceId: string, message: string): Promise<void> => {
    try {
      const commandId = `msg_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
      webSocketClient.sendCommand(deviceId, message, commandId)
    } catch (error) {
      throw new Error(`Failed to send message: ${error instanceof Error ? error.message : 'Unknown error'}`)
    }
  }

  const onMessage = (deviceId: string, callback: (message: DeviceMessage) => void): void => {
    if (!messageHandlers.has(deviceId)) {
      messageHandlers.set(deviceId, new Set())
    }
    messageHandlers.get(deviceId)!.add(callback)
  }

  const offMessage = (deviceId: string, callback: (message: DeviceMessage) => void): void => {
    const handlers = messageHandlers.get(deviceId)
    if (handlers) {
      handlers.delete(callback)
      if (handlers.size === 0) {
        messageHandlers.delete(deviceId)
      }
    }
  }

  const value: ConnectionContextType = {
    isConnected,
    sendMessage,
    onMessage,
    offMessage
  }

  return (
    <ConnectionContext.Provider value={value}>
      {children}
    </ConnectionContext.Provider>
  )
}

export const useConnection = () => {
  const context = useContext(ConnectionContext)
  if (context === undefined) {
    throw new Error('useConnection must be used within a ConnectionProvider')
  }
  return context
}