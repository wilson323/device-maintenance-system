import React, { useEffect, useState } from 'react'
import { Device } from '../types'
import { useDeviceStore } from '../stores/deviceStore'
import { DeviceCard } from './DeviceCard'
import { Plus, Search, RefreshCw } from 'lucide-react'
import toast from 'react-hot-toast'

export const DeviceList: React.FC = () => {
  const { devices, setDevices, isLoading, error, setError, clearError } = useDeviceStore()
  const [selectedDevice, setSelectedDevice] = useState<string | null>(null)
  const [searchTerm, setSearchTerm] = useState('')
  const [showAddDevice, setShowAddDevice] = useState(false)

  useEffect(() => {
    loadDevices()
  }, [])

  useEffect(() => {
    if (error) {
      toast.error(error)
      clearError()
    }
  }, [error])

  const loadDevices = async () => {
    try {
      // Simulate loading devices - replace with actual device discovery
      const mockDevices: Device[] = [
        {
          id: 'device_1',
          name: 'Production Server',
          type: 'server',
          status: 'online',
          ipAddress: '192.168.1.100',
          port: 22,
          lastSeen: new Date(),
          capabilities: ['SSH', 'File Transfer', 'Process Management'],
          connectionType: 'local'
        },
        {
          id: 'device_2',
          name: 'Development Workstation',
          type: 'workstation',
          status: 'offline',
          ipAddress: '192.168.1.101',
          port: 22,
          lastSeen: new Date(Date.now() - 3600000), // 1 hour ago
          capabilities: ['SSH', 'Docker', 'Development Tools'],
          connectionType: 'local'
        },
        {
          id: 'device_3',
          name: 'Remote Server',
          type: 'server',
          status: 'connecting',
          ipAddress: '203.0.113.1',
          port: 22,
          lastSeen: new Date(),
          capabilities: ['SSH', 'Database', 'Web Services'],
          connectionType: 'remote'
        }
      ]
      setDevices(mockDevices)
    } catch (error) {
      setError('Failed to load devices')
    }
  }

  const filteredDevices = devices.filter(device =>
    device.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
    device.ipAddress.includes(searchTerm) ||
    device.type.toLowerCase().includes(searchTerm.toLowerCase())
  )

  const getStatusCounts = () => {
    return {
      online: devices.filter(d => d.status === 'online').length,
      offline: devices.filter(d => d.status === 'offline').length,
      connecting: devices.filter(d => d.status === 'connecting').length,
      error: devices.filter(d => d.status === 'error').length
    }
  }

  const statusCounts = getStatusCounts()

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-xl font-semibold text-gray-900">Devices</h2>
        <div className="flex items-center space-x-3">
          <button
            onClick={loadDevices}
            className="p-2 text-gray-600 hover:text-gray-900 hover:bg-gray-100 rounded-lg transition-colors"
            disabled={isLoading}
          >
            <RefreshCw className={`w-5 h-5 ${isLoading ? 'animate-spin' : ''}`} />
          </button>
          <button
            onClick={() => setShowAddDevice(true)}
            className="flex items-center space-x-2 px-4 py-2 bg-primary-600 text-white rounded-lg hover:bg-primary-700 transition-colors"
          >
            <Plus className="w-4 h-4" />
            <span>Add Device</span>
          </button>
        </div>
      </div>

      {/* Status Overview */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <div className="bg-white p-4 rounded-lg border border-gray-200">
          <div className="flex items-center space-x-3">
            <div className="w-3 h-3 bg-green-500 rounded-full"></div>
            <span className="text-sm font-medium text-gray-600">Online</span>
          </div>
          <div className="mt-2 text-2xl font-bold text-gray-900">{statusCounts.online}</div>
        </div>
        <div className="bg-white p-4 rounded-lg border border-gray-200">
          <div className="flex items-center space-x-3">
            <div className="w-3 h-3 bg-gray-400 rounded-full"></div>
            <span className="text-sm font-medium text-gray-600">Offline</span>
          </div>
          <div className="mt-2 text-2xl font-bold text-gray-900">{statusCounts.offline}</div>
        </div>
        <div className="bg-white p-4 rounded-lg border border-gray-200">
          <div className="flex items-center space-x-3">
            <div className="w-3 h-3 bg-blue-500 rounded-full"></div>
            <span className="text-sm font-medium text-gray-600">Connecting</span>
          </div>
          <div className="mt-2 text-2xl font-bold text-gray-900">{statusCounts.connecting}</div>
        </div>
        <div className="bg-white p-4 rounded-lg border border-gray-200">
          <div className="flex items-center space-x-3">
            <div className="w-3 h-3 bg-red-500 rounded-full"></div>
            <span className="text-sm font-medium text-gray-600">Error</span>
          </div>
          <div className="mt-2 text-2xl font-bold text-gray-900">{statusCounts.error}</div>
        </div>
      </div>

      {/* Search */}
      <div className="relative">
        <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 w-5 h-5 text-gray-400" />
        <input
          type="text"
          placeholder="Search devices..."
          value={searchTerm}
          onChange={(e) => setSearchTerm(e.target.value)}
          className="w-full pl-10 pr-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-transparent"
        />
      </div>

      {/* Device Grid */}
      {filteredDevices.length === 0 ? (
        <div className="text-center py-12">
          <div className="text-gray-500">
            {searchTerm ? 'No devices found matching your search.' : 'No devices available.'}
          </div>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {filteredDevices.map((device) => (
            <DeviceCard
              key={device.id}
              device={device}
              onSelect={setSelectedDevice}
              isSelected={selectedDevice === device.id}
            />
          ))}
        </div>
      )}

      {/* Add Device Modal (placeholder) */}
      {showAddDevice && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
          <div className="bg-white rounded-lg p-6 w-full max-w-md">
            <h3 className="text-lg font-semibold mb-4">Add New Device</h3>
            <div className="space-y-4">
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Device Name
                </label>
                <input
                  type="text"
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                  placeholder="Enter device name"
                />
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  IP Address
                </label>
                <input
                  type="text"
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                  placeholder="192.168.1.100"
                />
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Port
                </label>
                <input
                  type="number"
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                  placeholder="22"
                  defaultValue="22"
                />
              </div>
            </div>
            <div className="flex justify-end space-x-3 mt-6">
              <button
                onClick={() => setShowAddDevice(false)}
                className="px-4 py-2 text-gray-700 bg-gray-100 rounded-lg hover:bg-gray-200 transition-colors"
              >
                Cancel
              </button>
              <button
                onClick={() => {
                  setShowAddDevice(false)
                  toast.success('Device added successfully')
                }}
                className="px-4 py-2 bg-primary-600 text-white rounded-lg hover:bg-primary-700 transition-colors"
              >
                Add Device
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}