import React from 'react'
import { Device } from '../types'
import { useDeviceStore } from '../stores/deviceStore'
import { Wifi, WifiOff, Loader2, Play, Stop, AlertCircle } from 'lucide-react'

interface DeviceCardProps {
  device: Device
  onSelect: (deviceId: string) => void
  isSelected: boolean
}

export const DeviceCard: React.FC<DeviceCardProps> = ({ device, onSelect, isSelected }) => {
  const { connectDevice, disconnectDevice } = useDeviceStore()

  const handleConnectDisconnect = async (e: React.MouseEvent) => {
    e.stopPropagation()

    try {
      if (device.status === 'online') {
        await disconnectDevice(device.id)
      } else {
        await connectDevice(device.id)
      }
    } catch (error) {
      console.error('Connection error:', error)
    }
  }

  const getStatusIcon = () => {
    switch (device.status) {
      case 'online':
        return <Wifi className="w-4 h-4 text-green-500" />
      case 'offline':
        return <WifiOff className="w-4 h-4 text-gray-400" />
      case 'connecting':
        return <Loader2 className="w-4 h-4 text-blue-500 animate-spin" />
      case 'error':
        return <AlertCircle className="w-4 h-4 text-red-500" />
      default:
        return <WifiOff className="w-4 h-4 text-gray-400" />
    }
  }

  const getStatusColor = () => {
    switch (device.status) {
      case 'online':
        return 'border-green-200 bg-green-50'
      case 'offline':
        return 'border-gray-200 bg-gray-50'
      case 'connecting':
        return 'border-blue-200 bg-blue-50'
      case 'error':
        return 'border-red-200 bg-red-50'
      default:
        return 'border-gray-200 bg-gray-50'
    }
  }

  return (
    <div
      className={`p-4 rounded-lg border-2 cursor-pointer transition-all hover:shadow-md ${
        isSelected ? 'border-primary-500 bg-primary-50' : getStatusColor()
      }`}
      onClick={() => onSelect(device.id)}
    >
      <div className="flex items-center justify-between mb-3">
        <div className="flex items-center space-x-3">
          <div className="flex items-center space-x-2">
            {getStatusIcon()}
            <h3 className="font-semibold text-gray-900">{device.name}</h3>
          </div>
        </div>
        <div className="flex items-center space-x-2">
          <span className="px-2 py-1 text-xs rounded-full bg-gray-100 text-gray-700">
            {device.type}
          </span>
          <button
            onClick={handleConnectDisconnect}
            className={`p-2 rounded-lg transition-colors ${
              device.status === 'online'
                ? 'text-red-600 hover:bg-red-50'
                : device.status === 'connecting'
                ? 'text-gray-400 cursor-not-allowed'
                : 'text-green-600 hover:bg-green-50'
            }`}
            disabled={device.status === 'connecting'}
          >
            {device.status === 'online' ? (
              <Stop className="w-4 h-4" />
            ) : (
              <Play className="w-4 h-4" />
            )}
          </button>
        </div>
      </div>

      <div className="space-y-2 text-sm text-gray-600">
        <div className="flex justify-between">
          <span>IP Address:</span>
          <span className="font-mono">{device.ipAddress}:{device.port}</span>
        </div>
        <div className="flex justify-between">
          <span>Connection:</span>
          <span>{device.connectionType}</span>
        </div>
        <div className="flex justify-between">
          <span>Last Seen:</span>
          <span>{device.lastSeen.toLocaleTimeString()}</span>
        </div>
      </div>

      {device.capabilities.length > 0 && (
        <div className="mt-3">
          <div className="flex flex-wrap gap-1">
            {device.capabilities.slice(0, 3).map((capability, index) => (
              <span
                key={index}
                className="px-2 py-1 text-xs bg-gray-100 text-gray-600 rounded"
              >
                {capability}
              </span>
            ))}
            {device.capabilities.length > 3 && (
              <span className="px-2 py-1 text-xs bg-gray-100 text-gray-600 rounded">
                +{device.capabilities.length - 3} more
              </span>
            )}
          </div>
        </div>
      )}
    </div>
  )
}