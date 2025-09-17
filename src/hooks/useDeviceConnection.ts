import { useState, useEffect } from 'react'
import { useDeviceStore } from '../stores/deviceStore'
import { useConnection } from '../contexts/ConnectionContext'
import { DeviceMessage } from '../types'

export const useDeviceConnection = (deviceId?: string) => {
  const { devices, connectDevice, disconnectDevice } = useDeviceStore()
  const { isConnected, sendMessage, onMessage, offMessage } = useConnection()
  const [messages, setMessages] = useState<DeviceMessage[]>([])
  const [isConnecting, setIsConnecting] = useState(false)

  const device = deviceId ? devices.find(d => d.id === deviceId) : null
  const connected = deviceId ? isConnected(deviceId) : false

  useEffect(() => {
    if (!deviceId) return

    const handleMessage = (message: DeviceMessage) => {
      setMessages(prev => [...prev.slice(-100), message]) // Keep last 100 messages
    }

    onMessage(deviceId, handleMessage)

    return () => {
      offMessage(deviceId, handleMessage)
    }
  }, [deviceId, onMessage, offMessage])

  const connect = async (): Promise<void> => {
    if (!deviceId || isConnecting) return

    setIsConnecting(true)
    try {
      await connectDevice(deviceId)
    } catch (error) {
      console.error('Failed to connect to device:', error)
      throw error
    } finally {
      setIsConnecting(false)
    }
  }

  const disconnect = async (): Promise<void> => {
    if (!deviceId) return

    try {
      await disconnectDevice(deviceId)
      setMessages([]) // Clear messages on disconnect
    } catch (error) {
      console.error('Failed to disconnect from device:', error)
      throw error
    }
  }

  const sendCommand = async (command: string): Promise<void> => {
    if (!deviceId || !connected) {
      throw new Error('Device not connected')
    }

    try {
      await sendMessage(deviceId, command)
    } catch (error) {
      console.error('Failed to send command:', error)
      throw error
    }
  }

  const clearMessages = (): void => {
    setMessages([])
  }

  return {
    device,
    connected,
    isConnecting,
    messages,
    connect,
    disconnect,
    sendCommand,
    clearMessages
  }
}