# 设备运维管理系统

一个完整的设备运维管理系统，包含Electron桌面客户端和Go后端服务。

## 功能特性

### 客户端功能
- 设备监控和管理
- 实时数据展示
- 报表生成
- 自动更新
- 多平台支持 (Windows, macOS, Linux)

### 服务端功能
- RESTful API
- WebSocket实时通信
- 用户认证和授权
- 数据管理
- 更新管理系统

### 技术栈
- **前端**: Electron + React + TypeScript + Vite
- **后端**: Go + Gin + GORM
- **数据库**: PostgreSQL + Redis + InfluxDB
- **消息队列**: WebSocket
- **部署**: Docker + Systemd

## Prerequisites

- Node.js (v16 or higher)
- npm or yarn

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd zkovps
```

2. Install dependencies:
```bash
npm install
```

## Development

1. Start the development server:
```bash
npm run start
```

This will:
- Start the Vite development server for React
- Launch the Electron application
- Open the app in a new window

2. For separate processes:
```bash
# Start React development server only
npm run dev

# Start Electron only (requires React server running)
npm run electron
```

## Building

### Development Build
```bash
# Build both main process and React app
npm run build

# Build main process only
npm run build-main

# Build React app only
npm run build-react
```

### Production Build
```bash
# Create distributable packages
npm run dist
```

This will create platform-specific packages in the `release` directory.

## Project Structure

```
zkovps/
├── main/                 # Electron main process
│   └── src/
│       ├── main.ts      # Main process entry point
│       └── preload.ts   # Preload script for IPC
├── src/                 # React application
│   ├── components/      # React components
│   ├── contexts/       # React contexts
│   ├── hooks/          # Custom React hooks
│   ├── stores/         # Zustand stores
│   ├── types/          # TypeScript types
│   ├── utils/          # Utility functions
│   ├── App.tsx         # Main app component
│   └── main.tsx        # React entry point
├── dist/               # Build output
├── public/             # Static assets
└── package.json        # Dependencies and scripts
```

## Key Components

### Device Management
- **DeviceList**: Displays and manages device connections
- **DeviceCard**: Individual device representation with status and controls
- **DeviceManager**: Main dashboard coordinating device operations

### Communication
- **ConnectionManager**: Handles device connections and command execution
- **WebSocketClient**: Manages WebSocket communication
- **CommandInterface**: Terminal-like interface for command execution

### State Management
- **deviceStore**: Centralized state for devices and connections
- **ConnectionContext**: Provides connection context to components
- **useDeviceConnection**: Custom hook for device connection management

## Configuration

### Development
- React dev server runs on `http://localhost:3000`
- Electron app loads React from dev server in development
- Hot reload enabled for React components

### Production
- React app is built to `dist/react/`
- Electron main process is compiled to `dist/main.js`
- Static files are served from the build directory

## Device Communication

The application supports multiple connection types:
- **Local Network**: Direct connection to devices on local network
- **Remote**: Connection to remote devices via SSH/WebSocket
- **WebSocket**: Real-time bidirectional communication

### Message Protocol

Messages follow this structure:
```typescript
interface DeviceMessage {
  type: 'status' | 'output' | 'error' | 'heartbeat'
  deviceId: string
  timestamp: Date
  data: any
}
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

MIT License - see LICENSE file for details.