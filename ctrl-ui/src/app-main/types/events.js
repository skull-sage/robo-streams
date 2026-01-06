// Event type definitions for control events

export const EventTypes = {
  MOUSE_MOVE: 'mouse-move',
  MOUSE_CLICK: 'mouse-click',
  MOUSE_SCROLL: 'mouse-scroll',
  KEYBOARD: 'keyboard'
}

export const MouseButtons = {
  LEFT: 'left',
  RIGHT: 'right',
  MIDDLE: 'middle'
}

export const ConnectionStatus = {
  DISCONNECTED: 'disconnected',
  CONNECTING: 'connecting',
  CONNECTED: 'connected',
  FAILED: 'failed'
}

// Mouse event interfaces
export class MouseMoveEvent {
  constructor(x, y) {
    this.type = EventTypes.MOUSE_MOVE
    this.data = { x, y }
  }
}

export class MouseClickEvent {
  constructor(button, x, y) {
    this.type = EventTypes.MOUSE_CLICK
    this.data = { button, x, y }
  }
}

export class MouseScrollEvent {
  constructor(x, y) {
    this.type = EventTypes.MOUSE_SCROLL
    this.data = { x, y }
  }
}

// Keyboard event interface
export class KeyboardEvent {
  constructor(key, modifiers = []) {
    this.type = EventTypes.KEYBOARD
    this.data = { key, modifiers }
  }
}
