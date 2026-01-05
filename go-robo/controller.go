package main

import (
	"encoding/json"
	"log"

	"github.com/go-vgo/robotgo"
)

// Controller handles control events using robotgo
type Controller struct {
	screenWidth  int
	screenHeight int
}

// NewController creates a new controller instance
func NewController() *Controller {
	width, height := robotgo.GetScreenSize()
	return &Controller{
		screenWidth:  width,
		screenHeight: height,
	}
}

// HandleEvent processes a control event
func (c *Controller) HandleEvent(eventData []byte) error {
	var event Event
	if err := json.Unmarshal(eventData, &event); err != nil {
		return err
	}

	switch event.Type {
	case EventMouseMove:
		return c.handleMouseMove(event.Data)
	case EventMouseClick:
		return c.handleMouseClick(event.Data)
	case EventMouseScroll:
		return c.handleMouseScroll(event.Data)
	case EventKeyboard:
		return c.handleKeyboard(event.Data)
	default:
		log.Printf("Unknown event type: %s", event.Type)
	}

	return nil
}

// handleMouseMove processes mouse move events
func (c *Controller) handleMouseMove(data interface{}) error {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return nil
	}

	x, _ := dataMap["x"].(float64)
	y, _ := dataMap["y"].(float64)

	// Convert relative coordinates (0-1) to absolute screen coordinates
	absX := int(x * float64(c.screenWidth))
	absY := int(y * float64(c.screenHeight))

	robotgo.Move(absX, absY)
	return nil
}

// handleMouseClick processes mouse click events
func (c *Controller) handleMouseClick(data interface{}) error {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return nil
	}

	button, _ := dataMap["button"].(string)
	x, _ := dataMap["x"].(float64)
	y, _ := dataMap["y"].(float64)

	// Convert relative coordinates to absolute
	absX := int(x * float64(c.screenWidth))
	absY := int(y * float64(c.screenHeight))

	// Move to position first
	robotgo.Move(absX, absY)

	// Click with the specified button
	robotgo.Click(button, false) // false = single click

	return nil
}

// handleMouseScroll processes mouse scroll events
func (c *Controller) handleMouseScroll(data interface{}) error {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return nil
	}

	x, _ := dataMap["x"].(float64)
	y, _ := dataMap["y"].(float64)

	// Scroll vertically
	if y != 0 {
		robotgo.Scroll(0, int(y))
	}

	// Scroll horizontally (if supported)
	if x != 0 {
		robotgo.Scroll(int(x), 0)
	}

	return nil
}

// handleKeyboard processes keyboard events
func (c *Controller) handleKeyboard(data interface{}) error {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return nil
	}

	key, _ := dataMap["key"].(string)
	modifiersInterface, _ := dataMap["modifiers"].([]interface{})

	// Convert modifiers to string slice
	var modifiers []string
	for _, mod := range modifiersInterface {
		if modStr, ok := mod.(string); ok {
			modifiers = append(modifiers, modStr)
		}
	}

	// If there are modifiers, use KeyTap with modifiers
	if len(modifiers) > 0 {
		// Convert modifier names to robotgo format
		robotgoMods := make([]interface{}, len(modifiers))
		for i, mod := range modifiers {
			robotgoMods[i] = convertModifier(mod)
		}
		robotgo.KeyTap(key, robotgoMods...)
	} else {
		// Simple key press
		robotgo.TypeStr(key)
	}

	return nil
}

// convertModifier converts modifier names to robotgo format
func convertModifier(modifier string) string {
	switch modifier {
	case "ctrl", "control":
		return "ctrl"
	case "alt":
		return "alt"
	case "shift":
		return "shift"
	case "cmd", "command", "meta", "win":
		return "cmd"
	default:
		return modifier
	}
}
