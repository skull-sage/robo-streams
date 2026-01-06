// Coordinate conversion utilities

/**
 * Convert canvas/video coordinates to relative coordinates (0-1)
 * @param {number} x - X coordinate in pixels
 * @param {number} y - Y coordinate in pixels
 * @param {number} width - Canvas/video width
 * @param {number} height - Canvas/video height
 * @returns {{x: number, y: number}} Relative coordinates
 */
export function toRelativeCoordinates(x, y, width, height) {
    return {
        x: Math.max(0, Math.min(1, x / width)),
        y: Math.max(0, Math.min(1, y / height))
    }
}

/**
 * Convert relative coordinates (0-1) to absolute coordinates
 * @param {number} relX - Relative X coordinate (0-1)
 * @param {number} relY - Relative Y coordinate (0-1)
 * @param {number} width - Target width
 * @param {number} height - Target height
 * @returns {{x: number, y: number}} Absolute coordinates
 */
export function toAbsoluteCoordinates(relX, relY, width, height) {
    return {
        x: Math.round(relX * width),
        y: Math.round(relY * height)
    }
}

/**
 * Get mouse position relative to an element
 * @param {MouseEvent} event - Mouse event
 * @param {HTMLElement} element - Target element
 * @returns {{x: number, y: number}} Mouse position relative to element
 */
export function getRelativeMousePosition(event, element) {
    const rect = element.getBoundingClientRect()
    return {
        x: event.clientX - rect.left,
        y: event.clientY - rect.top
    }
}
