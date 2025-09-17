import React, { useState, useEffect, useRef } from 'react'
import { useDeviceStore } from '../stores/deviceStore'
import { CommandExecution } from '../types'
import { Send, Terminal, Clock, CheckCircle, XCircle, Loader2 } from 'lucide-react'

export const CommandInterface: React.FC<{ deviceId: string }> = ({ deviceId }) => {
  const { devices, connections, sendCommand, updateCommand } = useDeviceStore()
  const [command, setCommand] = useState('')
  const [isExecuting, setIsExecuting] = useState(false)
  const [output, setOutput] = useState<string[]>([])
  const outputEndRef = useRef<HTMLDivElement>(null)

  const device = devices.find(d => d.id === deviceId)
  const connection = connections.get(deviceId)

  useEffect(() => {
    if (connection) {
      const allOutput = connection.commandHistory
        .sort((a, b) => a.timestamp.getTime() - b.timestamp.getTime())
        .map(cmd => formatCommandOutput(cmd))
      setOutput(allOutput)
    }
  }, [connection])

  useEffect(() => {
    outputEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [output])

  const formatCommandOutput = (cmd: CommandExecution): string => {
    const timestamp = cmd.timestamp.toLocaleTimeString()
    const statusIcon = cmd.status === 'completed' ? '✓' : cmd.status === 'failed' ? '✗' : '⏳'

    return `[${timestamp}] ${statusIcon} ${cmd.command}\n${cmd.output || ''}${cmd.error ? `\nError: ${cmd.error}` : ''}`
  }

  const handleSendCommand = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!command.trim() || isExecuting) return

    const originalCommand = command
    setCommand('')
    setIsExecuting(true)

    try {
      const result = await sendCommand(deviceId, originalCommand)
      // Output will be updated via the effect when connection state changes
    } catch (error) {
      console.error('Command execution failed:', error)
      setOutput(prev => [...prev, `Error executing command: ${error instanceof Error ? error.message : 'Unknown error'}`])
    } finally {
      setIsExecuting(false)
    }
  }

  const handleQuickCommand = (cmd: string) => {
    setCommand(cmd)
  }

  const clearOutput = () => {
    setOutput([])
  }

  if (!device) {
    return (
      <div className="bg-white rounded-lg p-6 border border-gray-200">
        <div className="text-center text-gray-500">Device not found</div>
      </div>
    )
  }

  const isConnected = device.status === 'online'

  return (
    <div className="space-y-4">
      {/* Device Header */}
      <div className="bg-white rounded-lg p-4 border border-gray-200">
        <div className="flex items-center justify-between">
          <div>
            <h3 className="text-lg font-semibold text-gray-900">{device.name}</h3>
            <p className="text-sm text-gray-600">{device.ipAddress}:{device.port}</p>
          </div>
          <div className="flex items-center space-x-2">
            <span className={`px-3 py-1 rounded-full text-sm font-medium ${
              isConnected
                ? 'bg-green-100 text-green-800'
                : 'bg-gray-100 text-gray-800'
            }`}>
              {isConnected ? 'Connected' : 'Disconnected'}
            </span>
          </div>
        </div>
      </div>

      {/* Command Output */}
      <div className="bg-gray-900 rounded-lg p-4 border border-gray-700">
        <div className="flex items-center justify-between mb-3">
          <div className="flex items-center space-x-2">
            <Terminal className="w-5 h-5 text-gray-400" />
            <span className="text-gray-400 font-mono text-sm">Terminal Output</span>
          </div>
          <button
            onClick={clearOutput}
            className="text-gray-400 hover:text-gray-300 text-sm"
          >
            Clear
          </button>
        </div>

        <div className="bg-black rounded p-3 h-64 overflow-y-auto font-mono text-sm space-y-1">
          {output.length === 0 ? (
            <div className="text-gray-500">No output yet. Send a command to see results.</div>
          ) : (
            output.map((line, index) => (
              <div key={index} className="text-gray-300 whitespace-pre-wrap">
                {line}
              </div>
            ))
          )}
          <div ref={outputEndRef} />
        </div>
      </div>

      {/* Quick Commands */}
      <div className="bg-white rounded-lg p-4 border border-gray-200">
        <h4 className="text-sm font-medium text-gray-700 mb-3">Quick Commands</h4>
        <div className="flex flex-wrap gap-2">
          {['ls -la', 'pwd', 'whoami', 'ps aux', 'df -h', 'free -m'].map((cmd) => (
            <button
              key={cmd}
              onClick={() => handleQuickCommand(cmd)}
              className="px-3 py-1 text-sm bg-gray-100 text-gray-700 rounded-lg hover:bg-gray-200 transition-colors"
            >
              {cmd}
            </button>
          ))}
        </div>
      </div>

      {/* Command Input */}
      <div className="bg-white rounded-lg p-4 border border-gray-200">
        <form onSubmit={handleSendCommand} className="space-y-3">
          <div className="flex space-x-3">
            <input
              type="text"
              value={command}
              onChange={(e) => setCommand(e.target.value)}
              placeholder={isConnected ? "Enter command..." : "Connect to device to send commands"}
              disabled={!isConnected || isExecuting}
              className="flex-1 px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-transparent disabled:bg-gray-100 disabled:cursor-not-allowed"
            />
            <button
              type="submit"
              disabled={!isConnected || !command.trim() || isExecuting}
              className="px-4 py-2 bg-primary-600 text-white rounded-lg hover:bg-primary-700 disabled:bg-gray-400 disabled:cursor-not-allowed flex items-center space-x-2"
            >
              {isExecuting ? (
                <Loader2 className="w-4 h-4 animate-spin" />
              ) : (
                <Send className="w-4 h-4" />
              )}
              <span>{isExecuting ? 'Executing...' : 'Send'}</span>
            </button>
          </div>
        </form>
      </div>

      {/* Command History */}
      {connection && connection.commandHistory.length > 0 && (
        <div className="bg-white rounded-lg p-4 border border-gray-200">
          <h4 className="text-sm font-medium text-gray-700 mb-3">Command History</h4>
          <div className="space-y-2">
            {connection.commandHistory
              .slice(-5)
              .reverse()
              .map((cmd) => (
                <div
                  key={cmd.id}
                  className="flex items-center justify-between p-2 bg-gray-50 rounded-lg"
                >
                  <div className="flex items-center space-x-3">
                    {cmd.status === 'completed' ? (
                      <CheckCircle className="w-4 h-4 text-green-500" />
                    ) : cmd.status === 'failed' ? (
                      <XCircle className="w-4 h-4 text-red-500" />
                    ) : (
                      <Loader2 className="w-4 h-4 text-blue-500 animate-spin" />
                    )}
                    <span className="font-mono text-sm">{cmd.command}</span>
                  </div>
                  <div className="flex items-center space-x-2 text-xs text-gray-500">
                    <Clock className="w-3 h-3" />
                    <span>{cmd.timestamp.toLocaleTimeString()}</span>
                    {cmd.duration && (
                      <span>• {cmd.duration}ms</span>
                    )}
                  </div>
                </div>
              ))}
          </div>
        </div>
      )}
    </div>
  )
}