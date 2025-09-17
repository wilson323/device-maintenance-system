import React, { useState } from 'react'
import { useDeviceStore } from '../stores/deviceStore'
import { DeviceList } from './DeviceList'
import { CommandInterface } from './CommandInterface'
import { Monitor, Activity, Settings } from 'lucide-react'

export const DeviceManager: React.FC = () => {
  const { devices, selectedDevice, setSelectedDevice } = useDeviceStore()
  const [activeTab, setActiveTab] = useState<'devices' | 'commands' | 'settings'>('devices')

  const selectedDeviceObj = devices.find(d => d.id === selectedDevice)

  return (
    <div className="space-y-6">
      {/* Tabs */}
      <div className="bg-white rounded-lg border border-gray-200">
        <div className="flex space-x-1 p-1">
          <button
            onClick={() => setActiveTab('devices')}
            className={`flex items-center space-x-2 px-4 py-2 rounded-lg transition-colors ${
              activeTab === 'devices'
                ? 'bg-primary-100 text-primary-700'
                : 'text-gray-600 hover:text-gray-900 hover:bg-gray-100'
            }`}
          >
            <Monitor className="w-4 h-4" />
            <span>Devices</span>
          </button>
          <button
            onClick={() => setActiveTab('commands')}
            disabled={!selectedDeviceObj}
            className={`flex items-center space-x-2 px-4 py-2 rounded-lg transition-colors ${
              activeTab === 'commands'
                ? 'bg-primary-100 text-primary-700'
                : selectedDeviceObj
                ? 'text-gray-600 hover:text-gray-900 hover:bg-gray-100'
                : 'text-gray-400 cursor-not-allowed'
            }`}
          >
            <Activity className="w-4 h-4" />
            <span>Commands</span>
          </button>
          <button
            onClick={() => setActiveTab('settings')}
            className={`flex items-center space-x-2 px-4 py-2 rounded-lg transition-colors ${
              activeTab === 'settings'
                ? 'bg-primary-100 text-primary-700'
                : 'text-gray-600 hover:text-gray-900 hover:bg-gray-100'
            }`}
          >
            <Settings className="w-4 h-4" />
            <span>Settings</span>
          </button>
        </div>
      </div>

      {/* Content */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Left Panel - Device List */}
        <div className="lg:col-span-1">
          <DeviceList />
        </div>

        {/* Right Panel - Device Details/Commands */}
        <div className="lg:col-span-2">
          {activeTab === 'devices' && selectedDeviceObj && (
            <div className="bg-white rounded-lg p-6 border border-gray-200">
              <h3 className="text-lg font-semibold mb-4">Device Details</h3>
              <div className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700">Name</label>
                    <div className="mt-1 text-sm text-gray-900">{selectedDeviceObj.name}</div>
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700">Type</label>
                    <div className="mt-1 text-sm text-gray-900">{selectedDeviceObj.type}</div>
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700">IP Address</label>
                    <div className="mt-1 text-sm text-gray-900 font-mono">
                      {selectedDeviceObj.ipAddress}:{selectedDeviceObj.port}
                    </div>
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700">Status</label>
                    <div className="mt-1">
                      <span className={`px-2 py-1 text-xs rounded-full ${
                        selectedDeviceObj.status === 'online'
                          ? 'bg-green-100 text-green-800'
                          : selectedDeviceObj.status === 'offline'
                          ? 'bg-gray-100 text-gray-800'
                          : selectedDeviceObj.status === 'connecting'
                          ? 'bg-blue-100 text-blue-800'
                          : 'bg-red-100 text-red-800'
                      }`}>
                        {selectedDeviceObj.status}
                      </span>
                    </div>
                  </div>
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700">Capabilities</label>
                  <div className="mt-1 flex flex-wrap gap-2">
                    {selectedDeviceObj.capabilities.map((capability, index) => (
                      <span
                        key={index}
                        className="px-2 py-1 text-xs bg-gray-100 text-gray-700 rounded"
                      >
                        {capability}
                      </span>
                    ))}
                  </div>
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700">Last Seen</label>
                  <div className="mt-1 text-sm text-gray-900">
                    {selectedDeviceObj.lastSeen.toLocaleString()}
                  </div>
                </div>
              </div>
            </div>
          )}

          {activeTab === 'commands' && selectedDeviceObj && (
            <CommandInterface deviceId={selectedDeviceObj.id} />
          )}

          {activeTab === 'settings' && (
            <div className="bg-white rounded-lg p-6 border border-gray-200">
              <h3 className="text-lg font-semibold mb-4">Settings</h3>
              <div className="space-y-6">
                <div>
                  <h4 className="text-sm font-medium text-gray-700 mb-3">Connection Settings</h4>
                  <div className="space-y-4">
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-1">
                        Default Connection Timeout (seconds)
                      </label>
                      <input
                        type="number"
                        defaultValue="30"
                        className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                      />
                    </div>
                    <div>
                      <label className="block text-sm font-medium text-gray-700 mb-1">
                        WebSocket Reconnection Attempts
                      </label>
                      <input
                        type="number"
                        defaultValue="5"
                        className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                      />
                    </div>
                  </div>
                </div>

                <div>
                  <h4 className="text-sm font-medium text-gray-700 mb-3">Display Settings</h4>
                  <div className="space-y-4">
                    <div className="flex items-center space-x-3">
                      <input
                        type="checkbox"
                        id="show-timestamps"
                        defaultChecked
                        className="w-4 h-4 text-primary-600 border-gray-300 rounded focus:ring-primary-500"
                      />
                      <label htmlFor="show-timestamps" className="text-sm text-gray-700">
                        Show timestamps in command output
                      </label>
                    </div>
                    <div className="flex items-center space-x-3">
                      <input
                        type="checkbox"
                        id="auto-scroll"
                        defaultChecked
                        className="w-4 h-4 text-primary-600 border-gray-300 rounded focus:ring-primary-500"
                      />
                      <label htmlFor="auto-scroll" className="text-sm text-gray-700">
                        Auto-scroll command output
                      </label>
                    </div>
                  </div>
                </div>

                <div className="flex justify-end">
                  <button className="px-4 py-2 bg-primary-600 text-white rounded-lg hover:bg-primary-700 transition-colors">
                    Save Settings
                  </button>
                </div>
              </div>
            </div>
          )}

          {!selectedDeviceObj && (
            <div className="bg-white rounded-lg p-12 border border-gray-200 text-center">
              <div className="text-gray-500">
                <Monitor className="w-12 h-12 mx-auto mb-4 text-gray-300" />
                <p>Select a device from the list to view details or execute commands.</p>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}