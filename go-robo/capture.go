package main

import (
	"image"
	"log"
	"time"

	"github.com/go-vgo/robotgo"
)

// Capturer handles screen capture
type Capturer struct {
	width      int
	height     int
	targetFPS  int
	frameChan  chan *image.RGBA
	stopChan   chan struct{}
	isRunning  bool
}

// NewCapturer creates a new screen capturer
func NewCapturer(targetFPS int) *Capturer {
	width, height := robotgo.GetScreenSize()
	return &Capturer{
		width:     width,
		height:    height,
		targetFPS: targetFPS,
		frameChan: make(chan *image.RGBA, 2), // Buffer 2 frames
		stopChan:  make(chan struct{}),
	}
}

// Start begins capturing frames
func (c *Capturer) Start() {
	if c.isRunning {
		return
	}

	c.isRunning = true
	go c.captureLoop()
}

// Stop stops capturing frames
func (c *Capturer) Stop() {
	if !c.isRunning {
		return
	}

	c.isRunning = false
	close(c.stopChan)
}

// GetFrameChannel returns the channel for receiving frames
func (c *Capturer) GetFrameChannel() <-chan *image.RGBA {
	return c.frameChan
}

// GetDimensions returns screen dimensions
func (c *Capturer) GetDimensions() (int, int) {
	return c.width, c.height
}

// captureLoop continuously captures screen frames
func (c *Capturer) captureLoop() {
	frameDuration := time.Second / time.Duration(c.targetFPS)
	ticker := time.NewTicker(frameDuration)
	defer ticker.Stop()

	log.Printf("Screen capture started: %dx%d @ %d FPS", c.width, c.height, c.targetFPS)

	for {
		select {
		case <-c.stopChan:
			log.Println("Screen capture stopped")
			close(c.frameChan)
			return
		case <-ticker.C:
			frame := c.captureFrame()
			if frame != nil {
				// Non-blocking send
				select {
				case c.frameChan <- frame:
				default:
					// Drop frame if channel is full
				}
			}
		}
	}
}

// captureFrame captures a single frame
func (c *Capturer) captureFrame() *image.RGBA {
	// Capture the entire screen
	bitmap := robotgo.CaptureScreen(0, 0, c.width, c.height)
	if bitmap == nil {
		log.Println("Failed to capture screen")
		return nil
	}

	// Convert bitmap to image.RGBA
	img := robotgo.ToImage(bitmap)
	
	// Convert to RGBA if needed
	rgba, ok := img.(*image.RGBA)
	if !ok {
		// Convert to RGBA
		bounds := img.Bounds()
		rgba = image.NewRGBA(bounds)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				rgba.Set(x, y, img.At(x, y))
			}
		}
	}

	robotgo.FreeBitmap(bitmap)
	return rgba
}
