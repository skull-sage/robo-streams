// Mouse capture composable

import { ref, onMounted, onUnmounted } from 'vue'
import { getRelativeMousePosition, toRelativeCoordinates } from '../utils/coordinates'
import { MouseButtons } from '../types/events'

export function useMouseCapture(elementRef, controlService) {
    const isCapturing = ref(false)

    const handleMouseMove = (event) => {
        if (!isCapturing.value || !controlService.isReady()) return

        const element = elementRef.value
        if (!element) return

        const pos = getRelativeMousePosition(event, element)
        const relCoords = toRelativeCoordinates(
            pos.x,
            pos.y,
            element.clientWidth,
            element.clientHeight
        )

        controlService.sendMouseMove(relCoords.x, relCoords.y)
    }

    const handleMouseClick = (event) => {
        if (!isCapturing.value || !controlService.isReady()) return

        event.preventDefault()

        const element = elementRef.value
        if (!element) return

        const pos = getRelativeMousePosition(event, element)
        const relCoords = toRelativeCoordinates(
            pos.x,
            pos.y,
            element.clientWidth,
            element.clientHeight
        )

        let button = MouseButtons.LEFT
        if (event.button === 1) button = MouseButtons.MIDDLE
        else if (event.button === 2) button = MouseButtons.RIGHT

        controlService.sendMouseClick(button, relCoords.x, relCoords.y)
    }

    const handleMouseWheel = (event) => {
        if (!isCapturing.value || !controlService.isReady()) return

        event.preventDefault()

        const deltaX = event.deltaX
        const deltaY = event.deltaY

        // Normalize scroll values
        const scrollX = Math.sign(deltaX) * Math.min(Math.abs(deltaX) / 100, 3)
        const scrollY = Math.sign(deltaY) * Math.min(Math.abs(deltaY) / 100, 3)

        controlService.sendMouseScroll(scrollX, scrollY)
    }

    const handleContextMenu = (event) => {
        if (isCapturing.value) {
            event.preventDefault()
        }
    }

    const startCapture = () => {
        isCapturing.value = true
        const element = elementRef.value
        if (element) {
            element.style.cursor = 'none' // Hide cursor over video
        }
    }

    const stopCapture = () => {
        isCapturing.value = false
        const element = elementRef.value
        if (element) {
            element.style.cursor = 'default'
        }
    }

    onMounted(() => {
        const element = elementRef.value
        if (element) {
            element.addEventListener('mousemove', handleMouseMove)
            element.addEventListener('mousedown', handleMouseClick)
            element.addEventListener('wheel', handleMouseWheel, { passive: false })
            element.addEventListener('contextmenu', handleContextMenu)
        }
    })

    onUnmounted(() => {
        const element = elementRef.value
        if (element) {
            element.removeEventListener('mousemove', handleMouseMove)
            element.removeEventListener('mousedown', handleMouseClick)
            element.removeEventListener('wheel', handleMouseWheel)
            element.removeEventListener('contextmenu', handleContextMenu)
        }
    })

    return {
        isCapturing,
        startCapture,
        stopCapture
    }
}
