// Control Service for sending control events

import { MOUSE_MOVE_THROTTLE_MS } from '../utils/constants'

export class ControlService {
    constructor(webrtcService) {
        this.webrtcService = webrtcService
        this.eventQueue = []
        this.lastMouseMoveTime = 0
        this.isProcessing = false
    }

    sendMouseMove(x, y) {
        const now = Date.now()

        // Throttle mouse move events
        if (now - this.lastMouseMoveTime < MOUSE_MOVE_THROTTLE_MS) {
            return false
        }

        this.lastMouseMoveTime = now

        const event = {
            type: 'mouse-move',
            data: { x, y }
        }

        return this.webrtcService.sendData(event)
    }

    sendMouseClick(button, x, y) {
        const event = {
            type: 'mouse-click',
            data: { button, x, y }
        }

        return this.webrtcService.sendData(event)
    }

    sendMouseScroll(x, y) {
        const event = {
            type: 'mouse-scroll',
            data: { x, y }
        }

        return this.webrtcService.sendData(event)
    }

    sendKeyboard(key, modifiers = []) {
        const event = {
            type: 'keyboard',
            data: { key, modifiers }
        }

        return this.webrtcService.sendData(event)
    }

    isReady() {
        return this.webrtcService.isConnected()
    }
}
