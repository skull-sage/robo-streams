# Robo Streams - Desktop Control Server

WebRTC-based remote desktop control server using Go and robotgo.

## Prerequisites

### Windows
- Go 1.21 or later
- GCC (MinGW-w64) for CGO compilation
  - Download from: https://www.mingw-w64.org/
  - Or install via: `choco install mingw`
- Visual C++ Build Tools (for robotgo dependencies)

### macOS
```bash
brew install go
# robotgo dependencies are included in Xcode Command Line Tools
xcode-select --install
```

### Linux (Ubuntu/Debian)
```bash
sudo apt-get install gcc libc6-dev
sudo apt-get install libx11-dev xorg-dev libxtst-dev
sudo apt-get install libpng++-dev
sudo apt-get install xcb libxcb-xkb-dev x11-xkb-utils libx11-xcb-dev libxkbcommon-x11-dev
```

## Building

1. Install dependencies:
```bash
go mod tidy
```

2. Build the server:
```bash
# Windows
go build -o robo-server.exe

# macOS/Linux
go build -o robo-server
```

## Running

```bash
# Windows
.\robo-server.exe

# macOS/Linux
./robo-server
```

The server will start on port 8222.

## Endpoints

- `POST /offer` - WebRTC signaling endpoint (accepts SDP offer, returns SDP answer)
- `GET /health` - Health check endpoint
- `GET /` - Server information

## Architecture

- **WebRTC**: Peer-to-peer video streaming and data channels
- **robotgo**: Screen capture and input control
- **pion/webrtc**: Go WebRTC implementation

## Troubleshooting

### robotgo build errors on Windows

robotgo requires CGO. Make sure you have:
1. MinGW-w64 installed and in PATH
2. Set environment variable: `set CGO_ENABLED=1`

### Screen capture not working

Ensure the application has screen recording permissions:
- **macOS**: System Preferences → Security & Privacy → Screen Recording
- **Windows**: Run as administrator if needed
