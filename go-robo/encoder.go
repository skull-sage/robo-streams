package main

import (
	"image"
	"log"
	"time"

	"github.com/pion/webrtc/v3"
	"github.com/pion/webrtc/v3/pkg/media"
)

// Encoder handles video encoding for WebRTC
type Encoder struct {
	track      *webrtc.TrackLocalStaticSample
	capturer   *Capturer
	stopChan   chan struct{}
	isRunning  bool
}

// NewEncoder creates a new video encoder
func NewEncoder(capturer *Capturer) (*Encoder, error) {
	// Create a video track
	track, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8},
		"video",
		"screen-capture",
	)
	if err != nil {
		return nil, err
	}

	return &Encoder{
		track:    track,
		capturer: capturer,
		stopChan: make(chan struct{}),
	}, nil
}

// GetTrack returns the WebRTC track
func (e *Encoder) GetTrack() *webrtc.TrackLocalStaticSample {
	return e.track
}

// Start begins encoding and sending frames
func (e *Encoder) Start() {
	if e.isRunning {
		return
	}

	e.isRunning = true
	e.capturer.Start()
	go e.encodeLoop()
}

// Stop stops encoding
func (e *Encoder) Stop() {
	if !e.isRunning {
		return
	}

	e.isRunning = false
	e.capturer.Stop()
	close(e.stopChan)
}

// encodeLoop continuously encodes and sends frames
func (e *Encoder) encodeLoop() {
	frameChan := e.capturer.GetFrameChannel()
	log.Println("Video encoding started")

	for {
		select {
		case <-e.stopChan:
			log.Println("Video encoding stopped")
			return
		case frame, ok := <-frameChan:
			if !ok {
				return
			}
			e.encodeAndSendFrame(frame)
		}
	}
}

// encodeAndSendFrame encodes a frame and sends it to the WebRTC track
func (e *Encoder) encodeAndSendFrame(frame *image.RGBA) {
	// For simplicity, we'll use a basic approach
	// In production, you'd want to use a proper VP8 encoder
	// For now, we'll send raw frames and let pion handle encoding
	
	// Convert RGBA to I420 (YUV format)
	i420 := rgbaToI420(frame)
	
	// Create sample
	sample := media.Sample{
		Data:     i420,
		Duration: time.Second / 30, // Assuming 30 FPS
	}

	// Write sample to track
	if err := e.track.WriteSample(sample); err != nil {
		// Only log if it's not a "no receiver" error
		if err.Error() != "track has no receiver" {
			log.Printf("Error writing sample: %v", err)
		}
	}
}

// rgbaToI420 converts RGBA image to I420 format
func rgbaToI420(img *image.RGBA) []byte {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// I420 format: Y plane + U plane + V plane
	ySize := width * height
	uvSize := (width / 2) * (height / 2)
	i420 := make([]byte, ySize+uvSize*2)

	yPlane := i420[0:ySize]
	uPlane := i420[ySize : ySize+uvSize]
	vPlane := i420[ySize+uvSize:]

	// Convert RGBA to YUV
	yIndex := 0
	uvIndex := 0

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			
			// Convert to 8-bit
			r8 := uint8(r >> 8)
			g8 := uint8(g >> 8)
			b8 := uint8(b >> 8)

			// RGB to YUV conversion
			yVal := uint8((66*int(r8) + 129*int(g8) + 25*int(b8) + 128) >> 8 + 16)
			yPlane[yIndex] = yVal
			yIndex++

			// Sample U and V every 2x2 pixels
			if y%2 == 0 && x%2 == 0 {
				uVal := uint8((-38*int(r8) - 74*int(g8) + 112*int(b8) + 128) >> 8 + 128)
				vVal := uint8((112*int(r8) - 94*int(g8) - 18*int(b8) + 128) >> 8 + 128)
				uPlane[uvIndex] = uVal
				vPlane[uvIndex] = vVal
				uvIndex++
			}
		}
	}

	return i420
}
