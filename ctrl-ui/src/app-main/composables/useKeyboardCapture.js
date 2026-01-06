// Keyboard capture composable

import { ref, onMounted, onUnmounted } from 'vue'

export function useKeyboardCapture(elementRef, controlService) {
    const isCapturing = ref(false)
    const modifiers = ref([])

    const handleKeyDown = (event) => {
        if (!isCapturing.value || !controlService.isReady()) return

        // Track modifier keys
        const currentModifiers = []
        if (event.ctrlKey) currentModifiers.push('ctrl')
        if (event.altKey) currentModifiers.push('alt')
        if (event.shiftKey) currentModifiers.push('shift')
        if (event.metaKey) currentModifiers.push('cmd')

        modifiers.value = currentModifiers

        // Prevent default for common shortcuts
        if (currentModifiers.length > 0) {
            event.preventDefault()
        }

        // Send keyboard event
        const key = event.key
        controlService.sendKeyboard(key, currentModifiers)
    }

    const handleKeyUp = (event) => {
        // Update modifiers
        const currentModifiers = []
        if (event.ctrlKey) currentModifiers.push('ctrl')
        if (event.altKey) currentModifiers.push('alt')
        if (event.shiftKey) currentModifiers.push('shift')
        if (event.metaKey) currentModifiers.push('cmd')

        modifiers.value = currentModifiers
    }

    const startCapture = () => {
        isCapturing.value = true
        const element = elementRef.value
        if (element) {
            element.focus()
            element.setAttribute('tabindex', '0')
        }
    }

    const stopCapture = () => {
        isCapturing.value = false
        modifiers.value = []
    }

    onMounted(() => {
        const element = elementRef.value
        if (element) {
            element.addEventListener('keydown', handleKeyDown)
            element.addEventListener('keyup', handleKeyUp)
        }
    })

    onUnmounted(() => {
        const element = elementRef.value
        if (element) {
            element.removeEventListener('keydown', handleKeyDown)
            element.removeEventListener('keyup', handleKeyUp)
        }
    })

    return {
        isCapturing,
        modifiers,
        startCapture,
        stopCapture
    }
}
