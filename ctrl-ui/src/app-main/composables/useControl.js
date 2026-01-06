// Control composable for sending control events

import { ref } from 'vue'
import { ControlService } from '../services/control/ControlService'

export function useControl(webrtcService) {
    const eventsSent = ref(0)
    const lastError = ref(null)

    let controlService = null

    const initialize = (service) => {
        if (service) {
            controlService = new ControlService(service)
        }
    }

    const sendMouseMove = (x, y) => {
        if (!controlService) return false

        const success = controlService.sendMouseMove(x, y)
        if (success) {
            eventsSent.value++
        }
        return success
    }

    const sendMouseClick = (button, x, y) => {
        if (!controlService) return false

        const success = controlService.sendMouseClick(button, x, y)
        if (success) {
            eventsSent.value++
        }
        return success
    }

    const sendMouseScroll = (x, y) => {
        if (!controlService) return false

        const success = controlService.sendMouseScroll(x, y)
        if (success) {
            eventsSent.value++
        }
        return success
    }

    const sendKeyboard = (key, modifiers = []) => {
        if (!controlService) return false

        const success = controlService.sendKeyboard(key, modifiers)
        if (success) {
            eventsSent.value++
        }
        return success
    }

    const isReady = () => {
        return controlService && controlService.isReady()
    }

    return {
        eventsSent,
        lastError,
        initialize,
        sendMouseMove,
        sendMouseClick,
        sendMouseScroll,
        sendKeyboard,
        isReady
    }
}
