# Robo Streams - WebRTC Desktop Control

A peer-to-peer desktop control application using WebRTC for real-time screen streaming and remote control.

## Project Structure

```
robo-streams/
├── go-robo/          # Go server with robotgo
│   ├── main.go
│   ├── webrtc.go
│   ├── signaling.go
│   ├── capture.go
│   ├── encoder.go
│   ├── controller.go
│   └── events.go
└── ctrl-ui/          # Vue + Quasar client
    └── src/
        └── app-main/
            ├── types/
            ├── utils/
            ├── services/
            ├── composables/
            └── components/
```

## Features

- ✅ **WebRTC P2P Connection**: Direct peer-to-peer streaming for low latency
- ✅ **Real-time Screen Capture**: 30 FPS screen capture with VP8 encoding
- ✅ **Remote Control**: Mouse and keyboard control via WebRTC data channels
- ✅ **Modular Architecture**: Clean separation of concerns in frontend
- ✅ **Responsive UI**: Built with Vue 3 and Quasar Framework

## Getting Started

### Server (go-robo)

#### Prerequisites
- Go 1.21 or later
- GCC/MinGW (for robotgo CGO compilation)
- See `go-robo/README.md` for detailed setup instructions

#### Running the Server
```bash
cd go-robo
go mod tidy
go run main.go
```

The server will start on `http://localhost:8222`

### Client (ctrl-ui)

#### Prerequisites
- Node.js 16+ and pnpm

#### Running the Client
```bash
cd ctrl-ui
pnpm install  # If not already installed
pnpm dev
```

The client will start on `http://localhost:9000` (or another port if 9000 is busy)

## Usage

1. **Start the Go server** on the machine you want to control
2. **Start the Quasar client** on your control machine
3. **Enter the server URL** (e.g., `http://192.168.1.100:8222` for LAN access)
4. **Click "Connect"** to establish WebRTC connection
5. **Wait for the video stream** to appear
6. **Click on the video** to start controlling the remote desktop
7. **Use your mouse and keyboard** to control the remote machine

## Architecture

### WebRTC Flow
1. Client creates RTCPeerConnection and generates offer
2. Client sends offer to server via HTTP POST `/offer`
3. Server creates answer with video track and data channel
4. P2P connection established
5. Server streams desktop via WebRTC video track
6. Client sends control events via WebRTC data channel

### Control Events
- **Mouse Move**: Relative coordinates (0-1)
- **Mouse Click**: Button type + coordinates
- **Mouse Scroll**: Scroll delta
- **Keyboard**: Key + modifiers (ctrl, alt, shift, cmd)

## Development

### Frontend Structure (ctrl-ui/src/app-main)

- **types/**: Event and WebRTC type definitions
- **utils/**: Coordinate conversion and constants
- **services/**: WebRTC and control service classes
- **composables/**: Vue composables for WebRTC, control, mouse, and keyboard
- **components/**: Vue components for UI

### Key Technologies

**Server:**
- Go with pion/webrtc
- robotgo for screen capture and control

**Client:**
- Vue 3 with Composition API
- Quasar Framework
- Native WebRTC APIs

## Troubleshooting

### Server won't compile
- Ensure CGO is enabled: `set CGO_ENABLED=1`
- Install MinGW-w64 on Windows
- See `go-robo/README.md` for platform-specific instructions

### Connection fails
- Check firewall settings
- Ensure server is accessible from client machine
- Verify server URL is correct
- Check browser console for WebRTC errors

### Video doesn't appear
- Wait for ICE connection to complete
- Check that server has screen capture permissions
- Verify WebRTC connection state in UI

## Future Enhancements

- [ ] TURN server support for internet-wide access
- [ ] Authentication and encryption
- [ ] Multi-monitor support
- [ ] File transfer
- [ ] Clipboard synchronization
- [ ] Electron desktop app distribution

## License

MIT
