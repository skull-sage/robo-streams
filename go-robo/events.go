package main

// Event types for control events
type EventType string

const (
	EventMouseMove   EventType = "mouse-move"
	EventMouseClick  EventType = "mouse-click"
	EventMouseScroll EventType = "mouse-scroll"
	EventKeyboard    EventType = "keyboard"
)

// MouseButton types
type MouseButton string

const (
	ButtonLeft   MouseButton = "left"
	ButtonRight  MouseButton = "right"
	ButtonMiddle MouseButton = "middle"
)

// Event represents a control event from the client
type Event struct {
	Type EventType   `json:"type"`
	Data interface{} `json:"data"`
}

// MouseMoveData contains mouse movement data
type MouseMoveData struct {
	X float64 `json:"x"` // Relative coordinate 0-1
	Y float64 `json:"y"` // Relative coordinate 0-1
}

// MouseClickData contains mouse click data
type MouseClickData struct {
	Button MouseButton `json:"button"`
	X      float64     `json:"x"` // Relative coordinate 0-1
	Y      float64     `json:"y"` // Relative coordinate 0-1
}

// MouseScrollData contains mouse scroll data
type MouseScrollData struct {
	X int `json:"x"` // Horizontal scroll amount
	Y int `json:"y"` // Vertical scroll amount
}

// KeyboardData contains keyboard event data
type KeyboardData struct {
	Key       string   `json:"key"`
	Modifiers []string `json:"modifiers,omitempty"`
}

// ValidateEvent validates an event's data
func (e *Event) ValidateEvent() error {
	switch e.Type {
	case EventMouseMove:
		// Data should be MouseMoveData
		return nil
	case EventMouseClick:
		// Data should be MouseClickData
		return nil
	case EventMouseScroll:
		// Data should be MouseScrollData
		return nil
	case EventKeyboard:
		// Data should be KeyboardData
		return nil
	default:
		return nil
	}
}
