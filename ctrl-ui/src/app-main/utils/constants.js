// Application constants

export const DEFAULT_SERVER_PORT = 8222
export const DEFAULT_SERVER_URL = `http://localhost:${DEFAULT_SERVER_PORT}`

// Reconnection settings
export const RECONNECT_DELAY_MS = 3000
export const MAX_RECONNECT_ATTEMPTS = 5

// Event queue settings
export const MAX_QUEUE_SIZE = 100
export const MOUSE_MOVE_THROTTLE_MS = 16 // ~60 FPS

// Stream quality settings
export const TARGET_FPS = 30
export const VIDEO_CONSTRAINTS = {
    video: true,
    audio: false
}
