package main

import (
	"encoding/json"
	"log"

	"github.com/pion/webrtc/v3"
)

// WebRTCManager manages WebRTC peer connections
type WebRTCManager struct {
	config     webrtc.Configuration
	controller *Controller
	encoder    *Encoder
	capturer   *Capturer
}

// NewWebRTCManager creates a new WebRTC manager
func NewWebRTCManager() *WebRTCManager {
	// Configure STUN servers for NAT traversal
	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{
				URLs: []string{"stun:stun.l.google.com:19302"},
			},
		},
	}

	controller := NewController()
	capturer := NewCapturer(30) // 30 FPS
	encoder, err := NewEncoder(capturer)
	if err != nil {
		log.Fatalf("Failed to create encoder: %v", err)
	}

	return &WebRTCManager{
		config:     config,
		controller: controller,
		encoder:    encoder,
		capturer:   capturer,
	}
}

// CreatePeerConnection creates a new WebRTC peer connection
func (m *WebRTCManager) CreatePeerConnection() (*webrtc.PeerConnection, error) {
	// Create peer connection
	peerConnection, err := webrtc.NewPeerConnection(m.config)
	if err != nil {
		return nil, err
	}

	// Add video track
	if _, err = peerConnection.AddTrack(m.encoder.GetTrack()); err != nil {
		peerConnection.Close()
		return nil, err
	}

	// Create data channel for control events
	dataChannel, err := peerConnection.CreateDataChannel("control", nil)
	if err != nil {
		peerConnection.Close()
		return nil, err
	}

	// Set up data channel handlers
	m.setupDataChannel(dataChannel)

	// Set up connection state handlers
	peerConnection.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		log.Printf("Connection state changed: %s", state.String())
		
		if state == webrtc.PeerConnectionStateConnected {
			log.Println("WebRTC connection established")
			// Start encoding when connected
			m.encoder.Start()
		} else if state == webrtc.PeerConnectionStateDisconnected ||
			state == webrtc.PeerConnectionStateFailed ||
			state == webrtc.PeerConnectionStateClosed {
			log.Println("WebRTC connection closed")
			// Stop encoding
			m.encoder.Stop()
		}
	})

	// Log ICE connection state changes
	peerConnection.OnICEConnectionStateChange(func(state webrtc.ICEConnectionState) {
		log.Printf("ICE connection state changed: %s", state.String())
	})

	return peerConnection, nil
}

// setupDataChannel configures the data channel for receiving control events
func (m *WebRTCManager) setupDataChannel(dataChannel *webrtc.DataChannel) {
	dataChannel.OnOpen(func() {
		log.Println("Data channel opened")
	})

	dataChannel.OnClose(func() {
		log.Println("Data channel closed")
	})

	dataChannel.OnMessage(func(msg webrtc.DataChannelMessage) {
		// Handle control event
		if err := m.controller.HandleEvent(msg.Data); err != nil {
			log.Printf("Error handling control event: %v", err)
		}
	})
}

// HandleOffer processes a WebRTC offer and creates an answer
func (m *WebRTCManager) HandleOffer(offerJSON string) (string, error) {
	// Create peer connection
	peerConnection, err := m.CreatePeerConnection()
	if err != nil {
		return "", err
	}

	// Parse offer
	var offer webrtc.SessionDescription
	if err := json.Unmarshal([]byte(offerJSON), &offer); err != nil {
		return "", err
	}

	// Set remote description
	if err := peerConnection.SetRemoteDescription(offer); err != nil {
		return "", err
	}

	// Create answer
	answer, err := peerConnection.CreateAnswer(nil)
	if err != nil {
		return "", err
	}

	// Set local description
	if err := peerConnection.SetLocalDescription(answer); err != nil {
		return "", err
	}

	// Wait for ICE gathering to complete
	gatherComplete := webrtc.GatheringCompletePromise(peerConnection)
	<-gatherComplete

	// Get the complete answer with ICE candidates
	answerJSON, err := json.Marshal(*peerConnection.LocalDescription())
	if err != nil {
		return "", err
	}

	return string(answerJSON), nil
}
